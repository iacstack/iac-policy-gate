#!/usr/bin/env python3
# SPDX-License-Identifier: Apache-2.0
"""Isolated legal-metadata/transport regressions; approvals are synthetic only."""
from pathlib import Path
import hashlib
import json
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]
APACHE_SHA256 = 'cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30'


class ScopeTests(unittest.TestCase):
    def fixture(self, directory, approved=False):
        root = Path(directory)
        for folder in ('scripts', 'docs', 'LICENSES', 'licensing', 'website'):
            (root / folder).mkdir()
        for name in ('scripts/check-license.py', 'scripts/check-source-inputs.py', 'LICENSE', 'LICENSES/Apache-2.0.txt'):
            (root / name).write_bytes((ROOT / name).read_bytes())
        for name in ('NOTICE', 'THIRD_PARTY_NOTICES.md', 'docs/licensing.md', 'scripts/collect-licenses.sh',
                     'scripts/package-corresponding-source.sh'):
            (root / name).write_text('Synthetic fixture Apache-2.0; not project review approval.\n')
        for name in ('go.mod', 'go.sum', 'website/package-lock.json'):
            (root / name).write_text('fixture\n')
        inventory = {'goModSHA256': hashlib.sha256((root / 'go.mod').read_bytes()).hexdigest(),
                     'goSumSHA256': hashlib.sha256((root / 'go.sum').read_bytes()).hexdigest()}
        (root / 'licensing/go-modules.json').write_text(json.dumps(inventory))
        (root / 'licensing/frontend-components.json').write_text(json.dumps({
            'packageLockSHA256': hashlib.sha256((root / 'website/package-lock.json').read_bytes()).hexdigest()}))
        (root / 'licensing/release-review.json').write_text(json.dumps({'projectLicense': 'Apache-2.0',
            'status': 'approved' if approved else 'blocked', 'unresolved': [] if approved else ['real review pending'],
            'preservedFiles': {'LICENSES/Apache-2.0.txt': APACHE_SHA256}}))
        self.git(root, 'init', '-q')
        self.commit(root)
        return root

    def git(self, root, *args):
        return subprocess.run(['git', '-c', 'core.hooksPath=/dev/null', '-c', 'commit.gpgsign=false',
                               '-c', 'user.name=Isolated test fixture', '-c', 'user.email=fixture@example.invalid',
                               *args], cwd=root, capture_output=True, text=True, check=True)

    def commit(self, root):
        self.git(root, 'add', '.')
        self.git(root, 'commit', '-qm', 'Synthetic fixture only')

    def check(self, root, *args):
        return subprocess.run(['python3', 'scripts/check-license.py', *args], cwd=root, capture_output=True, text=True)

    def test_official_apache_text_and_current_project_scope(self):
        self.assertEqual(hashlib.sha256((ROOT / 'LICENSE').read_bytes()).hexdigest(), APACHE_SHA256)
        self.assertEqual((ROOT / 'LICENSE').read_bytes(), (ROOT / 'LICENSES/Apache-2.0.txt').read_bytes())
        actual = json.loads((ROOT / 'licensing/release-review.json').read_text())
        self.assertEqual(actual['projectLicense'], 'Apache-2.0')
        self.assertIn(actual['status'], ('blocked', 'approved'))
        self.assertNotIn('Public paired Corresponding Source availability for every future non-source distribution', actual['unresolved'])

    def test_real_history_does_not_relabel_unlicensed_tags(self):
        history = json.loads((ROOT / 'licensing/historical-snapshots.json').read_text())
        self.assertEqual({tag['tag']: tag['observedRootLicense'] for tag in history['tags']},
                         {'v1.0.0': 'NOT_ESTABLISHED', 'v1.1.0': 'NOT_ESTABLISHED'})
        self.assertTrue(any(row['projectLicense'] == 'AGPL-3.0-only' for row in history['sourceRevisions']))

    def test_blocked_review_allows_technical_check_but_refuses_release(self):
        with tempfile.TemporaryDirectory() as directory:
            root = self.fixture(directory)
            self.assertEqual(self.check(root).returncode, 0)
            result = self.check(root, '--release')
            self.assertNotEqual(result.returncode, 0)
            self.assertIn('RELEASE BLOCKED', result.stderr)
            self.assertEqual(self.check(root, '--artifact-upload-check').returncode, 3)

    def test_synthetic_approval_without_matching_input_digest_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            root = self.fixture(directory, approved=True)
            result = self.check(root, '--release')
            self.assertNotEqual(result.returncode, 0)
            self.assertIn('does not bind', result.stderr)

    def test_synthetic_matching_review_passes_but_later_input_change_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            root = self.fixture(directory, approved=True)
            digest = self.check(root, '--review-input-digest')
            self.assertEqual(digest.returncode, 0, digest.stderr)
            path = root / 'licensing/release-review.json'
            review = json.loads(path.read_text())
            review['reviewedInputsSHA256'] = digest.stdout.strip()
            path.write_text(json.dumps(review))
            self.commit(root)
            self.assertEqual(self.check(root, '--release').returncode, 0)
            self.assertEqual(self.check(root, '--artifact-upload-check').returncode, 0)
            (root / 'docs/licensing.md').write_text('Changed reviewed input')
            self.commit(root)
            result = self.check(root, '--release')
            self.assertNotEqual(result.returncode, 0)
            self.assertIn('does not bind', result.stderr)

    def test_license_corruption_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            root = self.fixture(directory)
            (root / 'LICENSE').write_text('Wrong license')
            self.assertNotEqual(self.check(root).returncode, 0)

    def test_validation_has_no_distribution_route(self):
        workflow = (ROOT / '.github/workflows/ci.yml').read_text()
        self.assertNotIn('actions/upload-artifact@', workflow)
        self.assertNotIn('gh release', workflow)
        self.assertNotIn('contents: write', workflow)
        self.assertEqual(workflow.count('bash scripts/package-release.sh'), 1)
        self.assertEqual(workflow.count('bash scripts/verify-release-artifacts.sh'), 1)
        self.assertNotIn('go build', workflow)
        self.assertNotIn('continue-on-error', workflow)

    def test_artifact_mode_rejects_real_validation_errors_instead_of_policy_skip(self):
        for failure in ('license', 'json', 'source', 'schema'):
            with self.subTest(failure=failure), tempfile.TemporaryDirectory() as directory:
                root = self.fixture(directory)
                if failure == 'license':
                    (root / 'LICENSE').write_text('Corrupt license')
                elif failure == 'json':
                    (root / 'licensing/release-review.json').write_text('{ malformed')
                elif failure == 'source':
                    (root / 'internal').mkdir()
                    (root / 'internal/untracked.go').write_text('package fixture')
                else:
                    path = root / 'licensing/release-review.json'
                    review = json.loads(path.read_text())
                    review['unresolved'] = {'wrong': 'type'}
                    path.write_text(json.dumps(review))
                result = self.check(root, '--artifact-upload-check')
                self.assertNotEqual(result.returncode, 0)
                self.assertNotEqual(result.returncode, 3)

    def test_release_workflow_still_blocks_before_packaging_and_staging(self):
        workflow = (ROOT / '.github/workflows/release-binaries.yml').read_text()
        self.assertLess(workflow.index('python3 scripts/check-license.py --release'), workflow.index('bash scripts/package-release.sh'))
        self.assertLess(workflow.index('python3 scripts/check-license.py --release'), workflow.index('gh release create'))
        # Only the sanitized provenance receipt may be uploaded to Actions.
        self.assertEqual(workflow.count('actions/upload-artifact@'), 1)
        self.assertIn('path: ${{ runner.temp }}/release-proof/receipt.json', workflow)
        self.assertNotIn('push:', workflow)
        self.assertEqual(workflow.count('bash scripts/package-release.sh'), 1)
        promote = workflow.split('  promote:', 1)[1]
        self.assertNotIn('go build', promote)
        self.assertNotIn('scripts/package-release.sh', promote)
        self.assertLess(promote.index('scripts/check-release-receipt.py'), promote.index('gh api --method PATCH'))
        self.assertLess(promote.index('scripts/check-release-packet.py'), promote.index('gh api --method PATCH'))
        self.assertIn('actions/runs/$PREPARE_RUN_ID/attempts/$attempt/jobs', promote)
        self.assertIn('.name == "prepare" and .conclusion == "success"', promote)
        self.assertIn('.head_sha == $sha', promote)
        self.assertIn('.workflow_id == $workflow', promote)

    def test_release_outputs_stay_outside_the_reviewed_checkout(self):
        workflow = (ROOT / '.github/workflows/release-binaries.yml').read_text()
        self.assertIn('bash scripts/package-release.sh "$VERSION" "$RUNNER_TEMP/dist-release"', workflow)
        self.assertIn('bash scripts/verify-release-artifacts.sh "$VERSION" "$RUNNER_TEMP/dist-release"', workflow)
        self.assertIn('"$RUNNER_TEMP/dist-release"', workflow)
        self.assertIn("github.ref == 'refs/heads/main'", workflow)

    def test_prepare_receipt_requires_exact_packet_and_run(self):
        expected = {'schema': 1, 'version': 'v0.0.0', 'source_sha': 'a' * 40,
                    'manifest_sha256': 'b' * 64, 'draft_id': 100,
                    'prepare_run_id': 200, 'prepare_attempt': 1}
        command = ['python3', str(ROOT / 'scripts/check-release-receipt.py')]
        with tempfile.TemporaryDirectory() as directory:
            receipt = Path(directory) / 'receipt.json'
            def check(value):
                receipt.write_text(json.dumps(value))
                return subprocess.run(command + [str(receipt), 'v0.0.0', 'a' * 40,
                                               'b' * 64, '100', '200', '1'],
                                      capture_output=True, text=True)
            self.assertEqual(check(expected).returncode, 0)
            for key, value in (('version', 'v0.0.1'), ('source_sha', 'c' * 40),
                               ('manifest_sha256', 'd' * 64), ('draft_id', 101),
                               ('prepare_run_id', 201), ('prepare_attempt', 2), ('schema', True),
                               ('unexpected', 'extra')):
                with self.subTest(key=key):
                    result = check({**expected, key: value})
                    self.assertNotEqual(result.returncode, 0, f'Accepted changed {key}')
            receipt.unlink()
            self.assertNotEqual(subprocess.run(command + [str(receipt), 'v0.0.0', 'a' * 40,
                                                          'b' * 64, '100', '200', '1'],
                                                 capture_output=True).returncode, 0)


if __name__ == '__main__':
    unittest.main()
