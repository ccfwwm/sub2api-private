import fcntl
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tarfile

os.umask(0o077)
try:
    launcher=Path('/root/sub2api-manage').read_text()
    manager=Path(re.search(r'(/root/sub2api-ops/releases/[0-9a-f]+/manage.py)',launcher).group(1))
    sys.path.insert(0,str(manager.parent))
    from auto_deploy import release_assets, stage_reviewed_migrations
    from controller import atomic_json, manifest_images, IMAGE
    from manage import STATE, inspect
    version='v1.3.13'
    folder=STATE/'verification-assets-v1313'
    folder.mkdir(mode=0o700,exist_ok=False)
    with (STATE/'operations.lock').open('a') as lock:
        fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
        manifest=release_assets(version,folder)
        assert manifest['commit']=='94be784f282c65489124aa8cb44ffb0b9c13fc80'
        app,docs=manifest_images(manifest,version)
        for image in [app,docs]:
            subprocess.run(['docker','pull',image],check=True,stdout=subprocess.DEVNULL)
        identity,docs_identity=inspect(app),inspect(docs)
        for item in [identity,docs_identity]:
            assert item['Os']=='linux' and item['Architecture']=='amd64'
            assert item['Config']['Labels']['org.opencontainers.image.revision']==manifest['commit']
            assert item['Config']['Labels']['org.opencontainers.image.version']==version
        staged=STATE/'releases'/version
        staged.mkdir(mode=0o700,exist_ok=True)
        if (staged/'deployment.json').exists():
            assert json.loads((staged/'deployment.json').read_text())==manifest
        subprocess.run(['docker','tag',app,IMAGE+':'+version],check=True)
        atomic_json(staged/'deployment.json',manifest)
        atomic_json(staged/'image-inspect.json',[identity])
        atomic_json(staged/'docs-image-inspect.json',[docs_identity])
        stage_reviewed_migrations(folder,staged)
        tooling=folder/'manager';tooling.mkdir(mode=0o700)
        allowed={'manage.py','controller.py','media_migrate.py','install-manager.sh','SERVER-MANAGEMENT.md','auto_deploy.py'}
        with tarfile.open(folder/'server-management.tar.gz') as archive:
            assert all(m.name in allowed and m.isfile() for m in archive.getmembers())
            archive.extractall(tooling,filter='data')
        subprocess.run(['sh',str(tooling/'install-manager.sh')],check=True)
        print(json.dumps({'staged':True,'version':version,'commit':manifest['commit'],'app':app,'docs':docs}))
except Exception as error:
    print(json.dumps({'staging_failed':type(error).__name__}))
    raise SystemExit(1) from None

