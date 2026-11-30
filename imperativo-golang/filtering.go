package main

func is_in[T comparable](a []T, b T) bool {
	for i := 0; i < len(a); i++ {
		if a[i] == b {
			return true
		}
	}
	return false
}

func dedupe[T comparable](a []T) []T {
	out := []T{}
	for i := 0; i < len(a); i++ {
		if !is_in(out, a[i]) {
			out = append(out, a[i])
		}
	}
	return out
}

func filter[T comparable](a []T, b ...T) []T {
	out := []T{}
	for i := 0; i < len(a); i++ {
		if is_in(b, a[i]) {
			out = append(out, a[i])
		}
	}
	return out
}

func exclude[T comparable](a []T, b ...T) []T {
	out := []T{}
	for i := 0; i < len(a); i++ {
		if !is_in(b, a[i]) {
			out = append(out, a[i])
		}
	}
	return out
}
