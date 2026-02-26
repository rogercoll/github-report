# github-report

> Not sure what you worked on last week within GitHub? Get a quick refresh with a full summary of all your activity.

CLI tool that fetches all your GitHub contributions (pull requests, issues, reviews, comments) for a given time range, including private organizations.

## Usage

```
$ GITHUB_TOKEN=$(gh auth token) go run main.go -user $(gh api user --jq .login) -since 3m -http :3333
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-user` | | GitHub username (required) |
| `-since` | `1w` | Start of time range (`2d`, `1w`, `3m`, or `YYYY-MM-DD`) |
| `-until` | now | End of time range |
| `-http` | | Serve HTML report at address (e.g. `:3333`) |

When `-http` is omitted, the report is printed to stdout.

## Docker

```
docker run --rm -p 3333:3333 \
  -e GITHUB_TOKEN=$(gh auth token) \
  ghcr.io/rogercoll/github-report \
  -user $(gh api user --jq .login) -since 3m -http :3333
```

## Token

The `GITHUB_TOKEN` needs the `repo` scope to include private repositories. The token owner must match `-user` for private event visibility.
