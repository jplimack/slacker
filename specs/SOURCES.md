# Pinned specifications

Everything under `specs/` is data read by the generator (`make generate`), never executed.
Each file is pinned by the commit or retrieval date below and by its SHA-256. Retrieved
2026-11-30.

| File | Source | Pin | SHA-256 |
| --- | --- | --- | --- |
| `manifest/manifest.schema.1.0.0.json` | [slackapi/manifest-schema](https://github.com/slackapi/manifest-schema) `schemas/manifest.schema.1.0.0.json` | commit `e82c701bee14f2e969bd6e9842a732743abf0837` (2026-11-23) | `801bb1df2246e72ea012d5feb47fc2877e610b1ecdb58e4a53b79f2c33755e49` |
| `webapi/slack_web.api.slack.com.json` | <https://api.slack.com/specs/openapi/v2/slack_web.json> (OpenAPI 2.0, info.version 1.7.0) | retrieved 2026-11-30 | `1f41356634b6636d1cd64ba68b72aa12b76989bde483c334f6069e2828e9f2d5` |
| `events/slack_events_api_async_v1.json` | [slackapi/slack-api-specs](https://github.com/slackapi/slack-api-specs) (archived) `events-api/` | commit `bc08db49625630e3585bf2f1322128ea04f2a7f3` (2021-09-07) | `a491c82393abf9ef1aa38334cf71c747fbc2ea7a2b78533882ea24c888fe84be` |
| `events/slack_common_event_wrapper_schema.json` | same repository and commit | | `f6d1704676f4866fc62704086a916dd4c3d9f53a570b9e2976a80450e641d05a` |
| `docs/methods.json` | YAML front matter and argument lists of the 361 `docs.slack.dev/reference/methods/*.md` pages | retrieved 2026-11-30 | `9b1e697c4c40c4f3e454168bbfd0400fe3bc09588b8849ffa268fc7f6c544625` |
| `docs/events.json` | the 155 `docs.slack.dev/reference/events/**.md` pages | retrieved 2026-11-30 | `7dd581ba6d56f06d6ff5c40d6ed7b9f52f8b7fc37b31d15a9aaaeb0db3fb6d58` |
| `docs/scopes.json` | the 129 `docs.slack.dev/reference/scopes/*.md` pages | retrieved 2026-11-30 | `a27e32834b6ee7a896fa4e555c6bcead567a10de60af4c39678dd2f3461ebf4d` |

## Which source decides what

- **App manifest types and validation** come from the official JSON Schema. The repository's
  root `manifest.schema.json` dispatches on `_metadata.major_version`; version 1 and version 2
  differ only in the Deno/workflow ("hermes") definitions, so the classic version 1 schema is
  used and generated manifests declare `major_version: 1`. Fields checked against
  <https://docs.slack.dev/reference/app-manifest> on the retrieval date.
- **Web API methods** (name, HTTP verb, rate-limit tier, scopes per token type, arguments)
  come from the reference pages: their markdown source (page URL + `.md`) carries the facts as
  YAML front matter. The OpenAPI spec is older (170 methods against 361 documented; the
  api.slack.com copy is newer than the archived repository's, which still lists four retired
  workflow-step and permissions methods) and gives no per-token-type scopes, so it is used only
  to fill in argument types the pages leave out.
- **Events and their scopes** come from the reference pages. The archived AsyncAPI spec (66
  events) is a cross-check (`internal/gen` test): its six events missing from the docs
  (`file_comment_added`, `file_comment_edited`, `resources_added`, `resources_removed`,
  `scope_denied`, `scope_granted`) are retired.
- **Scope token types** (bot, user, app-level, configuration) come from the scope pages.

## Known quirks in the sources

- The `app_mention` page lists `app_mentions.read` (the URL form) for `app_mentions:read`;
  the generator maps URL-form names to the scope page's name.
- `users.identity` names `identity:read`, which has no scope page; it is kept as written.
- The manifest schema requires `description` on shortcuts without describing it; the
  generator adds it as a string.
- The schema's `unfurl_domains` pattern uses a lookahead, which Go's RE2 cannot compile; it is
  listed in `manifest.SkippedPatterns` and not checked. Slack writes `background_color`'s
  pattern under a non-standard `regex` key; it is checked as a pattern.
- Block Kit has no official schema; `blockkit` is written from the reference pages, and its
  test fixtures (`blockkit/testdata`) are the pages' own examples (see that SOURCES.md).

## Refreshing

`make specs-docs` re-extracts `docs/*.json` from docs.slack.dev (network); the manifest schema
and OpenAPI files are replaced by hand from the URLs above. Update this file's pins, then run
`make generate` and review the diff.
