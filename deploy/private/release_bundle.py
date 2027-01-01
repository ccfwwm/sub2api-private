#!/usr/bin/env python3
"""Shared preflight, documentation provenance and public assets for release and recovery."""
import argparse
import hashlib
import json
from pathlib import Path
import re

from controller import validate_manifest
from package_manager import package
from release_manifest import (
    build_manifest, docs_fingerprint, git, migration_inventory, migration_sources, source_metadata,
)


def previous_manifest(folder, version):
    data = (folder / 'deployment.json').read_bytes()
    lines = (folder / 'checksums.txt').read_text().splitlines()
    expected = [line for line in lines if line.split()[-1:] == ['deployment.json']]
    if expected != [hashlib.sha256(data).hexdigest() + '  deployment.json']:
        raise ValueError('previous release manifest checksum mismatch')
    previous = json.loads(data)
    validate_manifest(previous, version)
    return previous


def check_history(previous, target):
    if any(target.get(name) != digest for name, digest in previous['migrations'].items()):
        raise ValueError('published migrations changed or disappeared')


def write_assets(output, manifest, sources, docs_receipt):
    validate_manifest(manifest, manifest['version'])
    if manifest.get('schema') != 2 or migration_inventory(sources) != manifest['migrations']:
        raise ValueError('incomplete production inventory')
    docs, = json.loads(docs_receipt)
    if (docs['Os'] != 'linux' or docs['Architecture'] != 'amd64' or
            docs['Config']['Labels']['org.opencontainers.image.revision'] != manifest['docs_commit']):
        raise ValueError('documentation image source mismatch')

    # Public SQL attachments have historically started at 242. Include *every*
    # filename from that point, even with the same prefix. The full inventory
    # above is always checked. Attachment selection never grants SQL approval.
    assets = {
        'deployment.json': (json.dumps(manifest, indent=2) + '\n').encode(),
        'docs-image-inspect.json': docs_receipt,
    }
    for name, data in sorted(sources.items()):
        prefix = re.match(r'\d+', name)
        if not prefix or int(prefix.group()) >= 242:
            assets[name] = data

    output.mkdir(parents=True, exist_ok=False)
    checksums = []
    for name, data in assets.items():
        (output / name).write_bytes(data)
        checksums.append(f'{hashlib.sha256(data).hexdigest()}  {name}\n')
    (output / 'checksums.txt').write_text(''.join(checksums), encoding='ascii')


def bundle(root, args):
    docs_receipt = args.inspect.read_bytes()
    docs_commit = json.loads(docs_receipt)[0]['Config']['Labels']['org.opencontainers.image.revision']
    if not re.fullmatch(r'[0-9a-f]{40}', docs_commit):
        raise ValueError('invalid documentation image revision')
    fingerprint = docs_fingerprint(root, 'HEAD')
    reused = docs_commit != git(root, 'rev-parse', 'HEAD').decode().strip()
    if reused:
        # Require both matching source and a trusted prior digest on recovery.
        git(root, 'merge-base', '--is-ancestor', docs_commit, 'HEAD')
        if docs_fingerprint(root, docs_commit) != fingerprint:
            raise ValueError('reused documentation inputs differ')
    manifest, files = build_manifest(root, args.version, args.digest, args.docs_digest, docs_commit,
                                      fingerprint, require_notes=not args.candidate)
    previous = previous_manifest(args.previous, args.previous_tag)
    check_history(previous, manifest['migrations'])
    if reused and (
            previous.get('schema') != 2 or previous.get('docs_commit') != docs_commit or previous.get('docs_inputs') != fingerprint or
            previous.get('docs_digest') != args.docs_digest):
        raise ValueError('reused documentation digest is not bound to the prior public release')
    write_assets(args.output, manifest, files, docs_receipt)
    package(root, args.output / 'server-management.tar.gz')
    (args.output / 'management-source.txt').write_text(manifest['commit'] + '\n', encoding='ascii')
    with (args.output / 'management-checksums.txt').open('w', encoding='ascii') as checksums:
        for name in ('server-management.tar.gz', 'management-source.txt'):
            checksums.write(f'{hashlib.sha256((args.output / name).read_bytes()).hexdigest()}  {name}\n')


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('command', choices=('check', 'docs', 'bundle'))
    parser.add_argument('--revision', default='HEAD')
    parser.add_argument('--version')
    parser.add_argument('--candidate', action='store_true')
    parser.add_argument('--previous', type=Path)
    parser.add_argument('--previous-tag')
    parser.add_argument('--digest')
    parser.add_argument('--docs-digest')
    parser.add_argument('--inspect', type=Path, default=Path('docs-image-inspect.json'))
    parser.add_argument('--output', type=Path, default=Path('release-assets'))
    args = parser.parse_args()
    root = Path.cwd()
    if args.command == 'check':
        version = args.version or 'v' + git(root, 'show', args.revision + ':backend/cmd/server/VERSION').decode().strip()
        metadata = source_metadata(root, version, args.revision, require_notes=not args.candidate)
        files = migration_sources(root, metadata['commit'])
        if args.previous:
            check_history(previous_manifest(args.previous, args.previous_tag), migration_inventory(files))
        print(f"{version} {metadata['commit']} · {len(files)} migrations · source metadata verified")
    elif args.command == 'docs':
        previous = previous_manifest(args.previous, args.previous_tag)
        if previous.get('schema') == 2 and previous['docs_inputs'] == docs_fingerprint(root, 'HEAD'):
            print('digest=' + previous['docs_digest'])
    else:
        bundle(root, args)


if __name__ == '__main__':
    main()
