.PHONY: clean
clean:
	@rm -rf dist
	@go clean -i

# Find each Go submodule from the top-level directory. Go commands only
# consider the current module, so they must run separately for every module.
# Skip nested checkouts (like agent worktrees under `.claude`) and dependencies,
# whose modules would otherwise be linted and tested as if they were this one's.
# CI sets SKIP_SUBMODULES=./riverproui and checks River Pro UI in its own job.
submodules := $(filter-out $(SKIP_SUBMODULES),$(shell find . \( -name .claude -o -name node_modules \) -prune -o -name 'go\.mod' -exec dirname {} \;))

# `git archive` leaves out the untracked frontend build in `dist`. Set
# MODZIP_REQUIRE_FRONTEND=true after a release build (`npm exec vite build --
# --sourcemap false`) to check it too, and to fail unless riverui's module zip
# would include all of it.
MODZIP_REQUIRE_FRONTEND ?= false

.PHONY: check/modzip
check/modzip: ## Check that released Go module zips include only Go source, module files, docs, and embedded frontend files
	@set -e; \
	export_dir="$$(mktemp -d)"; \
	trap 'rm -rf "$$export_dir"' EXIT; \
	tree="$$(git stash create)"; \
	git archive "$${tree:-HEAD}" | tar -x -C "$$export_dir"; \
	if [ "$(MODZIP_REQUIRE_FRONTEND)" = "true" ]; then \
		cp -R dist "$$export_dir/dist"; \
	fi; \
	(cd "$$export_dir" && ./packager/remove-unpackaged-files.sh); \
	cd packager; \
	go run . -check $(if $(filter true,$(MODZIP_REQUIRE_FRONTEND)),-require-frontend) -dir "$$export_dir"; \
	go run . -check -dir "$$export_dir/riverproui"

# CI builds releases with the same command, so a build of the same commit
# prints the same hashes.
.PHONY: release/build
release/build: ## Build both Go modules at $VERSION from HEAD into $OUT and print their go.sum hashes
	@test -n "$(VERSION)" && test -n "$(OUT)" || { echo "VERSION and OUT are required, like VERSION=v1.2.3 OUT=dir" >&2; exit 1; }
	@./packager/build-release.sh "$(VERSION)" "$(OUT)"

# Where the release targets package the riverui version that riverproui
# requires, if it isn't published yet. The script explains why.
CANDIDATE_PROXY ?= $(abspath $(or $(TMPDIR),/tmp)/riverui-candidate-proxy)

# riverproui's riverui go.sum lines come from a `go mod tidy` against the
# candidate proxy, after dropping the old ones so that a rerun after a change
# replaces them.
.PHONY: release/prepare
release/prepare: ## Set riverproui's riverui requirement to $VERSION and write its go.sum
	@test -n "$(VERSION)" || { echo "VERSION is required, like VERSION=v1.2.3" >&2; exit 1; }
	cd riverproui && go mod edit -require=riverqueue.com/riverui@$(VERSION)
	cd riverproui && grep -v '^riverqueue\.com/riverui ' go.sum > go.sum.new && mv go.sum.new go.sum
	./packager/build-candidate-proxy.sh "$(CANDIDATE_PROXY)" go mod tidy

# Run this before pushing release tags. CI makes the same check in two jobs, so
# that the one that builds the frontend has no secrets.
.PHONY: release/verify
release/verify: ## Check riverproui's go.sum by building it against the riverui in this commit
	@./packager/build-candidate-proxy.sh "$(CANDIDATE_PROXY)" go build ./...

.PHONY: dev
dev: fake_assets
	npm run dev

.PHONY: fake_assets
fake_assets:
	@echo 'Skipping asset build'
	@mkdir -p dist
	@echo "assets build was skipped" > dist/index.html

.PHONY: dist
dist:
	@npm run build

.PHONY: generate
generate: generate/sqlc

.PHONY: generate/sqlc
generate/sqlc:
	cd internal/riveruidriver/riveruipostgres/internal/dbsqlc && sqlc generate
	cd internal/riveruidriver/riveruisqlite/internal/dbsqlc && sqlc generate

.PHONY: build
build: dist
	CGO_ENABLED=0 go build

.PHONY: docker-db/up
docker-db/up:
	docker compose -f docker-compose.dev.yaml down
	docker compose -f docker-compose.dev.yaml up

.PHONY: docker-db/down
docker-db/down:
	docker compose -f docker-compose.dev.yaml down

# Definitions of following tasks look ugly, but they're done this way because to
# produce the best/most comprehensible output by far (e.g. compared to a shell
# loop).
.PHONY: lint
lint:: ## Run linter (golangci-lint) for all submodules
define lint-target
    lint:: ; cd $1 && golangci-lint run --fix
endef
$(foreach mod,$(submodules),$(eval $(call lint-target,$(mod))))

.PHONY: test
test:: ## Run test suite for all submodules
define test-target
    test:: ; cd $1 && go test ./... -timeout 2m
endef
$(foreach mod,$(submodules),$(eval $(call test-target,$(mod))))

.PHONY: test/race
test/race:: ## Run test suite for all submodules with race detector
define test-race-target
    test/race:: ; cd $1 && go test ./... -race -timeout 2m
endef
$(foreach mod,$(submodules),$(eval $(call test-race-target,$(mod))))

.PHONY: tidy
tidy:: ## Run `go mod tidy` for all submodules
define tidy-target
    tidy:: ; cd $1 && go mod tidy
endef
$(foreach mod,$(submodules),$(eval $(call tidy-target,$(mod))))

.PHONY: update-river
update-river:: ## Update version of River dependencies to latest
define update-river-target
update-river:: ; cd $1 && \
	go get -u github.com/riverqueue/river@latest \
		github.com/riverqueue/river/riverdriver@latest \
		github.com/riverqueue/river/riverdriver/riverpgxv5@latest \
		github.com/riverqueue/river/riverdriver/riversqlite@latest \
		github.com/riverqueue/river/rivershared@latest \
		github.com/riverqueue/river/rivertype@latest \
		$2 && \
	go mod tidy
endef
$(eval $(call update-river-target,.))
$(eval $(call update-river-target,./riverproui, \
	riverqueue.com/riverpro@latest \
	riverqueue.com/riverpro/driver@latest \
	riverqueue.com/riverpro/driver/riverpropgxv5@latest \
	riverqueue.com/riverpro/driver/riverprosqlite@latest))

preview: build
	npm run preview

.PHONY: verify
verify:
verify: verify/sqlc

.PHONY: verify/sqlc
verify/sqlc:
	cd internal/riveruidriver/riveruipostgres/internal/dbsqlc && sqlc diff
	cd internal/riveruidriver/riveruisqlite/internal/dbsqlc && sqlc diff
