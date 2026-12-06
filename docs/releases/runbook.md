# Source release runbook

1. Select the target line. For the initial release, branch `releases/0.1` from the tested stable commit on `main`. For patches, backport each applicable fix by PR to the matching maintenance branch and reference its original PR.
2. Prepare `docs/releases/vMAJOR.MINOR.PATCH.md` on the release line. Move the matching Unreleased entries in `CHANGELOG.md` under the version heading when finalizing. Confirm prerequisites, distribution contents and the platforms actually tested.
3. Run the [native checks](../../CONTRIBUTING.md#local-checks) and the strict documentation build from the repository root. Merge the release PR after required CI passes. Confirm the exact commit to tag is on the matching maintenance branch and its required checks passed.
4. Confirm the version tag is unused. Create and push an annotated `vMAJOR.MINOR.PATCH` tag at that exact commit. Verify the release workflow completes and the published notes and source archives match the tag. For v0.1.0, publish only source.
5. Carry relevant fixes and changelog updates to the other affected lines by PR. If published source needs correction, increment PATCH and repeat the release process. Release tags are permanent.
