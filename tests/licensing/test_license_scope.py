#!/usr/bin/env python3
# SPDX-License-Identifier: Apache-2.0
"""Isolated legal-metadata/transport regressions; approvals are synthetic only."""
from pathlib import Path
import hashlib
import json
import os
import subprocess
import tempfile
import textwrap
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

    def test_public_ci_upload_only_after_authoritative_check_success(self):
        workflow = (ROOT / '.github/workflows/ci.yml').read_text()
        shell = textwrap.dedent(workflow.split('        id: distribution\n', 1)[1]
                               .split('        run: |\n', 1)[1].split('      - uses:', 1)[0])
        self.assertIn('python3 scripts/check-license.py --artifact-upload-check || artifact_exit=$?', shell)
        self.assertIn("steps.distribution.outputs.allowed == 'true'", workflow)
        self.assertNotIn('continue-on-error', workflow)
        for exit_code in (0, 3, 1, 17):
            with self.subTest(exit_code=exit_code), tempfile.TemporaryDirectory() as directory:
                root = Path(directory)
                stub = root / 'python3'
                stub.write_text('#!/bin/sh\nexit ' + str(exit_code) + '\n')
                stub.chmod(0o755)
                output = root / 'output'
                env = dict(os.environ, PATH=str(root) + ':' + os.environ['PATH'], GITHUB_OUTPUT=str(output))
                result = subprocess.run(['bash', '-euc', shell], cwd=root, env=env, capture_output=True, text=True)
                if exit_code in (0, 3):
                    self.assertEqual(result.returncode, 0, result.stderr)
                    self.assertEqual(output.read_text(), 'allowed=' + ('true' if exit_code == 0 else 'false') + '\n')
                else:
                    self.assertEqual(result.returncode, exit_code)
                    self.assertFalse(output.exists())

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

    def test_release_workflow_still_blocks_before_packaging_and_upload(self):
        workflow = (ROOT / '.github/workflows/release-binaries.yml').read_text()
        self.assertLess(workflow.index('python3 scripts/check-license.py --release'), workflow.index('bash scripts/package-release.sh'))
        self.assertLess(workflow.index('python3 scripts/check-license.py --release'), workflow.index('actions/upload-artifact@'))

    def test_release_outputs_stay_outside_the_reviewed_checkout(self):
        workflow = (ROOT / '.github/workflows/release-binaries.yml').read_text()
        self.assertIn('bash scripts/package-release.sh "$VERSION" "$RUNNER_TEMP/dist-release"', workflow)
        self.assertIn('cd "$RUNNER_TEMP/dist-release" && sha256sum -c SHA256SUMS', workflow)
        self.assertIn('path: ${{ runner.temp }}/dist-release/', workflow)


if __name__ == '__main__':
    unittest.main()
