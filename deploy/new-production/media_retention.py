"""Reconcile delivered media on the migrated host. Default to a read-only inventory."""
import argparse
from collections import Counter
import contextlib
from datetime import datetime, timedelta, timezone
import hashlib
import json
import secrets
import os
from pathlib import Path
import re
import stat
import subprocess

try:
    import fcntl
except ImportError:  # pragma: no cover - production hosts are Linux
    fcntl = None


RETENTION_KEY = 'media_artifact_retention_days'
POST_DOWNLOAD_HOURS_KEY = 'media_artifact_post_download_hours'


def retention_window(conn, lock=False):
    # The apply path creates the default row before taking per-task share locks.
    query = 'SELECT value FROM settings WHERE key=%s' + (' FOR SHARE' if lock else '')
    row = conn.execute(query, (RETENTION_KEY,)).fetchone()
    days = int(row['value']) if row else 7
    if not 1 <= days <= 3650:
        raise ValueError('invalid media retention setting')
    return timedelta(days=days)


def post_download_window(conn, lock=False):
    query = 'SELECT value FROM settings WHERE key=%s' + (' FOR SHARE' if lock else '')
    row = conn.execute(query, (POST_DOWNLOAD_HOURS_KEY,)).fetchone()
    hours = int(row['value']) if row else 24
    if not 1 <= hours <= 168:
        raise ValueError('invalid post-download retention setting')
    return timedelta(hours=hours)

MIGRATION_END = datetime(2026, 11, 17, 16, tzinfo=timezone.utc)
STATE = Path('/var/lib/codeme-deploy/sub2api')
LIVE = 'sub2api-app'
DB = 'sub2api-postgres'
BASE = Path('/srv/migration-20261117/sub2api/data/media')
TERMINAL = """t.state IN ('completed','failed') AND t.settlement_state IN ('settled','released')
 AND (t.lease_until IS NULL OR t.lease_until <= now())"""
FIELDS = """a.task_id,a.key,a.file_path,a.available,a.size_bytes,a.delivered_at,a.first_accessed_at,a.expire_after_download,
 a.last_accessed_at,a.active_downloads,a.download_lease_until,a.unavailable_reason,
 t.created_at,t.completed_at"""
INVENTORY = f"SELECT {FIELDS} FROM media_artifacts a JOIN media_tasks t ON t.id=a.task_id WHERE {TERMINAL}"
INTERMEDIATE = re.compile(r'(?:request(?:-[\w-]+)?|submission(?:-[\w-]+)?|result-\d+|artifact-normalization-[\w-]+)\Z')


def receipt_cipher(conn):
    from cryptography.hazmat.primitives.ciphers.aead import AESGCM
    # Application bootstrap uses the persisted secret even after a host move.
    # Derive the media-only key inside PostgreSQL, as NewBlobStore does.
    row = conn.execute("""SELECT sha256(convert_to('sub2api-media-v1:' || trim(value), 'UTF8')) AS media_key
        FROM security_secrets WHERE key='jwt_secret' AND length(trim(value))>=32""").fetchone()
    if row is None:
        raise RuntimeError('stable media key unavailable')
    return AESGCM(bytes(row['media_key']))


def retire_inline_media(obj, field='', media_data=False):
    changed = 0
    if isinstance(obj, dict):
        mime = next((v for k, v in obj.items() if k.lower() in
                     ('mime', 'mime_type', 'mimetype', 'content_type') and isinstance(v, str)), '')
        for key in obj:
            obj[key], count = retire_inline_media(obj[key], key.lower(), mime.startswith(('image/', 'video/', 'audio/')))
            changed += count
    elif isinstance(obj, list):
        for i, value in enumerate(obj):
            obj[i], count = retire_inline_media(value, field, media_data)
            changed += count
    elif isinstance(obj, str) and len(obj) >= 4096 and obj.isascii():
        uri = obj.startswith(('data:image/', 'data:video/', 'data:audio/')) and ';base64,' in obj[:180]
        encoded = field in ('b64_json', 'base64', 'base64_data', 'bytes_base64_encoded', 'bytesbase64encoded')
        encoded = encoded or (field == 'data' and media_data)
        if uri or encoded and re.fullmatch(r'[A-Za-z0-9+/=\r\n]+', obj):
            digest = hashlib.sha256(obj.encode('ascii')).hexdigest()
            return f'[expired media; encoded bytes={len(obj)}; sha256={digest}]', 1
    return obj, changed


