package testlib

// compareErrors reports whether two errors are equivalent for testing: both
// nil, or both non-nil with identical messages. Engine errors are dynamic
// fmt.Errorf values (e.g. ErrValidatorDuplicatePlacement) with no stable
// identity, so message comparison is the intended semantics.
func CompareErrors(got, want error) bool {
	if got == nil || want == nil {
		return got == nil && want == nil
	}
	return got.Error() == want.Error()
}
