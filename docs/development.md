# River UI development

River UI consists of two apps: a Go backend API, and a TypeScript UI frontend.

## Environment

The project uses a combination of direnv and dotenv (to suit Vite conventions). Copy the example and edit as necessary:

```sh
cp .envrc.sample .envrc
direnv allow
```

Direnv's `.envrc` sources dotenv's `.env.local` to make all variables available in your shell, along with a `.env` if it exists. Both `.env` and `.env.local` get read by `npm run dev`.

## Install dependencies

```sh
go get ./...
npm install
```

This project uses [Reflex](https://github.com/cespare/reflex) for local dev. Install it.

``` sh
go install github.com/cespare/reflex@latest
```

## Running the UI and API together

```sh
make dev
```

By default the Go backend starts at http://localhost:8080 and the Vite React frontend starts at http://localhost:5173.

## Migrate database

```sh
$ createdb river_dev
$ go install github.com/riverqueue/river/cmd/river
$ river migrate-up --database-url postgres://localhost/river_dev
```

## Postgres with Docker Compose 
Using Docker compose, you can skip the database migration steps for testing and development.

The database will be bound to `localhost:5432`.
```sh
# start/restart
make docker-db/up

# stop
make docker-db/down
```

## Run tests

Raise test database:

```sh
$ createdb river_test
$ river migrate-up --database-url postgres://localhost/river_test
```

Run tests:

```sh
$ go test ./...
```

## Building

Alternatively, build the TypeScript API to `dist`, which will be included in the Go API's bundle during compilation, if it's present:

```sh
$ npm run build
```

## Releasing a new version

The `riverui` module and the `riverproui` submodule release from one commit. In that commit `riverproui`'s `go.mod` requires the `riverui` version being released, and its `go.sum` holds the hash of a `riverui` zip that's published only once the commit is tagged. Module zips are reproducible, so `make release/prepare` builds the frontend and packages `riverui` locally the way the release workflow does, and writes the hash from that zip. CI packages `riverui` again from the pull request's commit and downloads `riverproui`'s dependencies through it, so a `go.sum` that doesn't match fails with a `checksum mismatch`. `make release/verify` makes the same check locally.

These commands need the exact Node.js version in `packager/.tool-versions`, which CI also uses. Go downloads its version from that file by itself.

To build both modules the way CI does, without credentials, run `make release/build VERSION=v0.x.y OUT=dir`. It builds the last commit and prints each module's `go.sum` hash. To check a published release, check out its tag first, and compare both hashes with `Sum` from `go mod download -json riverqueue.com/riverui@v0.x.y riverqueue.com/riverui/riverproui@v0.x.y`. Tags up to `v0.23.1` don't have this command, so they can't be rebuilt this way.

`packager/build-release-files.sh v0.x.y dir` builds everything that a release publishes: both zips, and the `riverui` binaries, which embed the frontend from the `riverui` zip. CI runs it for every change.

1. Fetch changes to the repo and any new tags. Export `VERSION` by incrementing the last tag, and start a branch:

   ```shell
   git checkout master && git pull --rebase
   export VERSION=v0.x.y
   git checkout -b $USER-$VERSION
   ```

2. Update `CHANGELOG.md`. Make sure the `replace` directive for `riverui` in `./riverproui/go.mod` is commented out, because it prevents `riverproui` from being `go install`-able. Then set `riverproui`'s `riverui` requirement to `$VERSION` and write its `go.sum`:

   ```shell
   make release/prepare
   ```

   The `riverui` zip includes `CHANGELOG.md`, so run this after editing the changelog, and again after any later change to `riverui`'s Go code, frontend, or changelog. Until `$VERSION` is published, `go mod tidy` in `./riverproui` (and `make tidy`) can't find it.

3. Prepare a PR with the changes. Have it reviewed and merged. If changes to `riverui` merge to `master` after the PR's CI ran, its result is out of date, so wait for CI on `master` before tagging.

4. Upon merge, pull down the changes. Before any tag exists, create a draft GitHub release from the version's `CHANGELOG.md` section:

   ```shell
   git checkout master && git pull origin master
   awk -v heading="## [$VERSION]" '/^## / { found = index($0, heading) == 1; next } found' CHANGELOG.md |
     gh release create "$VERSION" --draft --title "$VERSION" --target "$(git rev-parse HEAD)" --notes-file -
   ```

   Leave it a draft: the Release workflow adds the files and publishes it. Without a draft, for example for a prerelease that isn't in the changelog, the workflow creates the release with GitHub's generated notes.

5. Tag the commit for both modules:

   ```shell
   scripts/push-release-tags.sh "$VERSION"
   ```

   The script first runs `make release/verify` against the commit. It refuses a version that the commit wasn't prepared for, and a working tree with uncommitted changes to tracked files. If the check fails, it pushes no tags. A `checksum mismatch` means `riverui` changed after `make release/prepare`: delete the draft, rerun `make release/prepare` with the same version in a new PR, and continue from step 4 once it's merged. If the push fails, run the script again. If it then says that everything is up to date, the first push did arrive, so look for its Release run.

   The tags start the Docker builds and one Release run, which publishes both modules and then the GitHub release with their zips and the binaries.

   If the Release run fails partway, use "Re-run failed jobs", never "Re-run all jobs": the release accepts only the files that it already has, and a new build could differ.