def compact_receipt(fd, name, meta, cipher, task, apply, log, totals):
    if meta.st_size < 4096:
        return
    with os.fdopen(os.open(name, os.O_RDONLY | os.O_NOFOLLOW, dir_fd=fd), 'rb') as src:
        encrypted = src.read()
    payload = json.loads(cipher.decrypt(encrypted[:12], encrypted[12:], b'media-v1'))
    payload, changed = retire_inline_media(payload)
    if not changed:
        return
    nonce = secrets.token_bytes(12)
    replacement = nonce + cipher.encrypt(nonce, json.dumps(payload, separators=(',', ':'), ensure_ascii=False).encode(), b'media-v1')
    if len(replacement) >= len(encrypted):
        return
    record = dict(task=task, file=name, action='compact_inline_media', fields=changed,
                  original_bytes=len(encrypted), new_bytes=len(replacement),
                  original_sha256=hashlib.sha256(encrypted).hexdigest())
    emit(log, **record, applied=False)
    if apply:
        name_tmp = '.retention-compact'
        # The release lock and task row lock serialize compaction. Resume after
        # an interrupted write using the intact original file.
        if file_meta(fd, name_tmp) is not None:
            os.unlink(name_tmp, dir_fd=fd)
        tmp = os.open(name_tmp, os.O_CREAT | os.O_EXCL | os.O_WRONLY | os.O_NOFOLLOW, 0o600, dir_fd=fd)
        try:
            with os.fdopen(tmp, 'wb') as out:
                os.fchown(out.fileno(), meta.st_uid, meta.st_gid)
                os.fchmod(out.fileno(), stat.S_IMODE(meta.st_mode))
                out.write(replacement)
                out.flush()
                os.fsync(out.fileno())
            os.replace(name_tmp, name, src_dir_fd=fd, dst_dir_fd=fd)
            os.fsync(fd)
        finally:
            with contextlib.suppress(FileNotFoundError):
                os.unlink(name_tmp, dir_fd=fd)
        totals['compacted_allocated_bytes'] += (meta.st_blocks - file_meta(fd, name).st_blocks)*512
        emit(log, **record, applied=True)
    totals['compacted_receipts'] += 1
    totals['compacted_bytes'] += len(encrypted) - len(replacement)


def connection():
    import psycopg
    from psycopg.rows import dict_row

    info = json.loads(subprocess.check_output(['docker', 'inspect', LIVE, DB]))
    app, db = info
    env = dict(s.split('=', 1) for s in app['Config']['Env'] if '=' in s)
    shared = app['NetworkSettings']['Networks'].keys() & db['NetworkSettings']['Networks'].keys()
    host = next(db['NetworkSettings']['Networks'][n]['IPAddress'] for n in sorted(shared))
    mounts = [m['Source'] for m in app['Mounts'] if m['Destination'] == '/app/data']
    if mounts != [str(BASE.parent)] or app['Config']['WorkingDir'] != '/app':
        raise RuntimeError('media mount or working directory changed')
    return psycopg.connect(host=host, user=env['DATABASE_USER'], password=env['DATABASE_PASSWORD'],
                          dbname=env['DATABASE_DBNAME'], autocommit=True, row_factory=dict_row,
                          options='-c statement_timeout=12000 -c lock_timeout=1500')


@contextlib.contextmanager
def task_directory(root, task):
    if not re.fullmatch(r'mt_[A-Za-z0-9_-]+', task):
        raise ValueError('invalid task directory')
    try:
        fd = os.open(task, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW, dir_fd=root)
    except FileNotFoundError:
        yield None
        return
    try:
        yield fd
    finally:
        os.close(fd)


def file_meta(fd, name):
    if fd is None:
        return None
    try:
        result = os.stat(name, dir_fd=fd, follow_symlinks=False)
    except FileNotFoundError:
        return None
    if not stat.S_ISREG(result.st_mode) or result.st_nlink != 1:
        raise ValueError('unexpected link or file type')
    return result


