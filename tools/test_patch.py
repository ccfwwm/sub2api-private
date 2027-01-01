"""Select local feedback checks. Release CI always runs its own mandatory gates."""
import argparse
import os
from pathlib import Path
import shlex
import subprocess
import sys
import time

ROOT = Path(__file__).resolve().parents[1]
FRONT = ('pnpm', '--dir', 'frontend')
GO = ('go', 'test', '-tags=unit')


def changed_paths(base):
    def git(*args):
        return subprocess.check_output(['git', *args], cwd=ROOT)
    sha = git('rev-parse', '--verify', '--end-of-options', base + '^{commit}').strip().decode('ascii')
    changed = git('diff', '--no-renames', '--name-only', '-z', sha, '--')
    extra = git('ls-files', '-z', '--others', '--exclude-standard')
    return {os.fsdecode(name) for name in (changed + extra).split(b'\0') if name}


def select_checks(paths):
    if not paths:
        return [('make', 'test-smoke')]
    release = full_frontend = full_backend = False
    frontend, packages = set(), set()
    for name in paths:
        path = Path(name)
        if name.startswith('frontend/'):
            src = path.relative_to('frontend')
            if not name.startswith(('frontend/src/views/', 'frontend/src/components/')) or \
                    name.startswith(('frontend/src/components/common/', 'frontend/src/components/layout/')):
                full_frontend = True
                continue
            if name.endswith(('.spec.ts', '.test.ts')) and (ROOT / path).exists():
                frontend.add(str(src))
            else:
                # Include all named variants, e.g. View.mobile.spec.ts. Widen
                # the run for deletions and sources without matching specs.
                tests = [str(test.relative_to(ROOT / 'frontend'))
                         for test in (ROOT / path.parent / '__tests__').glob('*.spec.ts')
                         if test.name.startswith(path.stem + '.')]
                if not tests or not (ROOT / path).is_file():
                    full_frontend = True
                frontend.update(tests)
        elif name.startswith('backend/'):
            directory = path.parent.relative_to('backend')
            if (path.suffix != '.go' or not name.startswith(('backend/internal/', 'backend/cmd/'))
                    or name.startswith(('backend/internal/pkg/', 'backend/internal/config/', 'backend/internal/service/',
                                        'backend/internal/repository/', 'backend/internal/domain/'))
                    or not list((ROOT / path.parent).glob('*.go'))):
                full_backend = True
            packages.add('./' + str(directory))
        elif name.startswith(('deploy/', '.github/', 'tools/', 'docs/multimodal/', 'Dockerfile', '.dockerignore')):
            release = True
        elif name == 'Makefile' or not name.endswith('.md'):
            release = full_frontend = full_backend = True
    commands = []
    if release:
        commands.extend([('make', 'test-release', 'check-release'),
                         (sys.executable, '-m', 'unittest', 'discover', '-s', 'tools', '-p', 'test_*.py')])
    if full_backend or packages:
        commands.append(GO + (('./...',) if full_backend else tuple(sorted(packages))))
    if full_frontend:
        commands.extend([FRONT + ('exec', 'vitest', 'run'), FRONT + ('run', 'lint:check')])
    elif frontend:
        frontend.add('src/router/__tests__/loadRecovery.spec.ts')
        commands.append(FRONT + ('exec', 'vitest', 'run', *sorted(frontend)))
    if full_frontend or frontend:
        commands.append(FRONT + ('run', 'typecheck'))
    return commands or [('make', 'test-smoke')]


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--base', default=os.environ.get('PATCH_BASE', 'HEAD'))
    parser.add_argument('--dry-run', action='store_true')
    args = parser.parse_args()
    started = time.monotonic()
    for command in select_checks(changed_paths(args.base)):
        cwd = 'backend' if command[0] == 'go' else '.'
        print(f'[{cwd}] {shlex.join(command)}', flush=True)
        if args.dry_run:
            continue
        code = subprocess.call(command, cwd=ROOT / cwd)
        print(f'elapsed {time.monotonic() - started:.1f}s, exit {code}', flush=True)
        if code:
            return code
    return 0


if __name__ == '__main__':
    sys.exit(main())
