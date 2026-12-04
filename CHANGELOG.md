# Changelog

## [0.2.0](https://github.com/tx0tx/slacker/compare/v0.1.0...v0.2.0) (2026-12-04)


### ⚠ BREAKING CHANGES

* import paths are now github.com/tx0tx/slacker/pkg/<name>, and slackgen no longer has a generate subcommand (use make generate).

### refactor

* adopt golang-standards project layout ([90220c3](https://github.com/tx0tx/slacker/commit/90220c3eeabd74dbbf0ec5f02e25eecefb2b30fd))


### Documentation

* add badges and OpenSSF Scorecard ([fd739dc](https://github.com/tx0tx/slacker/commit/fd739dc4909eeb4e057c8e1acb5702c2f9fc032b))

## 0.1.0 (2026-11-30)


### ⚠ BREAKING CHANGES

* the module is now github.com/tx0tx/slacker; update imports.

### refactor

* move the module path to github.com/tx0tx/slacker ([477c96c](https://github.com/tx0tx/slacker/commit/477c96c19daa5e2708a9ba48edb8d4a19be853bc))


### Features

* add block kit builders with documented-limit validation ([4c118ef](https://github.com/tx0tx/slacker/commit/4c118ef7ff27731caf0fcdc406d78e4d62e317ca))
* add events router with request signing and a socket mode client ([162851b](https://github.com/tx0tx/slacker/commit/162851b0c08b15cdbd1832f2e96be152f2b8fc97))
* add web api client with 429 retries and an incoming webhook sender ([f3ac7c1](https://github.com/tx0tx/slacker/commit/f3ac7c1ab166241a069f0edc6269a50fbd0cd560))
* derive app manifests and scopes from app options ([0ad70ee](https://github.com/tx0tx/slacker/commit/0ad70eef21f26c1d0b18b596610e91cee561ed97))
* generate manifest types and method, event and scope tables from the pinned specs ([3e565af](https://github.com/tx0tx/slacker/commit/3e565af44c695db3f6a43aa1820e35f30e970627))
* pin slack specs and add the docs.slack.dev reference extractor ([feeb1a6](https://github.com/tx0tx/slacker/commit/feeb1a668f1bb89a433d534cee5484e472fa7d4e))


### Documentation

* add readme ([dfc684b](https://github.com/tx0tx/slacker/commit/dfc684b343b9ca30e98c83fba3d234b2be9660de))