def classify(row, meta, now, window, post_window=None):
    # An unexpired download lease wins over expiry state.  The lease is the
    # bounded signal that also lets cleanup recover after a crashed process.
    if row.get('download_lease_until') and row['download_lease_until'] > now:
        return row['delivered_at'] or row.get('first_accessed_at'), row['unavailable_reason']
    reason = row['unavailable_reason']
    if reason:
        return row['delivered_at'], reason
    if not row['available']:
        return row['delivered_at'], None
    if meta is None:
        return row['delivered_at'], 'missing_at_migration' if row['created_at'] < MIGRATION_END else 'missing'
    if row['size_bytes'] is not None and meta.st_size != row['size_bytes']:
        return row['delivered_at'], 'size_mismatch'
    if row.get('expire_after_download') and row.get('first_accessed_at') is not None:
        if post_window is None:
            post_window = timedelta(hours=24)
        # Keep delivered_at's historical meaning.  The first-access timestamp
        # is used only as the expiry clock for this artifact.
        return row['delivered_at'] or row['first_accessed_at'], 'expired_after_download' if row['first_accessed_at'] + post_window <= now else None
    delivered = row['delivered_at'] or max(row['completed_at'] or row['created_at'],
                                           datetime.fromtimestamp(meta.st_mtime, timezone.utc))
    return delivered, 'expired' if delivered + window <= now else None


def emit(log, **fields):
    log.write(json.dumps(fields, default=str) + '\n')
    log.flush()


