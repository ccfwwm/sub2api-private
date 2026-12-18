#!/usr/bin/env python3
"""Enable bounded TLS diagnostics and HTTP/3 on the Sub2API Nginx vhost."""
from __future__ import annotations

import datetime
import hashlib
import json
import os
from pathlib import Path
import stat
import subprocess
import tempfile


NGINX_CONFIG = Path("/etc/nginx/sub2api-performance-http.conf")
VHOST_CONFIG = Path("/var/lib/migration-20261117/phase1/nginx/servers/sub2api.conf")
DOCS_VHOST_CONFIG = Path("/var/lib/migration-20261117/nginx/candidate/snippets/sub2api-docs-web.conf")
STATE_DIR = Path("/root/sub2api-ops/state")
ANCHOR = '"protocol":"$server_protocol",'
ALT_SVC = "add_header Alt-Svc 'h3=\":443\"; ma=86400' always;"
FIELDS = (
    '"tls_protocol":"$ssl_protocol"',
    '"alpn_protocol":"$ssl_alpn_protocol"',
    '"tls_session_reused":"$ssl_session_reused"',
    '"connection_requests":$connection_requests',
)


def add_latency_fields(content: str) -> str:
    present = [field in content for field in FIELDS]
    if all(present):
        return content
    if any(present):
        raise ValueError("Nginx latency fields are only partially installed")
    if content.count(ANCHOR) != 1:
        raise ValueError("expected one Sub2API performance log protocol field")

    replacement = ANCHOR + ",".join(FIELDS) + ","
    return content.replace(ANCHOR, replacement, 1)


def enable_tls_resumption(content: str) -> str:
    if content.count("server_name code.aicodeme.xyz;") != 1 or content.count("server {") != 1:
        raise ValueError("expected the dedicated code.aicodeme.xyz vhost")

    old = "    ssl_session_cache shared:sub2api_ssl:20m;\n    ssl_session_timeout 1d;\n    ssl_session_tickets off;"
    new = (
        "    ssl_session_cache shared:sub2api_xyz_ssl:20m;\n"
        "    ssl_session_timeout 1h;\n"
        "    ssl_session_tickets on;\n"
        "    ssl_early_data off;"
    )
    if content.count(new) == 1:
        return content
    if content.count(old) != 1 or "ssl_early_data" in content:
        raise ValueError("unexpected existing TLS configuration")
    return content.replace(old, new, 1)


def enable_http3(content: str) -> str:
    if content.count("server_name code.aicodeme.xyz;") != 1 or content.count("server {") != 1:
        raise ValueError("expected the dedicated code.aicodeme.xyz vhost")

    ipv4 = "    listen 443 quic reuseport;"
    ipv6 = "    listen [::]:443 quic reuseport;"
    quic_listeners = (ipv4, ipv6)
    present = [line in content.splitlines() for line in quic_listeners]
    if any(present) and not all(present):
        raise ValueError("HTTP/3 listeners are only partially installed")

    updated = content
    if not all(present):
        updated = updated.replace(
            "    listen 443 ssl http2;",
            "    listen 443 ssl http2;\n" + ipv4,
            1,
        )
        updated = updated.replace(
            "    listen [::]:443 ssl http2;",
            "    listen [::]:443 ssl http2;\n" + ipv6,
            1,
        )
        if not all(line in updated.splitlines() for line in quic_listeners):
            raise ValueError("expected IPv4 and IPv6 HTTPS listeners")

    if updated.count("ssl_early_data off;") != 1:
        raise ValueError("expected TLS early data to remain disabled")

    if ALT_SVC not in updated:
        server_anchor = "    server_name code.aicodeme.xyz;"
        if updated.count(server_anchor) != 1:
            raise ValueError("expected one Sub2API server name")
        updated = updated.replace(server_anchor, server_anchor + "\n    " + ALT_SVC, 1)

    def add_after(anchor: str, expected_count: int) -> None:
        nonlocal updated
        if updated.count(anchor) not in (0, expected_count):
            raise ValueError("unexpected Sub2API response-header configuration")
        if updated.count(anchor) == 0:
            return
        full = anchor + "\n        " + ALT_SVC
        installed = updated.count(full)
        if installed == expected_count:
            return
        if installed:
            raise ValueError("HTTP/3 response headers are only partially installed")
        updated = updated.replace(anchor, full)

    add_after('        add_header X-Accel-Buffering no always;', 3)
    add_after('        add_header Cache-Control "public, max-age=31536000, immutable" always;', 1)
    add_after('        add_header X-Sub2API-Dashboard-Display-Currency USD always;', 1)
    return updated


