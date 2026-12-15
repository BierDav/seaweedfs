# The SeaweedFS fork

`patched` is the newest SeaweedFS release plus the patches listed in
`.fork-kit.toml`:

- `directory-update` and `superseded-updates` fix `weed filer.backup` writing
  to a local mirror (no longer deployed).
- `remote-sync-orphans` is upstream's #13765, not yet in a release:
  `filer.remote.sync` deletes the remote copy of a file deleted while its
  upload was in flight. Without it the copy stays on the remote for good, and
  the filer's lazy remote lookup brings the deleted file back. Drop the patch
  (and its tests in `custom-release.yml`) once a release contains it.
- `remote-sync-unstamped-deletes` covers what #13765 left: a delete still
  kept the remote copy when the upload's stamp was refused (an empty file, or
  an entry rewritten while its upload was in flight and then deleted), when
  the delete went through the other filer before the stamp reached it, and
  when the remote reported a later LastModified for the same bytes (rclone
  serve s3 writing back to Google Drive). Git's lock files hit all of these,
  and the lazy lookup brought them back as root-owned ghosts that refused
  pushes (2026-12-15). Submitted upstream (seaweedfs/seaweedfs#13955); drop
  the patch once a release contains it. Its tests are in `.fork-kit.toml`;
  `custom-release.yml` does not run them yet (adding them needs a token with
  the `workflow` scope).

Every push to `patched` tests the patches, builds `weed` for amd64 and arm64
and publishes `ghcr.io/bierdav/seaweedfs:<release>-custom.<n>` on the upstream
runtime image `chrislusf/seaweedfs:<release>` (`custom-release.yml`).
`<release>` is the newest SeaweedFS release merged into `patched`. The cluster
pins the image by digest in selfhosted-platform: the `seaweedfs-remote-sync`
Deployment in `manifests/cluster-services/gdrive-s3.yaml`. Older images remain
at `ghcr.io/bierdav/seaweedfs-backup`.

## Keeping up with upstream

[fork-kit](https://github.com/BierDav/fork-kit), run by BierDav/fork-kit's central `sync-forks.yml`,
merges the newest SeaweedFS release every two hours into the branch
`fork-kit/sync` and keeps one pull request into `patched` open for it.

- **Clean merge, green checks, no upstream `.github/` changes:** the PR merges
  itself, and the push to `patched` publishes a new image.
- **Conflicts:** the PR is labelled `fork-kit:conflict` and lists the
  conflicting files with the patches they belong to. Resolve them on
  `fork-kit/sync` (`npx github:BierDav/fork-kit#v0.4.0 resolve`, or GitHub's
  conflict editor) and merge the PR yourself.
- **Upstream changed `.github/`:** nothing is pushed until a human has reviewed
  the change. Run `sync-forks.yml` in BierDav/fork-kit with this repository and
  `allow-workflow-changes` once you have.
- **Holding a PR:** add the label `fork-kit:hold` to any PR into `patched`.
  The required check `fork-kit/hold` then fails and auto-merge goes off, so the
  PR cannot merge until the label is removed; the next fork-kit run turns
  auto-merge back on for a sync PR. It holds that PR only, not releases.

## Repository settings this relies on

- `patched` is the default branch; the central sync reads `.fork-kit.toml` there.
- **Upstream's workflows are disabled** in this fork; only `custom-release.yml`
  and `fork-kit.yml` run. Disable any workflow upstream adds when you review its
  `.github/` change.
- **The GitHub App** (fork-kit-bierdav) is installed on all repositories. Its
  key exists only in BierDav/fork-kit's `fork-kit` environment, where the
  central sync runs; this repository holds no key. `.github/workflows/fork-kit.yml`
  is only the guard, which runs on `GITHUB_TOKEN`.
- **A ruleset on `patched`:** a pull request and the checks `test`, `build` and `fork-kit/hold`;
  no force pushes or deletion. Repository admins may bypass it.
- **Auto-merge** is allowed in the repository settings.
