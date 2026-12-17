# Deploying to Cloudflare Pages

The static dashboard builds from the committed ranking metadata. Cloudflare Pages builds on pushes to `main`. The build does not need GitHub Actions, a GitHub token, or live GitHub API access.

## Refresh data locally

Use Go 1.23 or later and authenticate with GitHub CLI. The updater uses the CLI token only for the refresh command.

```bash
gh auth status
GITHUB_TOKEN="$(gh auth token)" make update
make test
git diff --check
git add README.md data/history.jsonl data/metadata.json
git commit -m "chore: refresh ranking snapshot"
git push
```

Never paste a token into source files or commit it. `make update` refreshes the repository README, star history, and metadata. The commit push triggers the Cloudflare Pages build.

## Cloudflare Pages settings

In Cloudflare, create or select the Pages project connected to this repository. Use these settings.

| Setting | Value |
| --- | --- |
| Production branch | `main` |
| Framework preset | None |
| Build command | `go run . -build` |
| Build output directory | `dist` |
| Root directory | Repository root |
| Environment variable | `GO_VERSION=1.23` |

Do not set `GITHUB_TOKEN` in Cloudflare. The site build reads committed metadata and does not call the GitHub API.

## Validate a change locally

Run all project checks before you push.

```bash
make test
```

To preview the built site, run `make serve`. It serves `dist/` at `http://localhost:8080` by default. Set `PORT` to use another port.

## Troubleshooting

**The build reports missing metadata** — run the local refresh command above, then commit `data/metadata.json` and `data/history.jsonl`.

**A new entry does not appear on the dashboard** — confirm it is in `data/agents.yml`, run the local refresh, and verify that the refreshed metadata includes it before you push.

**The ranking date is old** — the date reflects the last committed refresh. Run the local refresh when you need current star counts. No scheduled job runs for this fork.
