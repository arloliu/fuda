# Changelog

All notable changes to this project are documented in this file.
Each version corresponds to an annotated git tag and a
[GitHub release](https://github.com/arloliu/fuda/releases).

## [Unreleased]

## [1.8.1] - 2026-12-31

### Fixed

- `(*fuda.Duration).Scan` accepts every numeric type, such as `float64(7)` and `uint64(7)`,
  and decimals with a zero fraction, such as `7.000`, if the value is a whole number that fits.
  Since 1.8.0, `database/sql` reported an error for numeric columns that the driver returns as anything other than `int64`.
- `(*fuda.Duration).Scan` returns an error for a nil destination.
  Since 1.8.0, `QueryRow(...).Scan` with a nil `*fuda.Duration` blocked forever.
- Drive letters in `file://` URIs are recognized only on Windows.
  Since 1.8.0, `file:///a:b` read the relative path `a:b` on other systems instead of `/a:b`.
- Invalid `file://` URI errors contain a `*url.Error` for `errors.As` again, now with the caller's original URI.
- Byte-size strings such as `1KiB` for a `fuda.Duration` field in YAML or JSON are now an error.
  Size preprocessing turned them into a number, which was then read as nanoseconds.
  Duration strings and bare integers are unchanged.
  A size written on a numeric field and shared with a `fuda.Duration` through a YAML alias or merge key is not detected, and is still read as nanoseconds.

### Migration notes

- A config that sets a `fuda.Duration` field to a byte size, such as `timeout: 1KiB`, no longer loads.
  Use a duration string or an integer number of nanoseconds instead.
- A byte size anchored on a `fuda.Duration` field and aliased by a numeric field, such as `timeout: &x 1KiB` with `limit: *x`, no longer loads either.
  Write the size on the numeric field.
- Since 1.8.0, a struct that embeds `fuda.Duration` also gets its `Scan` method.
  Fuda tags, `database/sql`, and libraries such as sqlx then treat the whole struct as one duration.
  Use a named field instead, or define `Scan` on the struct.
- The 1.8.0 notes listed `dsn` among the tags that accept `fuda.Duration`.
  This was wrong: `dsn` supports only string fields, in every version.

## [1.8.0] - 2026-12-30

### Added

- `(*fuda.Duration).Scan`, which implements `fuda.Scanner` and `sql.Scanner`.

### Fixed

- The default `resolver.New()` composite resolver routes schemes case-insensitively,
  so `FILE://`, `ENV://`, and `HTTP://` (and mixed-case registrations via `Register`) reach the right sub-resolver.
- `env://` prefix matching is case-insensitive, matching `file://` and `http://`.
- `file://C:/x`, `file://C:\x`, and `file:///C:/x` now resolve to the Windows drive-form absolute path
  instead of being misparsed as a URI authority or left in URL form.
- Invalid-escape errors from the file resolver (e.g. `file://bad%zz`) now report the caller's original URI
  instead of the internally rewritten `file://localhost/...` form.
- `fuda.Duration` fields accept duration strings such as `5s` and `1d12h` from tags (`default`, `env`, `ref`, `refFrom`).
  A bare integer is still read as nanoseconds.
  Byte-size strings such as `1KiB`, which these tags accepted by mistake, are now an error.

### Migration notes

- A `fuda.Duration` tag value written as a byte size, such as `default:"1KiB"`, should use a duration string or an integer number of nanoseconds instead.

## [1.7.1] - 2026-08-27

### Fixed

- `file://relative/path` and `file://./relative/path` now resolve relative to the working directory
  instead of dropping the first path component as a URI authority.
  Bare relative `ref:"..."` tags are normalized to `file://` URIs and are affected.
  ([#1](https://github.com/arloliu/fuda/pull/1), thanks @xdavidwu)
- `file://` prefix matching is case-insensitive.
- Percent-encoded relative paths are decoded.
- `file://host/path` authorities remain unsupported and are read as a relative path.

### Changed

- Documentation consolidated into a Material for MkDocs site.

### Migration notes

- A config that relied on `file://relative/path` reading `/path` should use `file:///path` instead.

## [1.7.0] - 2026-08-25

### Changed

- Validation errors render common go-playground tags as plain statements,
  e.g. `discovery.pprof.port: must be at most 65535`.
- A `default` tag no longer overwrites a value the config file explicitly set to zero (`0`, `false`, `""`);
  a default applies only when nothing supplied the field.
  Writing `null` resets a field to its default.

### Migration notes

- Tests or tooling matching validation error strings must be updated;
  use `errors.As` to retrieve `validator.ValidationErrors` for structured access instead of parsing messages.
- If a config relied on an explicit zero being replaced by the default,
  remove the key or set it to `null` to keep getting the default.

## [1.6.1] - 2026-02-23

### Changed

- Added architecture rule for agents (`.agent/rules/800-architecture.md`).

## [1.6.0] - 2026-02-01

### Changed

- **Breaking:** `SetDefaults` no longer performs validation by default.
- `SetDefaults`, `MustSetDefaults`, and `Validate` accept options.

### Added

- `WithValidation` and `WithValidator` options.

## [1.5.0] - 2026-01-20

### Added

- Documentation for the `fuda.Duration` type and its accessor methods.

## [1.4.1] - 2026-01-06

### Added

- Documentation and examples for `[]byte` support.

## [1.4.0] - 2025-12-29

### Added

- `WithOverrides(map[string]any)` builder method for programmatic config overrides.
  Supports dot notation for nested keys and works with an empty source.
  Priority: env > overrides > config file > ref/refFrom > default > dsn.

## [1.3.1] - 2025-12-28

### Added

- `env://` scheme support for the `ref` tag.

## [1.3.0] - 2025-12-28

### Added

- afero filesystem abstraction: `DefaultFs`, `SetDefaultFs`, `ResetDefaultFs`,
  and `WithFilesystem()` on `fuda.Builder` and `watcher.Builder`.

### Fixed

- Validator is propagated during watcher hot-reload.

## [1.2.2] - 2025-12-28

### Fixed

- Makefile coverage targets restored; `vet` target includes the `vault` module.

## [1.2.1] - 2025-12-28

### Added

- Duration parsing supports a `d` (day) suffix, including fractional, negative, and combined units (`1d12h`).

## [1.2.0] - 2025-12-28

### Changed

- Agent rules refactored into modular files under `.agent/rules/`.

## [1.1.0] - 2025-12-27

### Changed

- Updated logo.

## [1.0.0] - 2025-12-26

Initial release.

[1.8.1]: https://github.com/arloliu/fuda/compare/v1.8.0...v1.8.1
[1.8.0]: https://github.com/arloliu/fuda/compare/v1.7.1...v1.8.0
[1.7.1]: https://github.com/arloliu/fuda/compare/v1.7.0...v1.7.1
[1.7.0]: https://github.com/arloliu/fuda/compare/v1.6.1...v1.7.0
[1.6.1]: https://github.com/arloliu/fuda/compare/v1.6.0...v1.6.1
[1.6.0]: https://github.com/arloliu/fuda/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/arloliu/fuda/compare/v1.4.1...v1.5.0
[1.4.1]: https://github.com/arloliu/fuda/compare/v1.4.0...v1.4.1
[1.4.0]: https://github.com/arloliu/fuda/compare/v1.3.1...v1.4.0
[1.3.1]: https://github.com/arloliu/fuda/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/arloliu/fuda/compare/v1.2.2...v1.3.0
[1.2.2]: https://github.com/arloliu/fuda/compare/v1.2.1...v1.2.2
[1.2.1]: https://github.com/arloliu/fuda/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/arloliu/fuda/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/arloliu/fuda/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/arloliu/fuda/releases/tag/v1.0.0
[Unreleased]: https://github.com/arloliu/fuda/compare/v1.8.1...HEAD
