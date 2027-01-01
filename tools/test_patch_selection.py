import unittest

from test_patch import FRONT, GO, select_checks


class PatchSelectionTests(unittest.TestCase):
    def test_views_run_matching_specs_and_router(self):
        commands = select_checks({'frontend/src/views/user/UsageView.vue'})
        self.assertIn('src/views/user/__tests__/UsageView.spec.ts', commands[0])
        self.assertIn('src/router/__tests__/loadRecovery.spec.ts', commands[0])
        self.assertIn(FRONT + ('run', 'typecheck'), commands)

    def test_shared_or_unmapped_changes_widen_checks(self):
        for name in ['frontend/src/stores/app.ts', 'frontend/src/views/Missing.vue']:
            self.assertIn(FRONT + ('exec', 'vitest', 'run'), select_checks({name}))
        self.assertIn(GO + ('./...',), select_checks({'backend/go.sum'}))
        self.assertIn(GO + ('./...',), select_checks({'backend/internal/service/account.go'}))
        self.assertIn(GO + ('./...',), select_checks({'unknown-input'}))

    def test_mixed_edits_and_empty_checkout(self):
        commands = select_checks({'deploy/private/controller.py', 'backend/internal/web/embed_on.go'})
        self.assertIn(('make', 'test-release', 'check-release'), commands)
        self.assertIn(GO + ('./internal/web',), commands)
        self.assertEqual(select_checks(set()), [('make', 'test-smoke')])
