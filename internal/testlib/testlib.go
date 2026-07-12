// Package testlib provides small, dependency-free helpers shared across the
// project's tests.
package testlib

// CompareErrors reports whether two errors are equivalent for testing purposes.
// Two errors are considered equal when they are both nil, or both non-nil with
// identical messages. This suits errors built with fmt.Errorf (which have no
// stable identity across calls) where comparing by message is the intent.
func CompareErrors(got, want error) bool {
	if got == nil || want == nil {
		return got == nil && want == nil
	}
	return got.Error() == want.Error()
}
