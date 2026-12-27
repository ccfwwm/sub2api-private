from collections import Counter
import hashlib
import io
import json
import unittest
import tempfile
from datetime import datetime, timedelta, timezone
from pathlib import Path
import os

import media_retention as retention


class RetentionTests(unittest.TestCase):
    def test_delivery_uses_later_evidence_then_stays_fixed(self):
        now = datetime.now(timezone.utc)
        row = dict(available=True, completed_at=now-timedelta(days=10), created_at=now-timedelta(days=11),
                   delivered_at=None, unavailable_reason=None, size_bytes=1)
        with tempfile.TemporaryDirectory() as directory:
            asset = Path(directory, 'video')
            asset.write_bytes(b'x')
            mtime = (now - timedelta(days=6)).timestamp()
            os.utime(asset, (mtime, mtime))
            delivered, reason = retention.classify(row, asset.stat(), now, timedelta(days=7))
            self.assertIsNone(reason)
            self.assertEqual(retention.classify(row, asset.stat(), now, timedelta(days=3))[1], 'expired')
            self.assertIsNone(retention.classify(row, asset.stat(), now, timedelta(days=14))[1])
            row['delivered_at'] = delivered
            self.assertEqual(retention.classify(row, asset.stat(), delivered + timedelta(days=7), timedelta(days=7))[1], 'expired')

    def test_missing_is_not_reclaimable(self):
        row = dict(available=True, delivered_at=None, unavailable_reason=None,
                   created_at=retention.MIGRATION_END-timedelta(days=1))
        self.assertEqual(retention.classify(row,None,datetime.now(timezone.utc), timedelta(days=7)), (None, 'missing_at_migration'))

    def test_first_accessed_media_uses_post_download_window(self):
        now = datetime.now(timezone.utc)
        first_accessed = now - timedelta(hours=25)
        row = dict(
            available=True,
            completed_at=now - timedelta(days=10),
            created_at=now - timedelta(days=11),
            delivered_at=now - timedelta(days=9),
            first_accessed_at=first_accessed,
            expire_after_download=True,
            last_accessed_at=first_accessed,
            active_downloads=0,
            download_lease_until=None,
            unavailable_reason=None,
            size_bytes=1,
        )
        with tempfile.TemporaryDirectory() as directory:
            asset = Path(directory, 'video')
            asset.write_bytes(b'x')
            delivered, reason = retention.classify(row, asset.stat(), now, timedelta(days=7), timedelta(hours=24))
        self.assertEqual(delivered, row['delivered_at'])
        self.assertEqual(reason, 'expired_after_download')

    def test_existing_downloaded_artifact_keeps_original_window(self):
        now = datetime.now(timezone.utc)
        delivered = now - timedelta(days=3)
        row = dict(available=True, delivered_at=delivered, first_accessed_at=now - timedelta(hours=26),
                   expire_after_download=False, unavailable_reason=None, size_bytes=1)
        with tempfile.TemporaryDirectory() as directory:
            asset = Path(directory, 'legacy')
            asset.write_bytes(b'x')
            self.assertEqual(retention.classify(row, asset.stat(), now, timedelta(days=7)), (delivered, None))
            self.assertEqual(retention.classify(row, asset.stat(), delivered + timedelta(days=7),
                                                timedelta(days=7)), (delivered, 'expired'))

    def test_active_download_and_lease_protect_media(self):
        now = datetime.now(timezone.utc)
        for row in (
            dict(active_downloads=1, download_lease_until=now + timedelta(minutes=5), unavailable_reason=None),
            dict(active_downloads=3, download_lease_until=now + timedelta(minutes=5), unavailable_reason=None),
        ):
            row.update(
                available=True,
                completed_at=now - timedelta(days=20),
                created_at=now - timedelta(days=21),
                delivered_at=now - timedelta(days=20),
                first_accessed_at=now - timedelta(days=2),
                expire_after_download=True,
                size_bytes=1,
            )
            with tempfile.TemporaryDirectory() as directory:
                asset = Path(directory, 'video')
                asset.write_bytes(b'x')
                self.assertIsNone(retention.classify(row, asset.stat(), now, timedelta(days=7), timedelta(hours=24))[1])

    def test_expired_download_lease_does_not_block_cleanup(self):
        now = datetime.now(timezone.utc)
        row = dict(
            available=True,
            completed_at=now - timedelta(days=10),
            created_at=now - timedelta(days=11),
            delivered_at=now - timedelta(days=9),
            first_accessed_at=now - timedelta(hours=25),
            expire_after_download=True,
            active_downloads=1,
            download_lease_until=now - timedelta(minutes=1),
            unavailable_reason=None,
            size_bytes=1,
        )
        with tempfile.TemporaryDirectory() as directory:
            asset = Path(directory, 'video')
            asset.write_bytes(b'x')
            self.assertEqual(retention.classify(row, asset.stat(), now, timedelta(days=7), timedelta(hours=24))[1], 'expired_after_download')

    def test_first_access_expiry_ignores_newer_mtime(self):
        now = datetime.now(timezone.utc)
        first_accessed = now - timedelta(hours=25)
        row = dict(
            available=True,
            completed_at=now - timedelta(days=10),
            created_at=now - timedelta(days=11),
            delivered_at=now - timedelta(days=9),
            first_accessed_at=first_accessed,
            expire_after_download=True,
            active_downloads=0,
            download_lease_until=None,
            unavailable_reason=None,
            size_bytes=1,
        )
        with tempfile.TemporaryDirectory() as directory:
            asset = Path(directory, 'video')
            asset.write_bytes(b'x')
            # The classifier must still report expiry.  The process deletion
            # path deliberately skips the mtime guard for this reason.
            os.utime(asset, (now.timestamp(), now.timestamp()))
            self.assertEqual(retention.classify(row, asset.stat(), now, timedelta(days=7), timedelta(hours=24))[1], 'expired_after_download')

    def test_old_media_content_is_replaced_by_a_digest(self):
        source = 'data:image/png;base64,' + 'a'*8192
        receipt = {'request_hash': 'f'*64, 'stage': 'accepted', 'request': {'image': source, 'prompt': 'w'*8200}}
        result, count = retention.retire_inline_media(receipt)
        self.assertEqual(count, 1)
        self.assertIn('sha256=', result['request']['image'])
        self.assertEqual(result['request_hash'], 'f'*64)
        self.assertEqual(result['request']['prompt'], 'w'*8200)
        self.assertEqual(retention.retire_inline_media(result)[1], 0)

    @unittest.skipUnless(os.name == 'posix', 'directory file descriptors require POSIX')
    def test_encrypted_receipt_preview_apply_and_retry(self):
        from cryptography.hazmat.primitives.ciphers.aead import AESGCM
        cipher = AESGCM(AESGCM.generate_key(256))
        data = 'data:video/mp4;base64,' + 'X' * 16384
        original = {'stage': 'accepted', 'request_hash': 'c'*64, 'request': {'media': data, 'data': 'A'*5000}}
        nonce = os.urandom(12)
        encrypted = nonce + cipher.encrypt(nonce, json.dumps(original).encode(), b'media-v1')
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory, 'submission-1')
            path.write_bytes(encrypted)
            path.chmod(0o640)
            before = path.stat()
            fd = os.open(directory, os.O_RDONLY | getattr(os, 'O_DIRECTORY', 0))
            self.addCleanup(os.close, fd)
            def compact(apply):
                totals = Counter()
                retention.compact_receipt(fd, path.name, path.stat(), cipher, 'mt_example', apply, io.StringIO(), totals)
                return totals
            self.assertEqual(compact(False)['compacted_receipts'], 1)
            self.assertEqual(path.read_bytes(), encrypted)
            totals = compact(True)
            after = path.stat()
            result = path.read_bytes()
            recovered = json.loads(cipher.decrypt(result[:12], result[12:], b'media-v1'))
            self.assertEqual((after.st_mode, after.st_uid, after.st_gid), (before.st_mode, before.st_uid, before.st_gid))
            self.assertEqual(totals['compacted_bytes'], len(encrypted)-len(result))
            self.assertEqual(totals['compacted_allocated_bytes'], 512*(before.st_blocks-after.st_blocks))
            self.assertIn(hashlib.sha256(data.encode()).hexdigest(), recovered['request']['media'])
            self.assertEqual(recovered['request']['data'], original['request']['data'])
            self.assertEqual(recovered['request_hash'], original['request_hash'])
            self.assertEqual(recovered['stage'], original['stage'])
            self.assertEqual(compact(True)['compacted_receipts'], 0)
            self.assertEqual(path.read_bytes(), result)

    def test_only_known_intermediates(self):
        for name in ('request-5-2101', 'submission-5', 'result-101', 'artifact-normalization-audio1-2'):
            self.assertIsNotNone(retention.INTERMEDIATE.fullmatch(name))
        for name in ('video1-22', '../request', 'request/submission', 'custom-proof'):
            self.assertIsNone(retention.INTERMEDIATE.fullmatch(name))
