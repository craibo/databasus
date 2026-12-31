# Google Drive in the craibo fork

Upstream removed Google Drive storage in commit `58396bcf`. This fork restores it, and this page says what the fork changed in upstream-owned files so that a merge from `databasus/databasus` can keep the feature.

## What the fork adds

These files do not exist upstream, so merges never touch them:

- `backend/internal/modules/storages/internal/providers/googledrive/`: the provider, the Drive client and the settings repository.
- `backend/internal/modules/storages/internal/httpapi/google_drive_settings.go`: the mapping between the API type and the provider settings.
- Frontend: `EditGoogleDriveStorageComponent`, `ShowGoogleDriveStorageComponent`, `useGoogleDriveAuthorization`, `StorageAuthorizationAttempt`, `storageAuthorizationRelay`, the `storage-oauth` page, the Drive logo and their tests.
- `openspec/specs/google-drive-storage-oauth/spec.md` and `docs/google-drive-storage-authorization.md`.

## Upstream files the fork edits

A merge conflict can only happen in these files. Keep the Google Drive lines and take everything else from upstream.

| Area | Files | The fork's edit |
|---|---|---|
| Wiring | `storages/module.go`, `httpapi/storage_settings.go`, `providers/type.go` | Register the provider, map its settings, define `TypeGoogleDrive`. |
| Contract | `backend/api/openapi.yaml` | Add `GoogleDriveStorageSettings` to the `StorageSettings` union and `GOOGLE_DRIVE` to the `StorageType` enum. |
| Generated code | `*.gen.go`, `frontend/src/shared/api/schema.gen.ts` | Never merge by hand. Resolve `openapi.yaml`, then regenerate. |
| Dependency | `backend/go.mod`, `backend/go.sum` | Require `google.golang.org/api`. |
| Upgrade guard | `storages/internal/upgrade/*.go` | The guard refuses only rclone storages. It no longer refuses Google Drive. |
| Migration | `migrations/20261109083400_remove_google_drive_storage.sql` | Upstream's refusal and table drops are replaced by a no-op. The file keeps its upstream name so migration history stays identical. |
| Retirement tests | `e2e/upgrade/*retirement*`, `cmd/databasus/storage_upgrade_test.go`, `internal/app/storage_upgrade_test.go`, `storages/retired_provider_test.go` | Google Drive cases are removed. Rclone cases stay. |
| Frontend | `entities/storages/*`, `features/edit-storage/*`, `pages/storages/*`, `app/ui/App.tsx`, the seven locale files, browser fixtures | The provider type, its form, its card and its strings. |
| Agent instructions | `AGENTS.md`, `CLAUDE.md`, `backend/CLAUDE.md`, `frontend/CLAUDE.md`, `website/CLAUDE.md`, `assets/readme/CLAUDE.md` | Upstream has no `CLAUDE.md` files; keep them. Keep the fork note at the end of `AGENTS.md`. |
| Install and upgrade | `install-databasus.sh`, `deploy/helm/values.yaml`, `deploy/helm/README.md`, `README.md` and its translations, `frontend/src/app/ui/ServerUpdate.tsx` and `UpdateCard.test.tsx` and `ApplicationStartup.test.tsx`, `openspec/specs/frontend-application/spec.md`, `backend/api/SKILL.MD`, `website/public/SKILL.MD` | Point at `ghcr.io/craibo/databasus`, because upstream's image has no Google Drive. |

## Docker image and releases

`.github/workflows/fork-image.yml` builds the root `Dockerfile` for `linux/amd64` on GitHub-hosted runners and publishes to `ghcr.io/craibo/databasus`. It needs no secrets. Upstream's `ci-release.yml` and `deploy-dev-image.yml` target Docker Hub from Namespace runners, so they do not run usefully in the fork.

A release is a git tag named `v<upstream version>-fork.<n>`, such as `v3.74.0-fork.1`. The upstream version says which Databasus release the fork is merged up to, and `n` counts fork releases on that base. The tag publishes `ghcr.io/craibo/databasus:3.74.0-fork.1` and `latest`, and the app reports `3.74.0-fork.1` as its version. The interface compares only the first three numbers with upstream's newest release, so it shows an update notice only when upstream is ahead.

| Event | Tags published |
|---|---|
| Release tag `v*-fork.*` | The version and `latest` |
| Push to `main` or a manual run | The commit SHA and the branch name, never `latest` |
| Pull request | Nothing, the image is only built |

To release:

1. Merge upstream and the fork's changes into `main`.
2. `git tag v<upstream version>-fork.1`, using the newest upstream tag the merge contains and `n` = 1. Add 1 to `n` for another release on the same upstream version.
3. `git push origin v<upstream version>-fork.<n>`.

## Merging upstream

1. `git fetch upstream` and `git merge upstream/main` on a branch.
2. Resolve the conflicts in the table above. For `openapi.yaml`, keep the Google Drive entries.
3. Regenerate the generated code: `go -C backend generate ./...` and `pnpm --dir frontend generate:api`.
4. Run `go -C backend build ./... && go -C backend vet ./...`, then `pnpm --dir frontend typecheck` and `pnpm --dir frontend lint`.
5. Run the Google Drive provider tests, the storages module tests and the frontend storage tests. A storage interface that upstream changed shows up as a compile error in `providers/googledrive` or as a failing provider-list test.

Check new upstream migrations before merging them. A migration that drops or rewrites `storages_google_drive`, or that adds a `CHECK` on `storages.type` without `GOOGLE_DRIVE`, breaks existing Google Drive storages.

## Limits

- The website guide for Google Drive is not restored, so the storage form has no "How to connect Google Drive?" link.
- A database that already applied upstream's migration `20261109083400` has dropped its Google Drive tables. This fork assumes a database that never ran it.
