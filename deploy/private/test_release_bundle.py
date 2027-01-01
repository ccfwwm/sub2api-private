"""Offline tests for production and recovery packaging. No Docker or GitHub access."""
import hashlib
import json
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

from auto_deploy import REVIEWED_MIGRATION_ASSETS
from controller import docs_revision
from release_bundle import bundle, check_history, previous_manifest, write_assets
from release_manifest import (
    DOCS_FILES, build_manifest, docs_fingerprint, git, migration_inventory, source_metadata,
)


class ReleaseBundleTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.root = Path(__file__).resolve().parents[2]
        cls.commit = git(cls.root, 'rev-parse', 'HEAD').decode().strip()
        cls.version = 'v' + git(cls.root, 'show', 'HEAD:backend/cmd/server/VERSION').decode().strip()
        cls.fingerprint = docs_fingerprint(cls.root, 'HEAD')
        cls.manifest, cls.sources = build_manifest(
            cls.root, cls.version, 'sha256:' + 'a' * 64, 'sha256:' + 'b' * 64, cls.commit, cls.fingerprint)

    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        folder = Path(temp.name)
        self.args = SimpleNamespace(
            inspect=folder / 'docs.json', output=folder / 'out', previous=folder / 'before',
            version=self.version, previous_tag='v1.5.0', candidate=False,
            digest=self.manifest['digest'], docs_digest=self.manifest['docs_digest'])
        self.args.previous.mkdir()
        self.previous = dict(self.manifest, version=self.args.previous_tag)
        self.set_previous(self.previous)
        self.args.inspect.write_bytes(self.receipt(self.commit))

    @staticmethod
    def receipt(commit):
        return json.dumps([{'Os': 'linux', 'Architecture': 'amd64',
                            'Config': {'Labels': {'org.opencontainers.image.revision': commit}}}]).encode()

    def set_previous(self, data):
        payload = json.dumps(data).encode()
        (self.args.previous / 'deployment.json').write_bytes(payload)
        (self.args.previous / 'checksums.txt').write_text(hashlib.sha256(payload).hexdigest() + '  deployment.json\n')

    def test_exact_tree_bundle_covers_production_assets_and_checksums(self):
        bundle(self.root, self.args)
        output = self.args.output
        manifest = json.loads((output / 'deployment.json').read_text())
        self.assertEqual(manifest, self.manifest)
        self.assertEqual(manifest['schema'], 2)
        self.assertEqual((output / 'management-source.txt').read_text().strip(), self.commit)
        expected = set(REVIEWED_MIGRATION_ASSETS) | {
            '243_media_tasks_and_pricing.sql', '244_unified_media_model_pricing.sql',
            '245_unified_media_account_cost.sql', '255_recreate_ops_alert_silences.sql',
            '256_channel_monitor_policy_and_runs.sql', '264_login_protection.sql',
            '265_ollama_cloud_channel_monitor_provider.sql', '274_login_allowlist_permissions_and_firewall_ack.sql',
        }
        self.assertTrue(expected <= {path.name for path in output.glob('*.sql')})
        checks = set()
        for checksum in ('checksums.txt', 'management-checksums.txt'):
            for line in (output / checksum).read_text().splitlines():
                digest, name = line.split()
                self.assertNotIn(name, checks)
                checks.add(name)
                self.assertEqual(digest, hashlib.sha256((output / name).read_bytes()).hexdigest())
                if name.endswith('.sql'):
                    self.assertEqual((output / name).read_bytes(), self.sources[name])
        self.assertEqual(checks, {path.name for path in output.iterdir()} - {'checksums.txt', 'management-checksums.txt'})

    def test_reuse_needs_matching_ancestor_tree_and_prior_digest(self):
        prior = 'f' * 40
        self.args.inspect.write_bytes(self.receipt(prior))
        self.set_previous(dict(self.previous, docs_commit=prior))
        with patch('release_bundle.git', return_value=self.commit.encode()) as git_read, \
                patch('release_bundle.docs_fingerprint', side_effect=[self.fingerprint, '1' * 64]):
            with self.assertRaisesRegex(ValueError, 'inputs differ'):
                bundle(self.root, self.args)
            git_read.assert_called_with(self.root, 'merge-base', '--is-ancestor', prior, 'HEAD')
        self.assertFalse(self.args.output.exists())
        with patch('release_bundle.git', return_value=self.commit.encode()), \
                patch('release_bundle.docs_fingerprint', return_value=self.fingerprint):
            digest = self.args.docs_digest
            self.args.docs_digest = 'sha256:' + 'e' * 64
            with self.assertRaisesRegex(ValueError, 'prior public release'):
                bundle(self.root, self.args)
            self.args.docs_digest = digest
            bundle(self.root, self.args)
        self.assertEqual(json.loads((self.args.output / 'deployment.json').read_text())['docs_commit'], prior)

    def test_legacy_receipt_does_not_override_application_commit(self):
        self.assertEqual(docs_revision(dict(self.manifest, schema=1, docs_commit='f' * 40)), self.commit)
        self.assertEqual(docs_revision(dict(self.manifest, docs_commit='f' * 40)), 'f' * 40)

    def test_preflight_rejects_wrong_version_and_damaged_or_duplicated_checksum(self):
        with self.assertRaisesRegex(ValueError, 'VERSION'):
            source_metadata(self.root, 'v0.0.0')
        checksum = self.args.previous / 'checksums.txt'
        for value in ('0' * 64 + '  deployment.json\n', checksum.read_text() * 2):
            checksum.write_text(value)
            with self.assertRaisesRegex(ValueError, 'checksum'):
                previous_manifest(self.args.previous, self.args.previous_tag)

    def test_rejects_modified_deleted_and_missing_sql(self):
        before = {'migrations': {'001_first.sql': 'a' * 64}}
        check_history(before, {**before['migrations'], '002_next.sql': 'b' * 64})
        for target in ({}, {'001_first.sql': 'b' * 64}):
            with self.assertRaisesRegex(ValueError, 'changed or disappeared'):
                check_history(before, target)
        files = dict(self.sources)
        files.pop('256_channel_monitor_policy_and_runs.sql')
        with self.assertRaisesRegex(ValueError, 'incomplete'):
            write_assets(self.args.output, self.manifest, files, self.receipt(self.commit))
        self.assertFalse(self.args.output.exists())
        self.assertEqual(migration_inventory({'x': b'\r\nSELECT 1;\r\n'}),
                         migration_inventory({'x': b'SELECT 1;'}))

    def test_documentation_fingerprint_covers_docker_inputs(self):
        lines = (self.root / 'docs-web/Dockerfile').read_text().splitlines()
        paths = {item for line in lines if line.startswith('COPY ') for item in line.split()[1:-1]}
        self.assertEqual(paths | {'docs-web/Dockerfile'}, set(DOCS_FILES))

    def test_gates_keep_verified_frontend_and_all_source_checks(self):
        workflow = (self.root / '.github/workflows/release.yml').read_text()
        self.assertIn('needs: [validate, go-security, unit, lint, integration, contracts, frontend]', workflow)
        self.assertIn('all(.[]; .result == "success")', workflow)
        self.assertIn('needs: [validate, test]', workflow)
        self.assertIn('MEDIA_TEST_DATABASE_URL:', workflow)
        self.assertIn('make test-embed', workflow)
        self.assertIn('FRONTEND_STAGE=frontend-verified', workflow)
        self.assertIn('SHA256: ${{ needs.test.outputs.sha256 }}', workflow)
        self.assertLess(workflow.index('sha256sum -c -'), workflow.index('docker/build-push-action@'))


if __name__ == '__main__':
    unittest.main()
