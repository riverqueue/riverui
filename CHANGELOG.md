# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.23.1] - 2026-12-17

### Changed

- Build River UI release binaries and both River UI and River UI Pro Docker images with Go 1.27.5 to pick up standard library security fixes. [PR #765](https://github.com/riverqueue/riverui/pull/765).
- Update River to v0.51.3 and River Pro to v0.35.0. [PR #767](https://github.com/riverqueue/riverui/pull/767).
- Upgrade the workflow diagram to React Flow 13 and preserve job selection in the diagram. [PR #751](https://github.com/riverqueue/riverui/pull/751).
- The `riverui` and `riverproui` Go module zips include only Go source, module files, docs, and the built frontend. Repository tooling, development configuration, and test files are no longer published, and a release fails if its zip would include anything else or leave out part of the built frontend. [PR #745](https://github.com/riverqueue/riverui/pull/745).

## [v0.23.0] - 2026-11-22

### Added

- River Pro sequence jobs show where they stand in their sequence on the job page. A pending job says whether it's up next, waiting on another job, or halted by a cancelled or discarded job, with a link to that job, and its timeline's wait step is tinted to match. A cancelled or discarded job that halted its sequence says which jobs wait behind it. A new sequence page lists every job in a sequence in run order, highlights the job that halted it with Retry and Delete in place, and marks any running or retrying job blocking it. Deleting a job that halted its sequence now warns how many jobs will run without it and offers Retry instead. [PR #740](https://github.com/riverqueue/riverui/pull/740).

### Changed

- Upgrade River to v0.51.2. [PR #738](https://github.com/riverqueue/riverui/pull/738).
- River Pro UI now requires River Pro v0.34.0, which adds the sequence inspection APIs. [PR #740](https://github.com/riverqueue/riverui/pull/740).

### Fixed

- Apply the saved or system theme before the app loads, so dark mode no longer flashes a white page on startup. [PR #719](https://github.com/riverqueue/riverui/pull/719).

## [v0.22.0] - 2026-10-24

### Added

- Add a Pro-only dead letter queue panel that lists discarded jobs newest first, with ID, kind, queue, priority, and tag filters, dead letter autocomplete, and More/Fewer controls to inspect jobs and retry them as new jobs. Live updates start paused and can be enabled independently of the Jobs pane. [PR #711](https://github.com/riverqueue/riverui/pull/711).

### Changed

- Upgrade River to v0.49.0. [PR #703](https://github.com/riverqueue/riverui/pull/703).
- Require Node.js 24.15+ or 26+ for frontend development and use Node.js 24.21.0 in CI and container builds to support the updated test dependencies. [PR #690](https://github.com/riverqueue/riverui/pull/690).

### Fixed

- Show queues whose concurrency metadata is missing, `null`, or `{}` as having no concurrency override, matching how River Pro interprets them, and stop showing a zero concurrency config for producers that report none. [PR #704](https://github.com/riverqueue/riverui/pull/704).
- Reject negative queue concurrency `global_limit` and `local_limit` values with a 400 error instead of storing them. [PR #704](https://github.com/riverqueue/riverui/pull/704).
- Keep workflow diagram layouts compatible with Dagre's package exports after dependency upgrades. [PR #687](https://github.com/riverqueue/riverui/pull/687).

## [v0.21.0] - 2026-10-07

### Changed

- Keep large counts responsive while preserving useful magnitude with bounded live counts, adaptively cached exact snapshots, PostgreSQL planner estimates, and SQLite STAT4 estimates. Expire stale count caches and show count accuracy consistently in the sidebar and mobile menu. [PR #655](https://github.com/riverqueue/riverui/pull/655).

## [v0.20.0] - 2026-10-01

### Added

- Show the running server's version, commit, commit date, and Go version on the settings page. [PR #685](https://github.com/riverqueue/riverui/pull/685).

### Changed

- Upgrade River to v0.48.0 and River Pro to v0.31.0. [PR #694](https://github.com/riverqueue/riverui/pull/694).

## [v0.19.0] - 2026-08-25

### Changed

- Upgrade supported Go versions to 1.26 and 1.27. [PR #665](https://github.com/riverqueue/riverui/pull/665).
- Update River dependency to v0.45.0. [PR #665](https://github.com/riverqueue/riverui/pull/665).
- Update River Pro dependency to v0.28.0. [PR #665](https://github.com/riverqueue/riverui/pull/665).

## [v0.18.1] - 2026-08-23

### Changed

- Update River Pro dependency to v0.27.2. [PR #663](https://github.com/riverqueue/riverui/pull/663).

## [v0.18.0] - 2026-08-22

### Added

- Job list: filter jobs matching any of the selected exact tags. [PR #548](https://github.com/riverqueue/riverui/pull/548).
- Add River Pro UI support for SQLite through the new `riverprosqlite` driver. [PR #657](https://github.com/riverqueue/riverui/pull/657).

### Fixed

- Job and workflow detail: serialize jobs without attempt errors as an empty array so SQLite-backed pages render correctly. [PR #657](https://github.com/riverqueue/riverui/pull/657).
- Job args: preserve large numeric JSON values exactly when displaying and copying args, while keeping object keys sorted. [Fixes #593](https://github.com/riverqueue/riverui/issues/593). [PR #594](https://github.com/riverqueue/riverui/pull/594).
- JSON viewer: render empty and escaped object property keys as valid JSON strings. [PR #632](https://github.com/riverqueue/riverui/pull/632).

## [v0.17.0] - 2026-07-31

### Added

- Add first-class custom database schema support to the `riverui` and `riverproui` executables through the `-schema` flag and `RIVER_SCHEMA` environment variable. [PR #629](https://github.com/riverqueue/riverui/pull/629).

### Fixed

- Job retry: keep the current page open and show an actionable error when a retry conflicts with another active unique job. [PR #623](https://github.com/riverqueue/riverui/pull/623).
- Global live update pause: disable automatic query refreshes on browser focus and reconnect, preventing paused workflow detail pages from re-fetching wait data outside the configured refresh interval. [PR #584](https://github.com/riverqueue/riverui/pull/584).
- Job detail: preserve line breaks in attempt logs while keeping structured JSON viewer content outside preformatted code markup. [PR #592](https://github.com/riverqueue/riverui/pull/592).

## [v0.16.0] - 2026-05-19

Version 0.16.0 includes support for the all new workflow engine in River Pro v0.24.0, including signals, timers, and greater introspection capabilities.

⚠️ Workflow features in v0.16.0 rely on new workflow-related tables that are part of the riverpro v0.24.0 release. River UI's workflow queries may be disabled or poorly performing until the River Pro migration v006 has been applied in your database.

### Added

- Workflow detail: add support for new River Pro workflow features, including signals and timers. [PR #567](https://github.com/riverqueue/riverui/pull/567).

### Fixed

- Workflow detail: add on-canvas zoom controls for click/touch navigation and improve controls styling for dark mode. [PR #524](https://github.com/riverqueue/riverui/pull/524).
- Workflow detail: improve default workflow diagram framing for legibility while still allowing manual zoom-out to view the full graph. [PR #524](https://github.com/riverqueue/riverui/pull/524).
- Workflow detail: truncate long workflow names in the header to prevent overflow and add a copy button for the full name. [PR #524](https://github.com/riverqueue/riverui/pull/524).
- JSON viewer: sort keys alphabetically in rendered and copied output for object payloads. [PR #525](https://github.com/riverqueue/riverui/pull/525).
- Job state sidebar: only highlight `Running` when the selected jobs state is actually running, even with retained search filters in the URL. [Fixes #526](https://github.com/riverqueue/riverui/issues/526). [PR #527](https://github.com/riverqueue/riverui/pull/527).
- Job delete actions: require confirmation before deleting a single job or selected jobs in bulk. [Fixes #545](https://github.com/riverqueue/riverui/issues/545). [PR #546](https://github.com/riverqueue/riverui/pull/546).
- Workflow detail: show the backend's not-found message instead of crashing when a workflow ID does not exist. [PR #564](https://github.com/riverqueue/riverui/pull/564).
- Job detail: render a dedicated `Snoozed` timeline step for scheduled jobs with prior attempts so snoozed jobs no longer show negative wait durations. [PR #565](https://github.com/riverqueue/riverui/pull/565).
- Workflow detail: source wait phases, timers, signal evidence, and task wait reasons from backend workflow wait metadata instead of frontend-derived placeholders. [PR #567](https://github.com/riverqueue/riverui/pull/567).
- Workflow detail: redesign wait inspection around a denser task-side summary, structured term/timer/signal cards, reliable full-node selection, Storybook workflow detail coverage below the diagram, and a tighter details layout that keeps job metadata with the main job card. [PR #567](https://github.com/riverqueue/riverui/pull/567).
- Workflow detail: add a task-signal debugger backed by task-scoped River Pro signal reads while keeping workflow detail wait data summary-only. [PR #567](https://github.com/riverqueue/riverui/pull/567).
- Workflow detail: clarify wait inspection with a compact condition matrix, phase-aware match summaries, explicit signal scopes, condition-type icons, per-term CEL definitions, and denser timer/dependency/signal evidence. [PR #567](https://github.com/riverqueue/riverui/pull/567).
- Workflow detail: replace the flat narrative event list with a task timeline that keeps dependencies in one place, emphasizes wait evidence and durations, avoids showing staged events before a task is actually runnable, and uses a lower-noise milestone hierarchy. [PR #567](https://github.com/riverqueue/riverui/pull/567).
- Workflow detail: remove the not-started wait preview from dependency progress milestones. [PR #567](https://github.com/riverqueue/riverui/pull/567).

## [v0.15.0] - 2026-02-26

### Changed

- Upgrade supported Go versions to 1.25 and 1.26, and update CI accordingly. [PR #508](https://github.com/riverqueue/riverui/pull/508).
- Upgrade River to v0.31.0 and River Pro to v0.22.0. [PR #511](https://github.com/riverqueue/riverui/pull/511).
- Numerous dependency upgrades.

### Fixed

- Prevent double slash in URLs for root path prefix. Thanks [Jan Kott](https://github.com/boostvolt)! [PR #487](https://github.com/riverqueue/riverui/pull/487).
- Serve UI HTML for wildcard or missing Accept headers and return 406 for explicit non-HTML requests. Fixes #485. [PR #493](https://github.com/riverqueue/riverui/pull/493).
- Prevent jobs detail navigation from bouncing back to `/jobs/` on slow networks due to stale filter-sync URL updates. Fixes #495. [PR #504](https://github.com/riverqueue/riverui/pull/504).
- Workflow detail: improve dependency edge routing to avoid turns under task cards, avoid line segments crossing node bodies, and keep fan-in edges visually converged into shared merge lanes when possible. [PR #507](https://github.com/riverqueue/riverui/pull/507).

## [v0.14.0] - 2026-01-02

### Added

- Added a `-silent-healthchecks` flag to `riverui` and `riveruipro` executables to avoid noisy HTTP logs from healthcheck endpoints. [PR #444](https://github.com/riverqueue/riverui/pull/444).

### Fixed

- Remove accidentally left in `replace` statement in `riverproui/go.mod`. [PR #480](https://github.com/riverqueue/riverui/pull/480).

## [v0.13.0] - 2025-10-07

### Added

- Added the ability to cancel workflows from the workflow detail page. [PR #407](https://github.com/riverqueue/riverui/pull/407).
- Added the ability to retry workflows from the workflow detail page. [PR #430](https://github.com/riverqueue/riverui/pull/430).

### Fixed

- Workflow detail: prevent the viewport from getting stuck zoomed into empty space after navigating between the workflow list and detail pages by remounting the diagram per workflow and enabling fit-to-view on mount. [PR #408](https://github.com/riverqueue/riverui/pull/408)
- Workflow detail: make MiniMap render nodes correctly and respect dark mode by setting explicit node bounds and theme-aware colors. [PR #408](https://github.com/riverqueue/riverui/pull/408)
- Job detail: show correct wait duration for running or completed jobs. [PR #430](https://github.com/riverqueue/riverui/pull/430).

## [v0.12.2] - 2025-08-16

No changes from v0.12.0 except fixes to the release process. v0.12.0 is not usable, this version should be used instead.

## [v0.12.1] - 2025-08-16

No changes from v0.12.0 except fixes to the release process. v0.12.0 is not usable, this version should be used instead.

## [v0.12.0] - 2025-08-16

⚠️ Version 0.12.0 has breaking changes when running `riverui` as an embedded `http.Handler` or via a Docker image. The `ghcr.io/riverqueue/riverui` images no longer include Pro-specific functionality; Pro customers must use new `riverqueue.com/riverproui` images to access Pro features. The main type was also renamed from `Server` to `Handler` for correctness since it functions as an `http.Handler`. See details below.

### Changed

- Go binary now built without debug symbols for a ~35% reduction in output size. [PR #391](https://github.com/riverqueue/riverui/pull/391).
- **Breaking change:** River UI has been split into two modules and two executables: `riverui` for OSS-only functionality, and `riverproui` which adds Pro-specific functionality through dependencies on `riverqueue.com/riverpro`. This change makes it far easier to continue extending the UI for everybody but especially for Pro-specific feature.

  As part of this, the `Server` and `ServerOpts` types were also renamed to
  `Handler` and `HandlerOpts` respectively.  Users who embed `riverui` into
  their Go app as a handler will need to update their `riverui.NewServer`
  initialization to `riverui.NewHandler` and to provide an `Endpoints` option in
  `riverui.HandlerOpts`, using `riverui.NewEndpoints(client, nil)` for the OSS
  `riverui` functionality or `riverproui.NewEndpoints(client, nil)` with a
  `riverpro.Client` for `riverpro` functionality:

  ```go
  handler, err := riverui.NewHandler(&riverui.HandlerOpts{
      // For OSS riverui:
      Endpoints: riverui.NewEndpoints(client, nil),
      // Or, for riverpro:
      Endpoints: riverproui.NewEndpoints(client, nil),
      // ... other options
  })
  ```

  This structure enables Pro-specific API handlers and feature flags to be added to the Pro endpoint bundle.

  Users who run River UI from a Docker image can continue using the published OSS `ghcr.io/riverqueue/riverui` images for OSS-only functionality, while those using River Pro will want to migrate to the `riverqueue.com/riverproui` Docker images which are now being published. The Pro images are hosted with a Docker repository that leverages the same credentials as the River Pro Go module server. For details on how to configure this, see [the River UI docs](https://riverqueue.com/docs/river-ui).

  For users who directly run the published `riverui` executables (published as GitHub release artifacts), there are no `riverproui` equivalents; those who need one can build it directly from `riverproui/cmd/riverproui` in this repository. Alternatively, migrate to either the `riverqueue.com/riverproui` Docker images or embed the `http.Handler` in your app as shown above.

  As part of this change, all database queries were removed from `riverui` in favor of being implemented directly in the underlying OSS and Pro drivers. [PR #379](https://github.com/riverqueue/riverui/pull/379) and [PR 400](https://github.com/riverqueue/riverui/pull/400).

- For job kind and queue name searching, match input against substrings instead of only prefixes. Particularly for long names, this is far more convenient. [PR #398](https://github.com/riverqueue/riverui/pull/398).

### Fixed

- Remove `__riverUiBasePath` and `__riverUiAssetUrl` global functions to eliminate Content Security Policy issues. The application now uses the existing JSON configuration approach consistently for all path resolution. [PR #382](https://github.com/riverqueue/riverui/pull/382).

## [v0.11.0] - 2025-06-05

### Changed

- Upgraded all dependencies.
- Compatibility with River Pro v0.15.0 and River v0.23.0.

## [v0.10.0] - 2025-05-13

### Added

- Added a flexible search filter UI for the job list. [PR #344](https://github.com/riverqueue/riverui/pull/344).
- Added `riverlog` middleware logs to the job detail UI via a new unified attempts list, rather than separate lists for errors, attempted by, and now logs. [PR #346](https://github.com/riverqueue/riverui/pull/346).
- Added a `RIVER_JOB_LIST_HIDE_ARGS_BY_DEFAULT` env and `ServerOpts.JobListHideArgsByDefault` setting to give the backend the ability to choose to hide args from the job list by default. This is useful if your args tend to be encoded or encrypted and not worth looking at in bulk. It can also be overridden in a new settings screen in the UI. [PR #354](https://github.com/riverqueue/riverui/pull/354).
- Added a `RIVER_LOG_FORMAT` env which can be set to `json` to set the `riverui` executable to output JSON instead of `key=value` text. [PR #381](https://github.com/riverqueue/riverui/pull/381).

### Changed

- Job args and metadata on the job detail view now use an interactive collapsible JSON view rather than pretty-printing the entire payload on screen. For large payloads this is a better UX and doesn't disrupt the page flow by default. [PR #351](https://github.com/riverqueue/riverui/pull/351).

### Fixed

- Corrected links on queue list page to use the TanStack Router `<Link>` component instead of raw `<a>` tags so that settings like path prefix will be respected. [PR #353](https://github.com/riverqueue/riverui/pull/353).

## [v0.9.0] - 2025-04-08

### Added

- Added a queue detail page with the ability to view queue stats. For River Pro customers, this page offers the ability to dynamically override concurrency limits and to view individual clients for each queue, along with how many jobs each is working. [PR #326](https://github.com/riverqueue/riverui/pull/326).

## [v0.8.1] - 2025-02-27

### Changed

- Updated JS dependencies.

### Fixed

- Fix negative wait times in job timeline. [PR #288](https://github.com/riverqueue/riverui/pull/288).
- Fix occasionally incorrect job durations for errored jobs. [PR #288](https://github.com/riverqueue/riverui/pull/288).
- Improve display of job attempt errors. [PR #291](https://github.com/riverqueue/riverui/pull/291).

## [v0.8.0] - 2025-02-10

### Added

- Allow `PG*` env vars as an alternative to `DATABASE_URL`. [PR #256](https://github.com/riverqueue/riverui/pull/256).

### Fixed

- Queue list columns no longer resize when pausing/resuming a queue. [PR #286](https://github.com/riverqueue/riverui/pull/286).

## [0.7.0] - 2024-12-16

### Added

- Add support for basic auth to the riverui executable. Thanks [Taras Turchenko](https://github.com/TArch64)! [PR #241](https://github.com/riverqueue/riverui/pull/241).

### Changed

- Updated internal dependency of `riverqueue/river` to compensate for a change to `baseservice.Archetype` and a utility function. [PR #253](https://github.com/riverqueue/riverui/pull/253).

## [0.6.0] - 2024-11-26

### Added

- Add `RIVER_LOG_LEVEL` env for env-based configuration of River UI's log level. Thank you [Taras Turchenko](https://github.com/TArch64)! 🙏🏻 [PR #183](https://github.com/riverqueue/riverui/pull/183).

### Changed

- Allow `RIVER_HOST` variable to specify specific host variable to bind to. [PR #157](https://github.com/riverqueue/riverui/pull/157).

## [0.5.3] - 2024-09-05

### Fixed

- Remove `.gitignore` from Go module bundle because it messes with vendoring in some situations. Thanks [Pedro Henrique](https://github.com/crossworth)! 🙏🏻 [PR #149](https://github.com/riverqueue/riverui/pull/149).

## [0.5.2] - 2024-09-02

### Fixed

- Fix `ListenAndServe()` inverted error check. Thanks [Martin Tournoij](https://github.com/arp242)! 🙏🏻 [PR #137](https://github.com/riverqueue.com/riverui/pull/137).
- Fix refresh and theme selector dropdown positioning. [PR #146](https://github.com/riverqueue/riverui/pull/146).

## [0.5.1] - 2024-09-01

### Fixed

- Downgrade `@headlessui/react` version to v2.1.1 to fix issues with listbox menus (refresh settings and theme selector). [PR #139](https://github.com/riverqueue/riverui/pull/139).

## [0.5.0] - 2024-08-28

### Changed

- The module name was changed from `github.com/riverqueue/riverui` to `riverqueue.com/riverui`. This change was made to facilitate bundling of module releases that include vendored frontend assets, which will enable the embedded `Handler` type to be usable by anybody who `go get` installs the module without requiring a complex build setup.
- Rename `HandlerOpts` to `ServerOpts` for consistency. The `Handler` type was renamed to `Server` in [PR #108](https://github.com/riverqueue/riverui/pull/108) but the opts type was not renamed until now. [PR #133](https://github.com/riverqueue/riverui/pull/133).
- Implement `http.Handler` on `Server` type via a `ServeHTTP` method so that it can be used directly without needing to call `.Handler()` on it. [PR #133](https://github.com/riverqueue/riverui/pull/133).
- Directly specify `DB` interface type and rename it. Avoids relying on embedding a type from an internal package. [PR #133](https://github.com/riverqueue/riverui/pull/133).

### Removed

- Removed the vendored Inter font to reduce bundle size with no noticeable impact on the UI.

## [0.4.0] - 2024-08-26

### Added

- Job counts are cached for very large job tables to make request timeouts less likely. [PR #108](https://github.com/riverqueue/riverui/pull/108).
- River UI has been restructured to properly support a dynamic path prefix on built static assets. The `-prefix` CLI option or the `PATH_PREFIX` Docker container env can both be used to set a URL prefix on both the API routes and the frontend HTML routes. [PR #115](https://github.com/riverqueue/riverui/pull/115).

## [0.3.1] - 2024-08-02

### Fixed

- Job detail: handle snoozed jobs without erroring. [PR #104](https://github.com/riverqueue/riverui/pull/104).

## [0.3.0] - 2024-07-24

### Added

- Added support for workflows. [PR #99](https://github.com/riverqueue/riverui/pull/99).
- The UI now serves a `/robots.txt` that instructs crawlers to not crawl any part an installation. (You should still use an authentication layer though.) [PR #97](https://github.com/riverqueue/riverui/pull/97).

## [0.2.0] - 2024-07-02

### Added

- Add health check endpoints. [PR #61](https://github.com/riverqueue/riverui/pull/61).
  - `GET /api/health-checks/complete` (Returns okay if the Go process is running and the database is healthy.)
  - `GET /api/health-checks/minimal` (Returns okay as long as Go process is running.)
- Interpret some types of Postgres errors to be user facing to produce better error messages in the UI. [PR #76](https://github.com/riverqueue/riverui/pull/76).

## [0.1.1] - 2024-06-23

### Fixed

- Fix prebuilt binaries to correctly set required envs before JS build step. [PR #61](https://github.com/riverqueue/riverui/pull/61).

## [0.1.0] - 2024-06-22

### Added

- Make job list items selectable so they can be cancelled, retried, or deleted as a batch. [PR #57](https://github.com/riverqueue/riverui/pull/57).

### Fixed

- Fix job list pagination flashing using TanStack Query's `placeholderData` feature. [PR #56](https://github.com/riverqueue/riverui/pull/56).

## [0.0.1] - 2024-06-20

### Added

- This is the initial release of River UI.
