import hashlib
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch, Mock

import gateway
import handler
import online


class OnlineTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.patch(online, 'STATE', self.root)
        self.patch(gateway, 'STATE', self.root)
        self.live = dict(version='v1.5.0', app_image='a', docs_image='docs')
        self.patch(handler, 'verify', Mock(return_value=self.live))
        self.patch(handler, 'controller', Mock(return_value=Mock(migrations=lambda: {'test': 'x'})))
        self.submit = self.patch(gateway, 'submit', Mock())
        self.patch(online, 'latest_job', Mock(return_value=None))

    def patch(self, obj, key, val):
        ctx = patch.object(obj, key, val)
        self.addCleanup(ctx.stop)
        return ctx.start()

    def release(self, version, migrations=None):
        root = self.root / 'staged'
        root.mkdir(exist_ok=True)
        data = version.encode()
        digest = hashlib.sha256(data).hexdigest()
        archive = root / (digest + '.tar.gz')
        archive.write_bytes(data)
        gateway.atomic(root / (version + '.json'), dict(version=version, digest=digest,
                       migrations=migrations or {'test': 'x'}, notes='notes', published_at=''))
        return archive

    def command(self, tag, action='deploy', **kwargs):
        return online.request(dict(dict(version=tag, action=action, current_version='v1.5.0', confirm=True), **kwargs))

    def test_only_newer_staged_matching_schema_can_run(self):
        for v in ['v1.5.1', 'v1.5.10', 'v1.5.2', 'v1.5.0', 'v1.4.4']:
            self.release(v)
        self.release('v1.6.0', {'test': 'other'})
        self.assertEqual([r['version'] for r in online.inventory()['releases']], ['v1.5.10', 'v1.5.2', 'v1.5.1'])
        for tag in ['v1.4.4', 'v1.5.0', 'v1.6.0', 'v1.5.2-rc', 'v1.7.0', '../test']:
            with self.assertRaises(ValueError):
                self.command(tag)
        self.submit.assert_not_called()
        self.command('v1.5.2')
        job = self.submit.call_args.args[0]
        self.assertEqual(job['revision'], 'v1.5.2')
        self.assertEqual((self.root / (job['id'] + '.tar.gz')).read_bytes(), b'v1.5.2')

    def test_rejects_stale_duplicate_or_tampered_release(self):
        archive = self.release('v1.5.1')
        for kwargs in [dict(current_version='v1.4.4'), dict(confirm=False), dict(action='shell')]:
            with self.assertRaises(ValueError):
                self.command('v1.5.1', **kwargs)
        online.latest_job.return_value = dict(status='running')
        with self.assertRaises(ValueError):
            self.command('v1.5.1')
        online.latest_job.return_value = None
        archive.write_bytes(b'changed')
        with self.assertRaises(ValueError):
            self.command('v1.5.1')
        self.submit.assert_not_called()

    def test_restore_requires_contiguous_verified_history(self):
        def receipt(ident, version, image, previous, older):
            root = self.root / (ident*32 + '-source')
            root.mkdir()
            gateway.atomic(self.root / (ident*32 + '.json'), dict(status='succeeded'))
            gateway.atomic(root / 'rollback.json', dict(version=version, new_image=image, migrations={'test':'x'},
                           previous=dict(version=previous, app_image=older, docs_image='docs'), services=['app'],
                           compose=dict(services=dict(app=dict(image=older), docs=dict(image='docs')))))
        receipt('1', 'v1.5.0', 'a', 'v1.4.4', 'b')
        receipt('2', 'v1.4.4', 'b', 'v1.4.3', 'c')
        self.patch(gateway, 'inspect', lambda name: {'Id': name})
        self.assertEqual(online.inventory()['rollbacks'], ['v1.4.4', 'v1.4.3'])
        self.command('v1.4.3', 'rollback')
        job = self.submit.call_args.args[0]
        self.assertEqual(job['history_target'], 'v1.4.3')
        self.live['app_image'] = 'different'
        with self.assertRaises(ValueError):
            online.restore(job, lambda _: None)
        self.assertEqual(online.inventory()['rollbacks'], [])
