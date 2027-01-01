# Release Policy

## Versioning

Releases use Semantic Versioning (`MAJOR.MINOR.PATCH`). The canonical version is stored in `VERSION` and must be changed in the release pull request.

Every release pull request must also update all documented full-version container image tags, including the examples in `README.md`.

## Release pull request

1. Create a feature branch from `main`.
2. Update `VERSION` and the documented image tags to the same version.
3. Run the available validation checks: `go test ./...`, `go test -race ./...`, `go vet ./...`, the Docker build, and Compose validation.
4. Open a pull request against `main` and merge it only after the required checks pass.

## Automatic releases for whatsmeow updates

WhatsApp rejects outdated clients, so every Renovate update of `go.mau.fi/whatsmeow` is released as a patch version. The update branch also bumps `VERSION` and the image tags in `README.md` (`bumpVersions` in `renovate.json`). Renovate merges the pull request once the checks pass, and the Docker workflow publishes the new version tag. No manual release pull request is needed.

Other dependency updates do not change `VERSION` and only publish a `sha-<commit>` tag.

## Image publication

After a version change reaches `main`, the Docker workflow publishes multi-architecture images to GHCR for `linux/amd64` and `linux/arm64`. Stable releases receive the full version tag plus matching minor and major tags. Every build also receives an immutable `sha-<commit>` tag.

Deployments should use the full version tag for reproducibility. The image tags in the documentation must always refer to the release being prepared.