def process(conn, root, task, now, apply, log, totals, cipher=None):
    with conn.transaction(), task_directory(root, task) as fd:
        window = retention_window(conn, lock=apply)
        post_window = post_download_window(conn, lock=apply)
        if apply:
            task_row = conn.execute(f'SELECT id FROM media_tasks t WHERE id=%s AND {TERMINAL} FOR UPDATE',
                                    (task,)).fetchone()
            if not task_row:
                return
        rows = conn.execute(INVENTORY + ' AND t.id=%s ORDER BY a.key' +
                            (' FOR UPDATE OF a' if apply else ''), (task,)).fetchall()
        for row in rows:
            path = Path(row['file_path'])
            if path.parent != Path('data/media') / task or path.name in ('', '.', '..'):
                raise ValueError('unexpected media reference')
            meta = file_meta(fd, path.name)
            delivered, reason = classify(row, meta, now, window, post_window)
            # A first-accessed artifact may intentionally have a NULL
            # delivered_at.  It is already settled by first_accessed_at, so do
            # not rewrite delivered_at on every hourly run.
            settled_timestamp = row['delivered_at'] == delivered or (
                row['expire_after_download'] and row['first_accessed_at'] is not None)
            if settled_timestamp and row['unavailable_reason'] == reason:
                continue
            totals[reason or 'dated'] += 1
            emit(log, task=task, key=row['key'], action=reason or 'dated', size=meta.st_size if meta else 0)
            if apply:
                conn.execute("""UPDATE media_artifacts SET
                    delivered_at=CASE WHEN delivered_at IS NULL AND (NOT expire_after_download OR first_accessed_at IS NULL)
                                      THEN %s ELSE delivered_at END,
                    unavailable_reason=%s,
                    available=CASE WHEN %s::text IS NULL THEN available ELSE false END
                    WHERE task_id=%s AND key=%s""",
                             (delivered, reason, reason, task, row['key']))

    # Status commits before unlink. Another run can finish interrupted removals.
    with conn.transaction(), task_directory(root, task) as fd:
        window = retention_window(conn, lock=apply)
        post_window = post_download_window(conn, lock=apply)
        if fd is None:
            return
        task_row = conn.execute(f"""SELECT t.completed_at,t.created_at FROM media_tasks t
            WHERE id=%s AND {TERMINAL}""" + (' FOR UPDATE' if apply else ''), (task,)).fetchone()
        if not task_row:
            return
        rows = conn.execute(INVENTORY + ' AND t.id=%s', (task,)).fetchall()
        latest = task_row['completed_at'] or task_row['created_at']
        protected = set()
        expired = set()
        for row in rows:
            name = Path(row['file_path']).name
            meta = file_meta(fd, name)
            delivered, reason = classify(row, meta, now, window, post_window)
            if delivered:
                latest = max(latest, delivered)
            if row.get('download_lease_until') and row['download_lease_until'] > now:
                protected.add(name)
                continue
            if reason in ('expired', 'expired_after_download') and (not apply or not row['available']):
                expired.add(name)
            else:
                protected.add(name)
        for name in os.listdir(fd):
            # Preserve receipt metadata and the final response across expiry.
            poll = bool(re.fullmatch(r'result-\d+', name))
            payload = bool(re.fullmatch(r'submission(?:-\d+)?-payload-[0-9a-f]{64}', name))
            intermediate = poll and latest + window <= now
            receipt = cipher is not None and latest + window <= now and (
                payload or re.fullmatch(r'(?:request(?:-[\w-]+)?|submission(?:-\d+)?)', name))
            if name in protected or (name not in expired and not intermediate and not receipt):
                continue
            meta = file_meta(fd, name)
            if meta is None:
                continue
            # mtime is only a fallback signal for untracked intermediates and
            # receipts.  Once an artifact is expired by first-access time, a
            # newer mtime must not prevent its deletion.
            if name not in expired and datetime.fromtimestamp(meta.st_mtime, timezone.utc) + window > now:
                continue
            # Also protect files referenced by another artifact (including unusual legacy paths).
            ref = str(Path('data/media') / task / name)
            if conn.execute('SELECT 1 FROM media_tasks WHERE result_path=%s LIMIT 1', (ref,)).fetchone():
                continue
            if conn.execute("""SELECT 1 FROM media_artifacts WHERE file_path=%s AND
                    (task_id<>%s OR (%s AND (available OR COALESCE(unavailable_reason,'') NOT IN
                    ('expired','expired_after_download')))) LIMIT 1""",
                            (ref, task, apply or name not in expired)).fetchone():
                continue
            if receipt and name not in expired:
                compact_receipt(fd, name, meta, cipher, task, apply, log, totals)
                continue
            role = 'intermediate' if name not in expired else 'artifact'
            if apply:
                os.unlink(name, dir_fd=fd)
            totals[role + '_files'] += 1
            totals[role + '_bytes'] += meta.st_size
            totals['allocated_bytes'] += meta.st_blocks * 512
            emit(log, task=task, file=name, role=role, size=meta.st_size, applied=apply)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--apply', action='store_true')
    parser.add_argument('--report', required=True, type=Path)
    args = parser.parse_args()
    if fcntl is None:
        raise RuntimeError('media retention requires POSIX file locking')
    os.umask(0o077)
    totals = Counter()
    now = datetime.now(timezone.utc)
    with (STATE / 'operations.lock').open('r+') as lock, connection() as conn, args.report.open('x') as log:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        if not args.apply:
            conn.execute('SET default_transaction_read_only=on')
        cipher = receipt_cipher(conn)
        if args.apply:
            conn.execute("INSERT INTO settings(key,value,updated_at) VALUES(%s,'7',now()) ON CONFLICT(key) DO NOTHING", (RETENTION_KEY,))
            conn.execute("INSERT INTO settings(key,value,updated_at) VALUES(%s,'24',now()) ON CONFLICT(key) DO NOTHING", (POST_DOWNLOAD_HOURS_KEY,))
        emit(log, retention_days=retention_window(conn).days,
             post_download_hours=post_download_window(conn).total_seconds() / 3600,
             as_of=now)
        # Include failed tasks with no artifact to retire their old receipts too.
        # A task's recovery files belong to its own directory. Check that invariant
        # across active tasks before changing any historical request evidence.
        if conn.execute("""SELECT 1 FROM media_tasks WHERE
                (snapshot #>> '{normalized,request,request_blob}' IS NOT NULL
                 AND split_part(snapshot #>> '{normalized,request,request_blob}', '/', 3) <> id)
                OR (result_path IS NOT NULL AND result_path<>'' AND split_part(result_path, '/', 3) <> id) LIMIT 1""").fetchone():
            raise ValueError('cross-task media reference requires inspection')
        tasks = conn.execute(f'SELECT id FROM media_tasks t WHERE {TERMINAL} ORDER BY id').fetchall()
        root = os.open(BASE, os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW)
        try:
            for row in tasks:
                process(conn, root, row['id'], now, args.apply, log, totals, cipher)
        finally:
            os.close(root)
        emit(log, summary=dict(totals), applied=args.apply, as_of=now)
    print(json.dumps(dict(totals), sort_keys=True))


if __name__ == '__main__':
    main()
