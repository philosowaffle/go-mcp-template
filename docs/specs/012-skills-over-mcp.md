# Spec: Skills over MCP

**Issue:** #12
**Status:** Complete

## Problem

Servers made from this template carry workflow guidance (how to use their tools
together, a user's standing preferences) in client-side skills that each user installs,
in "orientation" tools, or in tool descriptions that load on every call. Skills over
MCP (`io.modelcontextprotocol/skills`) lets a server publish `SKILL.md` workflows next
to its tools: the client loads one only when it's relevant, it reaches clients that
can't install skills (mobile), and it ships with the server image. Every repo needs the
same plumbing, so it lives here.

## Acceptance Criteria

- [x] An example skill in `skills/` is served by `skills/list`, `skills/get` and
  `resources/read`, with correct digests and sizes (`TestListSkills`,
  `TestServe_VerifiesEveryFile`, `TestMCPSkills`)
- [x] The capability is declared only alongside `resources`, and not at all when there
  are no skills (`TestListSkills`, `TestEmptyCatalog_AdvertisesAndRegistersNothing`)
- [x] Uses go-sdk `extensions/skills` (no hand-rolled `skills/*` methods); the go-sdk
  pin is documented below
- [x] Tests verify every served file with `VerifySkillMD` / `VerifyResource`, plus
  unknown-URI errors (`TestServe_UnknownURIs`) and frontmatter/name validation
  (`TestLoad_RejectsInvalidSkills`, `TestRegister_RejectsInvalidName`)
- [x] The runbook covers checking that skills reach the client through a gateway
- [x] `docs/process.md` says where workflow guidance goes (skill vs tool description)
- [x] `internal/skillsfs` is owned in the manifest, so downstream repos get a
  `template-sync` issue

## Notes

- **go-sdk pin.** `extensions/skills` isn't in a tagged go-sdk release yet. `go.mod`
  pins the `main` pseudo-version
  `v1.9.0-pre.1.0.20261127161310-13d3c71f7f58` (Nov 27). Switch to `v1.9.0` when it's
  tagged. `go.yaml.in/yaml/v3` (already a go-sdk dependency) becomes direct, to parse
  frontmatter.
- **Layout.** `skills/<name>/SKILL.md` plus any supporting files, embedded by
  `skills/skills.go` (`//go:embed *`, so dot and underscore files are left out). The
  folder is the repo's own, like `tools/`. An empty folder serves nothing and doesn't
  declare the extension.
- **`internal/skillsfs`** (owned) turns the embedded folder into a catalog:
  `Load` parses and checks each skill (SKILL.md present, frontmatter `name` matching
  the directory, a `description`), `Advertise` adds `skills.ExtensionID` to the server
  capabilities, and `Register` adds each file as a `skill://<name>/<path>` resource and
  calls `skills.Add` once with `BaselineLimits()` (512 files, 16 MiB per skill), which
  also enforces the spec's name rules.
- **Manifests are static.** Content is fixed at build time, so each entry lists every
  file's SHA-256 digest and size. SKILL.md comes first, then supporting files by path.
- **Frontmatter** is parsed the way the SDK parses it (YAML timestamps kept as the
  strings written, values JSON-compatible), so `VerifySkillMD` matches the listed
  entry.
- **Text or blob.** Markdown, `text/*`, JSON, YAML, XML and TOML that are valid UTF-8
  are served as text; anything else (images, binaries) as a base64 blob. Either way the
  bytes are exact, so digests hold.
- **Capabilities.** Passing `ServerOptions.Capabilities` replaces the SDK's default,
  which was logging only, so `server.New` sets logging explicitly. Tools and resources
  are still inferred from what's registered.
- **`server.New` panics** on a malformed skill. The content is embedded at build time,
  and `TestListSkills` loads it, so CI catches a bad skill before it ships.
- **Not done:** `resources/directory/read` (`directoryRead` stays off), and dynamic
  manifests. A repo that wants either can call `skills.AddHandlers` itself.
