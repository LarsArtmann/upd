package upd

import (
	errorfamily "github.com/larsartmann/go-error-family"
)

// Domain errors — classified by behavioral family.
// Rejection = caller's fault (not found, bad input). Exit 1.
// Transient = temporary, retryable. Exit 75.
// Corruption = data damaged. Exit 65 (EX_DATAERR).
// Conflict = state mismatch. Exit 1.
//
// Control-flow signals (ErrHelp, ErrVersion) live in config.go.
//
// Two declaration shapes satisfy erraudit's sentinel_concrete_type rule:
//
//   - Pure sentinels are declared as the error interface.
//   - Sentinels that double as parameterized error templates keep the concrete
//     *errorfamily.Error type, because the WithContext factory idiom needs it;
//     erraudit reports those as load-bearing (suppressed via //nolint:erraudit).
//
// Every parameterized variant is built inside this package (see
// NewPartialFailureError). erraudit's load-bearing check only sees in-package
// selections, so a .WithContext call from another package is invisible to it
// and its auto-fix rewrites the sentinel to error, which breaks that caller.
var (
	ErrFileNotFound = errorfamily.NewRejection(
		"file.not_found",
		"package configuration file not found",
	) //nolint:erraudit
	ErrInvalidJSON = errorfamily.NewCorruption(
		"json.invalid",
		"invalid JSON in package configuration file",
	) //nolint:erraudit
	ErrPackageNotFound = errorfamily.NewRejection( //nolint:erraudit
		"registry.package_not_found",
		"package not found in NPM registry",
	)
	ErrRegistryUnavailable = errorfamily.NewTransient(
		"registry.unavailable",
		"NPM registry is unavailable",
	) //nolint:erraudit
	ErrVersionParse error = errorfamily.NewCorruption(
		"version.parse_failed",
		"failed to parse semantic version",
	)
	ErrNoLatestDistTag error = errorfamily.NewCorruption(
		"version.no_latest",
		"no \"latest\" dist-tag found",
	)
	ErrNoValidVersions error = errorfamily.NewCorruption(
		"version.no_versions",
		"no valid versions found",
	)
	ErrNoSemverVersions error = errorfamily.NewCorruption(
		"version.no_semver",
		"no valid semver versions found",
	)
	ErrSectionNotFound = errorfamily.NewRejection( //nolint:erraudit
		"json.section_missing",
		"section not found in package configuration file",
	)
	ErrSectionNotObject = errorfamily.NewCorruption(
		"json.section_not_object",
		"section is not a JSON object",
	) //nolint:erraudit
	ErrDependencyNotFound = errorfamily.NewRejection( //nolint:erraudit
		"json.dependency_missing",
		"dependency not found in package configuration file",
	)
	ErrConcurrentModification = errorfamily.NewConflict( //nolint:erraudit
		"file.concurrent_modification",
		"package configuration file was modified concurrently since read",
	)
	ErrPartialFailure = errorfamily.NewRejection( //nolint:erraudit
		"update.partial_failure",
		"one or more dependencies could not be resolved",
	)
	ErrInvalidFormat = errorfamily.NewRejection( //nolint:erraudit
		"config.invalid_format",
		"invalid output format (use \"table\" or \"json\")",
	)
)

// NewPartialFailureError returns ErrPartialFailure annotated with the number
// of dependencies that could not be resolved.
func NewPartialFailureError(failedCount int) error {
	return ErrPartialFailure.WithContextAny("error_count", failedCount)
}
