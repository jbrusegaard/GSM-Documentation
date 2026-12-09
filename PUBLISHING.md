# Publishing the docs site

Owner runbook for taking `GSM-Documentation` live on GitHub Pages.
The docs builder never pushes: every `gh` command below is run by the repo
owner. Unless noted otherwise, run commands from the docs repo root.

## 1. Final local verification

```console
pnpm install && pnpm run docs:build
cd examples && go build ./... && go vet ./... && go test -run '^$' ./... && cd ..
```

If `node_modules` is missing on this machine, `pnpm install` (step above)
recreates it; nothing else needs to be installed by hand.

Then run the examples against a live Gremlin server:

```console
docker compose up -d
cd examples && GSM_LIVE=1 go test -p 1 ./... -count=1 && cd ..
```

Keep the server up until the site is verified, then `docker compose down`.

Want to look at the site first, without deploying? The local preview servers:

```console
pnpm run docs:dev       # live-reload dev server → http://127.0.0.1:5173/GSM-Documentation/
pnpm run docs:preview   # serves the built site from docs/.vitepress/dist → http://127.0.0.1:4173/GSM-Documentation/
```

Both URLs carry the `/GSM-Documentation/` base path — the same path
the live site uses.

## 2. Add the remote and push

The GitHub repo already exists: <https://github.com/jbrusegaard/GSM-Documentation>
(created by the owner). One-time setup from the docs repo root:

```console
git remote add origin git@github.com:jbrusegaard/GSM-Documentation.git
git push -u origin main
```

## 3. Switch Pages to workflow builds

```console
gh api repos/jbrusegaard/GSM-Documentation/pages -X POST -f build_type=workflow
```

## 4. Watch the deploy

```console
gh run list --repo jbrusegaard/GSM-Documentation --limit 3
gh run watch <id>
```

Replace `<id>` with the run ID of the "Deploy docs" run.

If the first run's deploy job fails (pushed before the Pages
`build_type=workflow` switch took effect), run the `gh api` switch from step 3
again and then `gh run rerun <id>` — self-resolving in practice, but worth
doing at this gate.

## 5. Verify the live site

Open <https://jbrusegaard.github.io/GSM-Documentation/> and check:

- local search finds "Gremlin to GSM" (the search index works),
- the dark-mode toggle switches palettes,
- sidebar navigation and section links resolve (no 404s),
- code-group tabs render and switch,
- code blocks show copy buttons and copy correctly,
- the URL path is `/GSM-Documentation/` and the home page's CTA
  buttons resolve.

## 6. Link from the GSM repo

In the `graph-struct-manager` repo:

- add a docs badge and a Documentation link to `README.md`, e.g.
  `[![Documentation](https://img.shields.io/badge/docs-GSM--Documentation-blue)](https://jbrusegaard.github.io/GSM-Documentation/)`
  plus a one-line link to the site; commit and push.
- optional: set the About website field to
  <https://jbrusegaard.github.io/GSM-Documentation/> (repo page →
  gear icon next to About).

## 7. Update pass (future)

When GSM PR #59 (the gremlin-go 3.8.1 bump) and the custom-ID fix merge and
release, bring the docs examples along:

1. Bump the examples pin to the new release:

   ```console
   cd examples && go get github.com/jbrusegaard/graph-struct-manager@vX.Y.Z && go mod tidy && cd ..
   ```

   (replace `vX.Y.Z` with the released tag)

2. Re-run the live tests against the server:

   ```console
   docker compose up -d
   cd examples && GSM_LIVE=1 go test -p 1 ./... -count=1 && cd ..
   ```

3. Rewrite the version-dependent notes in `docs/` — anything that describes
   behavior tied to the old GSM version.

4. Rebuild and ship:

   ```console
   pnpm run docs:build
   python3 scripts/check_snippets.py
   git add -A && git commit -m "Update examples for GSM vX.Y.Z" && git push
   ```

   The push triggers `.github/workflows/deploy.yml`, which updates the live
   site.

## Maintenance notes

- Do not enable `cleanUrls` in `docs/.vitepress/config.mts` without dropping
  the hardcoded `.html` suffixes in `docs/index.md`'s `withBase('/…html')` CTA
  hrefs — they would 404 under clean URLs.
