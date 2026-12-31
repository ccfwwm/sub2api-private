"""Fail-closed migration authorization and nontransactional index boundaries."""
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
import reviewed_upgrade as upgrade


class ReviewedUpgradeTests(unittest.TestCase):
    def setUp(self):
        self.sql = Path(__file__).resolve().parents[2] / 'backend/migrations'
        self.before = {'001_init.sql': 'a' * 64}
        self.target = {**self.before, **upgrade.SEALED}

    def test_image_8k_migration_bound_to_reviewed_candidate(self):
        target = {**self.before, **upgrade.IMAGE_8K_SQL}
        files = upgrade.validate('v1.5.1', self.before, target, self.sql)
        with self.assertRaises(ValueError):
            upgrade.validate('v1.5.0', self.before, target, self.sql)
        with self.assertRaises(ValueError):
            upgrade.validate('v1.5.1', self.before, {**target, **upgrade.BILLING_SQL}, self.sql)
        executed = []
        upgrade.apply(files, lambda _, sql: executed.append(sql), None, 'app')
        self.assertEqual(len(executed), 1)
        self.assertIn('ADD COLUMN IF NOT EXISTS image_price_8k DECIMAL(20,8)', executed[0])
        self.assertIn("INSERT INTO schema_migrations(filename,checksum) VALUES('268_group_image_price_8k.sql'", executed[0])
        self.assertTrue(executed[0].endswith('COMMIT;'))

    def test_v153_duplicate_image_price_migration_keeps_268_history(self):
        before = {**self.before, **upgrade.IMAGE_8K_SQL}
        target = {**before, **upgrade.IMAGE_8K_DUPLICATE_SQL}
        files = upgrade.validate(upgrade.IMAGE_8K_DUPLICATE_RELEASE, before, target, self.sql)
        self.assertEqual(['253_group_image_price_8k.sql'], [item[0] for item in files])
        original = (self.sql / '268_group_image_price_8k.sql').read_text(encoding='utf8').replace('\r\n', '\n').strip()
        duplicate = files[0][2]
        self.assertEqual(original, duplicate)
        executed = []
        upgrade.apply(files, lambda _, sql: executed.append(sql), None, 'app')
        self.assertEqual(len(executed), 1)
        self.assertIn('ADD COLUMN IF NOT EXISTS image_price_8k DECIMAL(20,8)', executed[0])
        self.assertIn("INSERT INTO schema_migrations(filename,checksum) VALUES('253_group_image_price_8k.sql'", executed[0])
        self.assertTrue(executed[0].endswith('COMMIT;'))
        with self.assertRaises(ValueError):
            upgrade.validate(upgrade.IMAGE_8K_DUPLICATE_RELEASE, before, {**target, '999_unreviewed.sql': 'f' * 64}, self.sql)

    def test_business_access_migrations_bound_to_v1514(self):
        target = {**self.before, **upgrade.BUSINESS_ACCESS_SQL}
        files = upgrade.validate(upgrade.BUSINESS_ACCESS_RELEASE, self.before, target, self.sql)
        self.assertEqual([item[0] for item in files], list(upgrade.BUSINESS_ACCESS_SQL))
        with self.assertRaises(ValueError):
            upgrade.validate('v1.5.13', self.before, target, self.sql)
        for name in upgrade.BUSINESS_ACCESS_SQL:
            with self.subTest(name=name), self.assertRaises(ValueError):
                upgrade.validate(upgrade.BUSINESS_ACCESS_RELEASE, self.before, {**target, name: 'f' * 64}, self.sql)
        executed = []
        upgrade.apply(files, lambda _, sql: executed.append(sql), lambda _: '', 'sub2api_app')
        self.assertEqual(len(executed), 2)
        self.assertIn('user_concurrency_limit', executed[0])
        self.assertIn("INSERT INTO schema_migrations(filename,checksum) VALUES('269_add_group_user_concurrency_limit.sql'", executed[0])
        self.assertIn('business_roles', executed[1])
        self.assertIn("INSERT INTO schema_migrations(filename,checksum) VALUES('270_add_business_roles.sql'", executed[1])

    def test_media_download_migration_bound_to_v1517(self):
        name = '271_media_artifact_download_tracking.sql'
        before = {**self.before, **upgrade.BUSINESS_ACCESS_SQL}
        target = {**before, **upgrade.MEDIA_DOWNLOAD_SQL}
        files = upgrade.validate('v1.5.17', before, target, self.sql)
        self.assertEqual([row[0] for row in files], [name])
        for version, inventory in [
            ('v1.5.16', target),
            ('v1.5.17', {**target, name: 'f' * 64}),
            ('v1.5.17', {**target, '001_init.sql': 'f' * 64}),
            ('v1.5.17', {**target, '272_extra.sql': 'f' * 64}),
        ]:
            with self.subTest(version=version, inventory=inventory), self.assertRaises(ValueError):
                upgrade.validate(version, before, inventory, self.sql)
        with tempfile.TemporaryDirectory() as directory:
            Path(directory, name).write_text('SELECT 1;')
            with self.assertRaisesRegex(ValueError, 'source checksum'):
                upgrade.validate('v1.5.17', before, target, Path(directory))
        executed = []
        upgrade.apply(files, lambda _, sql: executed.append(sql), None, 'app')
        self.assertEqual(len(executed), 1)
        self.assertIn('expire_after_download boolean NOT NULL DEFAULT false', executed[0])
        self.assertIn('ALTER COLUMN expire_after_download SET DEFAULT true', executed[0])
        self.assertIn(f"INSERT INTO schema_migrations(filename,checksum) VALUES('{name}','{target[name]}')", executed[0])
        self.assertTrue(executed[0].endswith('COMMIT;'))

    def test_ip_allowlist_migration_bound_to_v1518(self):
        name = '272_login_ip_allowlist_manual_sync.sql'
        before = {**self.target, **upgrade.BUSINESS_ACCESS_SQL, **upgrade.MEDIA_DOWNLOAD_SQL}
        target = {**before, **upgrade.IP_ALLOWLIST_SQL}
        files = upgrade.validate(upgrade.IP_ALLOWLIST_RELEASE, before, target, self.sql)
        self.assertEqual([row[0] for row in files], [name])
        for version, inventory in [
            ('v1.5.17', target),
            (upgrade.IP_ALLOWLIST_RELEASE, {**target, name: 'f' * 64}),
            (upgrade.IP_ALLOWLIST_RELEASE, {**target, '001_init.sql': 'f' * 64}),
            (upgrade.IP_ALLOWLIST_RELEASE, {**target, '273_extra.sql': 'f' * 64}),
        ]:
            with self.subTest(version=version, inventory=inventory), self.assertRaises(ValueError):
                upgrade.validate(version, before, inventory, self.sql)
        executed = []
        upgrade.apply(files, lambda _, sql: executed.append(sql), None, 'app')
        self.assertEqual(len(executed), 1)
        self.assertIn('CREATE TABLE IF NOT EXISTS login_ip_allowlist', executed[0])
        self.assertIn("INSERT INTO schema_migrations(filename,checksum) VALUES('272_login_ip_allowlist_manual_sync.sql'", executed[0])
        self.assertTrue(executed[0].endswith('COMMIT;'))

    def test_image_8k_usage_constraint_bound_to_v1523(self):
        name = '273_allow_8k_image_usage.sql'
        before = {**self.target, **upgrade.BUSINESS_ACCESS_SQL, **upgrade.MEDIA_DOWNLOAD_SQL}
        target = {**before, **upgrade.IMAGE_8K_USAGE_REVIEWED_SQL}
        files = upgrade.validate(upgrade.IMAGE_8K_USAGE_RELEASE, before, target, self.sql)
        self.assertEqual([row[0] for row in files], [
            '255_recreate_ops_alert_silences.sql',
            '272_login_ip_allowlist_manual_sync.sql',
            name,
        ])
        for version, inventory in [
            ('v1.5.22', target),
            (upgrade.IMAGE_8K_USAGE_RELEASE, {**target, '255_recreate_ops_alert_silences.sql': 'f' * 64}),
            (upgrade.IMAGE_8K_USAGE_RELEASE, {**target, name: 'f' * 64}),
            (upgrade.IMAGE_8K_USAGE_RELEASE, {**target, '001_init.sql': 'f' * 64}),
            (upgrade.IMAGE_8K_USAGE_RELEASE, {**target, '274_extra.sql': 'f' * 64}),
        ]:
            with self.subTest(version=version, inventory=inventory), self.assertRaises(ValueError):
                upgrade.validate(version, before, inventory, self.sql)
        executed = []
        upgrade.apply(files, lambda _, sql: executed.append(sql), None, 'app')
        self.assertEqual(len(executed), 3)
        self.assertIn('CREATE TABLE IF NOT EXISTS ops_alert_silences', executed[0])
        self.assertIn('ALTER TABLE ops_alert_silences OWNER TO "app";', executed[0])
        self.assertIn("INSERT INTO schema_migrations(filename,checksum) VALUES('255_recreate_ops_alert_silences.sql'", executed[0])
        self.assertTrue(executed[0].endswith('COMMIT;'))
        self.assertIn("INSERT INTO schema_migrations(filename,checksum) VALUES('272_login_ip_allowlist_manual_sync.sql'", executed[1])
        self.assertIn("'8K'", executed[2])
        self.assertIn("INSERT INTO schema_migrations(filename,checksum) VALUES('273_allow_8k_image_usage.sql'", executed[2])
        self.assertTrue(executed[2].endswith('COMMIT;'))

        resumed = upgrade.validate(upgrade.IMAGE_8K_USAGE_RELEASE, {**before, **upgrade.IP_ALLOWLIST_SQL}, target, self.sql)
        self.assertEqual([row[0] for row in resumed], ['255_recreate_ops_alert_silences.sql', name])
        resumed = upgrade.validate(upgrade.IMAGE_8K_USAGE_RELEASE, {**before, **upgrade.OPS_ALERT_SILENCES_SQL}, target, self.sql)
        self.assertEqual([row[0] for row in resumed], ['272_login_ip_allowlist_manual_sync.sql', name])

    def test_login_allowlist_repair_bound_to_v1524(self):
        previous = {
            **self.before,
            **upgrade.BUSINESS_ACCESS_SQL,
            **upgrade.MEDIA_DOWNLOAD_SQL,
            **upgrade.IMAGE_8K_USAGE_REVIEWED_SQL,
        }
        target = {**previous, **upgrade.LOGIN_ALLOWLIST_FIX_SQL}
        files = upgrade.validate(upgrade.LOGIN_ALLOWLIST_FIX_RELEASE, previous, target, self.sql)
        self.assertEqual([row[0] for row in files], list(upgrade.LOGIN_ALLOWLIST_FIX_SQL))
        for version, inventory in [
            ('v1.5.23', target),
            (upgrade.LOGIN_ALLOWLIST_FIX_RELEASE, {**target, next(iter(upgrade.LOGIN_ALLOWLIST_FIX_SQL)): 'f' * 64}),
            (upgrade.LOGIN_ALLOWLIST_FIX_RELEASE, {**target, '001_init.sql': 'f' * 64}),
            (upgrade.LOGIN_ALLOWLIST_FIX_RELEASE, {**target, '274_unreviewed.sql': 'f' * 64}),
        ]:
            with self.subTest(version=version), self.assertRaises(ValueError):
                upgrade.validate(version, previous, inventory, self.sql)
        executed = []
        upgrade.apply(files, lambda _, sql: executed.append(sql), None, 'sub2api_app')
        self.assertEqual(len(executed), 1)
        self.assertIn('GRANT SELECT, INSERT, DELETE ON TABLE login_ip_allowlist TO "sub2api_app";', executed[0])
        self.assertIn('GRANT USAGE ON SEQUENCE login_ip_allowlist_id_seq TO "sub2api_app";', executed[0])
        self.assertIn("INSERT INTO schema_migrations(filename,checksum) VALUES('274_login_allowlist_permissions_and_firewall_ack.sql'", executed[0])
        self.assertTrue(executed[0].endswith('COMMIT;'))

        from_v1517 = {
            **self.before,
            **upgrade.BUSINESS_ACCESS_SQL,
            **upgrade.MEDIA_DOWNLOAD_SQL,
        }
        direct_target = {**from_v1517, **upgrade.LOGIN_ALLOWLIST_FIX_REVIEWED_SQL}
        direct = upgrade.validate(upgrade.LOGIN_ALLOWLIST_FIX_RELEASE, from_v1517, direct_target, self.sql)
        self.assertEqual([row[0] for row in direct], [
            '255_recreate_ops_alert_silences.sql',
            '272_login_ip_allowlist_manual_sync.sql',
            '273_allow_8k_image_usage.sql',
            '274_login_allowlist_permissions_and_firewall_ack.sql',
        ])

    def test_billing_migration_bound_to_reviewed_candidate(self):
        target = {**self.before, **upgrade.BILLING_SQL}
        files = upgrade.validate(upgrade.BILLING_RELEASE, self.before, target, self.sql)
        with self.assertRaises(ValueError):
            upgrade.validate('v1.3.74', self.before, target, self.sql)
        executed = []
        upgrade.apply(files, lambda _, sql: executed.append(sql), None, 'app')
        self.assertEqual(len(executed), 1)
        self.assertIn('ALTER TABLE billing_orders OWNER TO "app"', executed[0])
        self.assertIn('ALTER FUNCTION billing_apply_credit() OWNER TO "app"', executed[0])
        self.assertTrue(executed[0].endswith('COMMIT;'))

    def test_only_exact_reviewed_sources_and_historical_inventory_are_accepted(self):
        files = upgrade.validate(upgrade.VERSION, self.before, self.target, self.sql)
        self.assertEqual(len(files), 6)
        for version, before, target in [
            ('v1.3.27', self.before, self.target),
            (upgrade.VERSION, self.before, {**self.target, '263_evil.sql': 'a' * 64}),
            (upgrade.VERSION, self.before, {**self.target, '001_init.sql': 'b' * 64}),
            (upgrade.VERSION, self.before, {k: v for k, v in self.target.items() if k != '001_init.sql'}),
        ]:
            with self.assertRaises(ValueError):
                upgrade.validate(version, before, target, self.sql)

    def test_tampered_source_is_rejected_even_with_a_trusted_manifest(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for name in upgrade.SEALED:
                (root / name).write_bytes((self.sql / name).read_bytes())
            (root / next(iter(upgrade.SEALED))).write_text('DROP TABLE users;')
            with self.assertRaises(ValueError):
                upgrade.validate(upgrade.VERSION, self.before, self.target, root)

    def test_completed_prefix_can_resume_without_reapplying_it(self):
        first = next(iter(upgrade.SEALED))
        files = upgrade.validate(upgrade.VERSION, {**self.before, first: upgrade.SEALED[first]}, self.target, self.sql)
        self.assertEqual(len(files), 5)
        self.assertNotIn(first, [item[0] for item in files])

    def test_failed_index_is_repaired_and_receipt_waits_for_valid_index(self):
        files = upgrade.validate(upgrade.VERSION, self.before, self.target, self.sql)[:1]
        calls = []
        answers = iter(['false', 'true'])
        upgrade.apply(files, lambda settings, sql: calls.append((settings, sql)), lambda _: next(answers), 'sub2api_app')
        self.assertIn('DROP INDEX CONCURRENTLY', calls[0][1])
        self.assertNotIn('BEGIN;', calls[1][1])
        self.assertIn('INSERT INTO schema_migrations', calls[2][1])
        calls.clear()
        answers = iter(['missing', 'false'])
        with self.assertRaises(ValueError):
            upgrade.apply(files, lambda settings, sql: calls.append((settings, sql)), lambda _: next(answers), 'sub2api_app')
        self.assertFalse(any('INSERT INTO schema_migrations' in sql for _, sql in calls))

    def test_invalid_application_role_cannot_reach_sql(self):
        with self.assertRaises(ValueError):
            upgrade.apply([], lambda *args: self.fail('executed SQL'), lambda _: '', 'app; DROP TABLE users;')

    def test_login_firewall_release_requires_explicit_review_and_preserves_inventory(self):
        before = {**self.target, '263_media_artifact_delivery.sql': 'b' * 64}
        target = {**before, **upgrade.LOGIN_FIREWALL_SEALED}
        with patch.object(upgrade, 'reviewed_login_firewall_release', return_value=None):
            with self.assertRaises(ValueError):
                upgrade.validate('v1.3.56', before, target, self.sql)
        with patch.object(upgrade, 'reviewed_login_firewall_release', return_value='v1.3.56'):
            files = upgrade.validate('v1.3.56', before, target, self.sql)
            self.assertEqual(['264_login_protection.sql'], [item[0] for item in files])
            with self.assertRaises(ValueError):
                upgrade.validate('v1.3.57', before, target, self.sql)
            incomplete = {k: v for k, v in target.items() if k != '263_media_artifact_delivery.sql'}
            with self.assertRaises(ValueError):
                upgrade.validate('v1.3.56', before, incomplete, self.sql)
        calls = []
        upgrade.apply(files, lambda settings, sql: calls.append((settings, sql)), lambda _: '', 'sub2api_app')
        self.assertIn('ALTER TABLE login_ip_bans OWNER TO "sub2api_app";', calls[0][1])


if __name__ == '__main__':
    unittest.main()
