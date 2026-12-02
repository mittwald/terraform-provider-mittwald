package ptrutil

func To[T any](v T) *T {
	return &v
}

// ValueOrZero dereferences p, or returns the zero value of T if p is nil.
func ValueOrZero[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}

	return *p
}
