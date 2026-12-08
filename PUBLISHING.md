# Publishing the docs site

Owner runbook for taking `graph-struct-manager-docs` live on GitHub Pages.
The docs builder never pushes: every `gh` command below is run by the repo
owner. Unless noted otherwise, run commands from the docs repo root.

## 1. Final local verification

```console
.venv/bin/mkdocs build --strict
cd examples && go build ./... && go vet ./... && go test -run '^$' ./... && cd ..
```

If `.venv` is missing on this machine, recreate it first:
`python3 -m venv .venv && .venv/bin/pip install -r requirements.txt`.

Then run the examples against a live Gremlin server:

```console
docker compose up -d
cd examples && GSM_LIVE=1 go test ./... -count=1 && cd ..
```

Keep the server up until the site is verified, then `docker compose down`.

## 2. Create the GitHub repo and push

```console
gh repo create jbrusegaard/graph-struct-manager-docs --public --source=. --remote=origin --push
```

## 3. Switch Pages to workflow builds

```console
gh api repos/jbrusegaard/graph-struct-manager-docs/pages -X POST -f build_type=workflow
```

## 4. Watch the deploy

```console
gh run list --repo jbrusegaard/graph-struct-manager-docs --limit 3
gh run watch <id>
```

Replace `<id>` with the run ID of the "Deploy docs" run.

## 5. Verify the live site

Open <https://jbrusegaard.github.io/graph-struct-manager-docs/> and check:

- search finds terms (the index works),
- the dark-mode toggle switches palettes,
- navigation tabs and section links resolve (no 404s),
- code blocks show copy buttons and copy correctly.

## 6. Link from the GSM repo

In the `graph-struct-manager` repo:

- add a docs badge and a Documentation link to `README.md`, e.g.
  `[![Documentation](https://img.shields.io/badge/docs-graph--struct--manager--docs-blue)](https://jbrusegaard.github.io/graph-struct-manager-docs/)`
  plus a one-line link to the site; commit and push.
- optional: set the About website field to
  <https://jbrusegaard.github.io/graph-struct-manager-docs/> (repo page →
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
   cd examples && GSM_LIVE=1 go test ./... -count=1 && cd ..
   ```

3. Rewrite the version-dependent notes in `docs/` — anything that describes
   behavior tied to the old GSM version.

4. Rebuild and ship:

   ```console
   .venv/bin/mkdocs build --strict
   python3 scripts/check_snippets.py
   git add -A && git commit -m "Update examples for GSM vX.Y.Z" && git push
   ```

   The push triggers `.github/workflows/deploy.yml`, which updates the live
   site.
