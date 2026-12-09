# Publishing the Khedra Book

The book at https://khedra.trueblocks.io is published by hand, whenever it
should go live. A push to this repo does not publish it.

## To publish

From any terminal with `gh` signed in:

```
gh workflow run deploy.yml -R TrueBlocks/trueblocks-dalleserver -f program=khedra-docs
```

Or on GitHub: the **trueblocks-dalleserver** repo → **Actions** → **Deploy to
Production** → **Run workflow** → program **khedra-docs** → **Run workflow**.

Push the book's changes to this repo's `main` first. The workflow builds from
`main` on GitHub, not from your local copy.

## What the run does

The workflow lives in trueblocks-dalleserver (`.github/workflows/deploy.yml`)
because every deploy to the gateway server goes through it, with one deploy
key. It:

1. checks out this repo (`main`);
2. downloads mdbook 0.4.43 and mdbook-mermaid 0.14.1 and runs `make clean`
   and `make book` in `book/`;
3. sends the built pages, as one gzip bundle, to the server's `deploy`
   account;
4. on the server, `dalle-install khedra-docs` unpacks the bundle into a fresh
   folder, refuses it if it holds links or has no `index.html`, and swaps it
   in for `/var/www/khedra.trueblocks.io`. Caddy serves those files directly;
   nothing restarts;
5. checks that the home page answers 200 and that the live
   `theme/build-info.js` names the commit it just built.

A green run means the new pages are live. A red run leaves the old pages in
place; the failed step's log says why.

## Checking by hand

```
curl -s https://khedra.trueblocks.io/theme/build-info.js
```

prints the build date and the short commit the live book was built from.

## Building locally

`make book` builds into `book/book/`; `make serve` builds and opens a local
preview. Neither publishes anything.

## If it breaks

The server side is described in trueblocks-dalleserver's
`design/DEPLOYMENT_SETUP.md` and its `deploy/` folder (`dalle-receive`,
`dalle-install`, `setup-deploy-account.sh`).
