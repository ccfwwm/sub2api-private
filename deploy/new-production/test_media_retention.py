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

    def test_only_known_intermediates(self):
        for name in ('request-5-2101', 'submission-5', 'result-101', 'artifact-normalization-audio1-2'):
            self.assertIsNotNone(retention.INTERMEDIATE.fullmatch(name))
        for name in ('video1-22', '../request', 'request/submission', 'custom-proof'):
            self.assertIsNone(retention.INTERMEDIATE.fullmatch(name))
