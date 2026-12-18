"""Host-only daily backup and weekly recovery verification."""
import argparse
import fcntl
from datetime import datetime, timedelta, timezone
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import time
from uuid import uuid4

from gateway import STATE, atomic, inspect, read, run
from handler import PG, controller


ROOT = STATE / 'scheduled-backups'
STAMP = re.compile(r'\d{8}T\d{6}Z')


def restore(backup, c):
    name = 'sub2api-backup-verify-' + uuid4().hex[:12]
    image = inspect(PG)['Image']
    run(['docker', 'run', '-d', '--name', name, '--network', 'none',
         '-e', 'POSTGRES_HOST_AUTH_METHOD=trust', '-e', 'POSTGRES_USER=sub2api',
         '-e', 'POSTGRES_DB=sub2api', image])
    try:
        for _ in range(90):
            if subprocess.run(['docker', 'exec', name, 'pg_isready', '-h', '127.0.0.1',
                               '-U', 'sub2api', '-d', 'sub2api'], capture_output=True).returncode == 0:
                break
            time.sleep(1)
        else:
            raise ValueError('isolated PostgreSQL did not start')
        with (backup / 'database.dump').open('rb') as dump:
            subprocess.run(['docker', 'exec', '-i', name, 'pg_restore', '-U', 'sub2api',
                            '-d', 'sub2api', '--no-owner', '--no-privileges', '--exit-on-error'],
                           stdin=dump, check=True, timeout=1800)
        expected = read(backup / 'protected-snapshot.json')
        actual = {table: c.sql(c.fingerprint_sql(table), name) for table in expected}
        if not expected or actual != expected:
            raise ValueError('isolated restore fingerprints differ')
    finally:
        run(['docker', 'rm', '-fv', name], timeout=60)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('action', choices=('backup', 'verify'))
    args = parser.parse_args()
    os.umask(0o077)
    ROOT.mkdir(mode=0o700, parents=True, exist_ok=True)
    c = controller()
    with (STATE / 'operations.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        now = datetime.now(timezone.utc)
        stamp = now.strftime('%Y%m%dT%H%M%SZ')
        if args.action == 'backup':
            with tempfile.TemporaryDirectory(dir=ROOT, prefix='.partial-') as temp:
                path = Path(temp) / 'payload'
                path.mkdir(mode=0o700)
                c.backup_database(path)
                path.rename(ROOT / stamp)
            cutoff = (now - timedelta(days=14)).strftime('%Y%m%dT%H%M%SZ')
            for path in ROOT.iterdir():
                if not path.is_symlink() and path.is_dir() and STAMP.fullmatch(path.name) and path.name < cutoff:
                    shutil.rmtree(path)
            print('PostgreSQL backup published:', stamp)
        else:
            backups = sorted(path for path in ROOT.iterdir()
                             if not path.is_symlink() and path.is_dir() and STAMP.fullmatch(path.name))
            freshness = (now - timedelta(days=2)).strftime('%Y%m%dT%H%M%SZ')
            if not backups or backups[-1].name < freshness:
                raise ValueError('no recent complete PostgreSQL backup')
            restore(backups[-1], c)
            atomic(ROOT / 'last-restore-verification.json', {'at': stamp, 'backup': backups[-1].name})
            print('Isolated PostgreSQL restore verified:', backups[-1].name)


if __name__ == '__main__':
    main()
