import copy
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import handler


class SwitchImagesTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        (self.root / 'data').mkdir()
        self.compose = self.root / 'compose.json'
        self.before = {'services': {'app': {'image': 'old-app'}, 'docs': {'image': 'old-docs'}}}
        self.target = copy.deepcopy(self.before)
        self.target['services']['app']['image'] = 'new-app'
        handler.atomic(self.compose, self.before)
        self.started = {name: 'unchanged' for name in (*handler.STATEFUL, handler.DOCS)}
        patches = {
            'COMPOSE': self.compose,
            'inspect': lambda _: {'Config': {'Env': ['IMAGE_DEPLOY_DRAIN_FILE=/app/data/image-worker-drain']}},
            'service_start_times': lambda: self.started,
        }
        for key, value in patches.items():
            handle = patch.object(handler, key, value)
            handle.start()
            self.addCleanup(handle.stop)

    def test_unchanged_docs_are_not_recreated(self):
        with patch.object(handler, 'run') as run, patch.object(handler, 'health'), \
                patch.object(handler, 'verify', return_value={'version': 'v1.3.68'}), \
                patch.object(handler, 'verify_public'):
            handler.switch_images('v1.3.68', self.target, self.before, ['app'], lambda _: None, 'v1.3.67')
        self.assertEqual(run.call_args.args[0][-2:], ['never', 'app'])
        self.assertEqual(handler.read(self.compose)['services']['docs'], self.before['services']['docs'])

    def test_failed_health_restores_only_app(self):
        with patch.object(handler, 'run') as run, \
                patch.object(handler, 'health', side_effect=[ValueError('unhealthy candidate'), None]), \
                patch.object(handler, 'verify', return_value={'version': 'v1.3.67'}), \
                patch.object(handler, 'verify_public'):
            with self.assertRaisesRegex(ValueError, 'unhealthy candidate') as error:
                handler.switch_images('v1.3.68', self.target, self.before, ['app'], lambda _: None, 'v1.3.67')
        self.assertEqual(error.exception.deploy_status, 'failed_rolled_back')
        self.assertEqual([call.args[0][-2:] for call in run.call_args_list], [['never', 'app']] * 2)
        self.assertEqual(handler.read(self.compose), self.before)
        self.assertFalse((self.root / 'data/image-worker-drain').exists())