def enable_http3_docs(content: str) -> str:
    anchor = '    add_header Content-Security-Policy "frame-ancestors \'self\'" always;'
    if content.count("location ^~ /docs/ {") != 1 or content.count(anchor) != 1:
        raise ValueError("expected the Sub2API docs virtual location")
    if ALT_SVC in content:
        return content
    return content.replace(anchor, anchor + "\n    " + ALT_SVC, 1)


def write_atomically(path: Path, body: bytes, mode: int, uid: int, gid: int) -> None:
    fd, temporary_name = tempfile.mkstemp(prefix=path.name + ".", dir=path.parent)
    temporary_path = Path(temporary_name)
    try:
        with os.fdopen(fd, "wb") as output:
            output.write(body)
            output.flush()
            os.fsync(output.fileno())
        os.chmod(temporary_path, mode)
        os.chown(temporary_path, uid, gid)
        os.replace(temporary_path, path)
    finally:
        temporary_path.unlink(missing_ok=True)


def apply() -> dict[str, object]:
    if os.geteuid() != 0:
        raise ValueError("root required")

    transforms = {
        NGINX_CONFIG: add_latency_fields,
        VHOST_CONFIG: lambda content: enable_http3(enable_tls_resumption(content)),
        DOCS_VHOST_CONFIG: enable_http3_docs,
    }
    originals = {path: path.read_bytes() for path in transforms}
    updated = {path: transform(originals[path].decode()).encode() for path, transform in transforms.items()}
    changed = [path for path in transforms if updated[path] != originals[path]]
    if not changed:
        return {"status": "unchanged"}
    metadata = {path: path.stat() for path in changed}

    timestamp = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    backup_dir = STATE_DIR / ("nginx-latency-" + timestamp)
    backup_dir.mkdir(parents=True, mode=0o700, exist_ok=False)
    for path in changed:
        backup = backup_dir / path.name
        backup.write_bytes(originals[path])
        os.chmod(backup, 0o600)

    reloaded = False
    try:
        for path in changed:
            info = metadata[path]
            write_atomically(path, updated[path], stat.S_IMODE(info.st_mode), info.st_uid, info.st_gid)
        subprocess.run(["nginx", "-t"], check=True)
        reloaded = True
        subprocess.run(["nginx", "-s", "reload"], check=True)
        subprocess.run([
            "curl", "-fsS", "--max-time", "5", "--retry", "2", "--output", "/dev/null",
            "--resolve", "code.aicodeme.xyz:443:127.0.0.1", "https://code.aicodeme.xyz/health",
        ], check=True)
    except BaseException:
        for path in changed:
            info = metadata[path]
            write_atomically(path, originals[path], stat.S_IMODE(info.st_mode), info.st_uid, info.st_gid)
        if reloaded:
            subprocess.run(["nginx", "-t"], check=True)
            subprocess.run(["nginx", "-s", "reload"], check=True)
        raise

    return {
        "status": "updated",
        "backup": str(backup_dir),
        "sha256": {str(path): hashlib.sha256(updated[path]).hexdigest() for path in changed},
    }


if __name__ == "__main__":
    print(json.dumps(apply(), sort_keys=True))
