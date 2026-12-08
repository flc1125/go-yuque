# Releasing go-yuque

Use this guide to publish a Go module version and its GitHub release. Run the
command blocks in the same shell from the repository root with GitHub CLI
authenticated.

## Prepare the release commit

```sh
git switch main
git pull --ff-only origin main
git status --short
go test -race ./...
make lint
release_commit=$(git rev-parse HEAD)
```

Start from a clean working tree. Confirm that the **Go Test** and **Go Lint**
workflows passed for the release commit.

## Write the release notes

Use the previous tag as the changelog baseline. Save the notes to the
temporary file used by the publish commands.

```sh
notes_file=$(mktemp)
```

Cover these points in the notes.

- The main changes and an explicit `go get` command for the release tag.
- Any changes that require callers to update their code. Give the replacement
  APIs and show a short migration example when it helps.
- The contributors credited in the commits and PRs included in the release.
  Write plain GitHub mentions such as `@flc1125` so GitHub can render the
  contributor avatars.
- A GitHub comparison link from the previous tag to the release tag.

## Publish a release candidate

Use `v1.0.0-rc.1` for the first candidate and increment the numeric suffix for
subsequent candidates. Pick an unused tag and substitute it in the example.

```sh
release_tag=v1.0.0-rc.3
gh release create "$release_tag" \
  --repo flc1125/go-yuque \
  --target "$release_commit" \
  --title "$release_tag" \
  --prerelease \
  --latest=false \
  --notes-file "$notes_file"
```

Testers should install the candidate by its exact tag. Go's `@latest` selection
prefers a stable release when one is available.

## Publish a stable release

After accepting the candidate, publish the approved commit with the stable
version tag.

```sh
release_tag=v1.0.0
gh release create "$release_tag" \
  --repo flc1125/go-yuque \
  --target "$release_commit" \
  --title "$release_tag" \
  --latest \
  --notes-file "$notes_file"
```

## Verify the published version

Check the release status and confirm that the tag resolves to the intended
commit.

```sh
gh release view "$release_tag" --repo flc1125/go-yuque \
  --json tagName,targetCommitish,isPrerelease,url
git fetch origin tag "$release_tag"
test "$(git rev-parse "refs/tags/${release_tag}^{commit}")" = "$release_commit"
```

Install the published tag in a clean Go module and compile the package.

```sh
smoke_dir=$(mktemp -d)
(
  set -e
  cd "$smoke_dir"
  go mod init example.invalid/go-yuque-release-check
  go get "github.com/flc1125/go-yuque@$release_tag"
  go list -m github.com/flc1125/go-yuque
  go build github.com/flc1125/go-yuque
)
```

Open the release page to check the rendered notes and contributor avatars.
For a release with breaking changes, also compile the migration example against
the published version.
