import copy
from pathlib import Path
import tempfile
import unittest
from unittest.mock import Mock, patch

import handler
import hot_release as hot


class SwitchImagesTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        (self.root / 'data').mkdir()
        self.compose = self.root / 'compose.json'
        self.before = {'name': 'sub2api', 'services': {
            name: {'image': 'old-' + name, 'ports': [f'127.0.0.1:{ports[0]}:8080'],
                   'container_name': 'sub2api-' + name, 'read_only': True}
            for name, ports in hot.PORTS.items()}}
        self.target = copy.deepcopy(self.before)
        self.target['services']['app']['image'] = 'new-app'
        hot.save(self.compose, self.before)
        self.started = {name: 'unchanged' for name in (*handler.STATEFUL, handler.DOCS)}
        self.calls = []
        self.mock(handler, 'COMPOSE', self.compose)
        self.mock(handler, 'service_start_times', lambda: self.started)
        self.mock(handler, 'verify_public', Mock())
        self.mock(handler, 'verify', Mock(return_value={'version': 'v1.4.1'}))
        self.mock(hot, 'SNIPPETS', self.root)
        for name in hot.PORTS:
            hot.snippet(name).write_text(hot.route(self.before, name))
        self.mock(hot, 'inspect', lambda name: {'Id': 'old-id', 'Config': {'Labels': {
            'com.docker.compose.service': 'app_green'}}})
        self.mock(hot, 'run', Mock(return_value=b'new-id'))
        self.mock(hot, 'ready', Mock())
        self.mock(hot, 'reload_routes', Mock())
        self.mock(hot, 'retire', Mock())

    def mock(self, obj, name, value):
        handle = patch.object(obj, name, value)
        handle.start()
        self.addCleanup(handle.stop)

    def switch(self):
        return handler.switch_images('v1.4.1', self.target, self.before, ['app'],
                                     self.calls.append, 'v1.4.0')

    def test_switch_keeps_docs_data_and_checks_before_retiring(self):
        self.switch()
        self.assertEqual(self.calls, ['starting_candidate', 'switching_ingress', 'draining_previous'])
        self.assertEqual(hot.run.call_args.args[0][-2:], ['never', 'app_green'])
        self.assertEqual(hot.load(self.compose)['services']['docs'], self.before['services']['docs'])
        self.assertEqual(hot.load(self.compose)['services']['app']['ports'], ['127.0.0.1:28081:8080'])
        hot.ready.assert_called_once()
        hot.retire.assert_called_once_with({'app': 'old-id'})
        self.assertFalse((self.root / 'data/image-worker-drain').exists())

    def test_unhealthy_candidate_never_takes_traffic(self):
        hot.ready.side_effect = ValueError('unhealthy candidate')
        handler.verify.return_value = {'version': 'v1.4.0'}
        with self.assertRaisesRegex(ValueError, 'unhealthy candidate') as error:
            self.switch()
        self.assertEqual(error.exception.deploy_status, 'failed_rolled_back')
        self.assertEqual(hot.load(self.compose), self.before)
        hot.reload_routes.assert_not_called()
        self.assertIn(['docker', 'rename', 'old-id', 'sub2api-app'], [c.args[0] for c in hot.run.call_args_list])

    def test_failed_public_probe_restores_old_route_before_removing_rejected_slot(self):
        handler.verify.side_effect = [{'version': 'v1.4.1'}, {'version': 'v1.4.0'}]
        handler.verify_public.side_effect = [ValueError('public failure'), None]
        with self.assertRaisesRegex(ValueError, 'public failure') as error:
            self.switch()
        self.assertEqual(error.exception.deploy_status, 'failed_rolled_back')
        self.assertEqual([call.args[0] for call in hot.reload_routes.call_args_list], [self.target, self.before])
        self.assertEqual(hot.load(self.compose), self.before)
        hot.retire.assert_called_once_with({'app': 'new-id'})

    def test_drift_aborts_before_changes(self):
        hot.snippet('app').write_text('unexpected')
        with self.assertRaisesRegex(ValueError, 'upstream'):
            self.switch()
        hot.run.assert_not_called()

    def test_busy_instance_is_retained(self):
        hot.retire.side_effect = ValueError('active requests')
        with self.assertRaisesRegex(ValueError, 'active requests') as error:
            self.switch()
        self.assertEqual(error.exception.deploy_status, 'failed_needs_inspection')
        self.assertEqual(hot.load(self.compose), self.target)
        hot.reload_routes.assert_called_once()


class HotReleaseTests(unittest.TestCase):
    def test_requires_consecutive_idle_samples(self):
        with patch.object(hot.time, 'sleep'), patch.object(hot, 'run', side_effect=[
                b'{"active":0}', b'{"active":1}', b'{"active":0}', b'{"active":0}', b'{"active":0}']) as run:
            hot.drain('previous')
            self.assertEqual(run.call_count, 5)

    def test_tag_cannot_replace_another_digest(self):
        with patch.object(hot.subprocess, 'run', return_value=Mock(returncode=0, stdout='another')):
            with self.assertRaisesRegex(ValueError, 'another image'):
                hot.tag('app', 'v1.4.1', 'sha256:original')

    def test_candidate_version_checked(self):
        info = {'Image': 'id', 'Id': 'id', 'State': {'Running': True},
                'HostConfig': {'ReadonlyRootfs': True, 'CapDrop': ['ALL'],
                               'SecurityOpt': ['no-new-privileges:true']}, 'Config': {'User': '1000:1000'}}
        config = {'services': {'app': {'container_name': 'app', 'ports': ['127.0.0.1:18081:8080'], 'image': 'ref'}}}
        with patch.object(hot, 'inspect', return_value=info), patch.object(hot, 'health', side_effect=[
                b'ok', b'{"data":{"version":"1.4.0"}}']):
            with self.assertRaisesRegex(ValueError, 'version mismatch'):
                hot.ready(config, ['app'], 'v1.4.1')
