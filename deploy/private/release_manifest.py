#!/usr/bin/env python3
"""Build a release inventory from one immutable source tree, never the worktree."""
import argparse
import hashlib
import io
import json
from pathlib import Path
import re
import subprocess
import tarfile

from controller import DOCS_IMAGE, IMAGE, REPO, VERSION, validate_manifest

CHANNEL_RECORD = 'docs/multimodal/CHANNEL_VERIFICATION_CURRENT.json'
DOCS_FILES = (
    'docs-web/Dockerfile', 'docs-web/server.mjs', 'docs-web/index.html',
    'docs-web/app.mjs', 'docs-web/styles.css', 'docs-web/general-content.json',
    'docs-web/knowledge-content.json', 'docs/multimodal/imagevideo-content.json',
    'frontend/public/examples/imagevideo.py', 'frontend/public/examples/imagevideo.mjs',
)


def git(root, *args):
    return subprocess.check_output(['git', *args], cwd=root)


def docs_fingerprint(root, revision):
    tree = git(root, 'ls-tree', '-r', revision, '--', *DOCS_FILES)
    if len(tree.splitlines()) != len(DOCS_FILES):
        raise ValueError('documentation build inputs are incomplete')
    return hashlib.sha256(tree).hexdigest()


def migration_sources(root, revision):
    # Read all blobs at once, including migrations with duplicate numeric prefixes.
    data = git(root, 'archive', '--format=tar', revision, 'backend/migrations')
    files = {}
    with tarfile.open(fileobj=io.BytesIO(data)) as archive:
        for member in archive:
            if not member.name.endswith('.sql'):
                continue
            if not member.isfile() or not re.fullmatch(r'backend/migrations/[A-Za-z0-9_]+\.sql', member.name):
                raise ValueError('invalid migration source')
            files[Path(member.name).name] = archive.extractfile(member).read()
    if not files:
        raise ValueError('missing migration inventory')
    return files


def migration_inventory(files):
    return {name: hashlib.sha256(data.decode('utf-8').replace('\r\n', '\n').replace('\r', '\n')
                                 .strip().encode()).hexdigest()
            for name, data in sorted(files.items())}


def source_metadata(root, version, revision='HEAD', *, require_notes=True):
    if not VERSION.fullmatch(version):
        raise ValueError('expected a stable version')
    commit = git(root, 'rev-parse', '--verify', revision + '^{commit}').decode().strip()

    def blob(name):
        return git(root, 'show', f'{commit}:{name}')

    if blob('backend/cmd/server/VERSION').decode().strip() != version[1:]:
        raise ValueError('server VERSION and release tag disagree')
    if require_notes and not blob(f'docs/multimodal/RELEASE-{version}.md').strip():
        raise ValueError('release notes missing')
    metadata = json.loads(blob('deploy/private-release.json'))
    if (metadata['repository'] != REPO or metadata['image'] != IMAGE or
            metadata['platform'] != 'linux/amd64' or
            # Older releases record an abbreviated upstream revision.
            not re.fullmatch(r'[0-9a-f]{7,40}', metadata['upstream_commit']) or
            not metadata['upstream_version']):
        raise ValueError('release source metadata mismatch')
    # GitHub serves Git blobs even when a Windows checkout uses CRLF.
    record_blob = blob(CHANNEL_RECORD)
    record = json.loads(record_blob)
    if record.get('version') != version or record.get('status') != 'recorded' or not record.get('cases'):
        raise ValueError('Record current real-channel verification before publishing')
    if not any(case.get('verification') in ('real_generation', 'real_connection') and
               case.get('status') == 'completed' for case in record['cases']):
        raise ValueError('At least one completed real-channel verification is required')
    return {
        'repository': REPO, 'image': IMAGE, 'platform': metadata['platform'],
        'version': version, 'commit': commit, 'upstream_commit': metadata['upstream_commit'],
        'upstream_version': metadata['upstream_version'],
        'channel_verification_record': {
            'path': CHANNEL_RECORD, 'sha256': hashlib.sha256(record_blob).hexdigest(),
            'verified_at': record['verified_at'],
        },
    }


def build_manifest(root, version, digest, docs_digest, docs_commit='', docs_inputs='', *, require_notes=False):
    manifest = source_metadata(root, version, require_notes=require_notes)
    files = migration_sources(root, manifest['commit'])
    manifest.update(schema=1, digest=digest, migrations=migration_inventory(files))
    if docs_digest:
        manifest.update(docs_image=DOCS_IMAGE, docs_digest=docs_digest)
    if docs_commit or docs_inputs:
        if not docs_commit or not docs_inputs or docs_fingerprint(root, 'HEAD') != docs_inputs:
            raise ValueError('incorrect documentation build inputs')
        manifest.update(schema=2, docs_commit=docs_commit, docs_inputs=docs_inputs)
    validate_manifest(manifest, version)
    return manifest, files


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('--version', required=True)
    parser.add_argument('--digest', required=True)
    parser.add_argument('--docs-digest', default='')
    parser.add_argument('--docs-commit', default='')
    parser.add_argument('--docs-inputs', default='')
    parser.add_argument('--output', required=True)
    args = parser.parse_args()
    manifest, _ = build_manifest(Path(__file__).resolve().parents[2], args.version, args.digest,
                                 args.docs_digest, args.docs_commit, args.docs_inputs)
    Path(args.output).write_text(json.dumps(manifest, indent=2) + '\n', encoding='utf-8')
