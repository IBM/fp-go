package generic

import (
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/array"
)

// StrictUniq converts an array of arbitrary items into an array or unique items
// where uniqueness is determined by the built-in uniqueness constraint
func StrictUniq[AS ~[]A, A comparable](as AS) AS {
	return Uniq[AS](F.Identity[A])(as)
}

// uniq keeps the first element for every key, in input order.
func uniq[AS ~[]A, PRED ~func(A) K, A any, K comparable](as AS, f PRED) AS {
	// fused: one pass with a fresh lookup per call instead of a predicate closure plus filter
	if len(as) == 0 {
		return nil
	}
	lookup := make(map[K]struct{})
	result := make(AS, 0, len(as))
	for _, a := range as {
		k := f(a)
		if _, has := lookup[k]; has {
			continue
		}
		lookup[k] = struct{}{}
		result = append(result, a)
	}
	return array.EmptyToNil(result)
}

// Uniq converts an array of arbitrary items into an array or unique items
// where uniqueness is determined based on a key extractor function
func Uniq[AS ~[]A, PRED ~func(A) K, A any, K comparable](f PRED) func(as AS) AS {
	return func(as AS) AS {
		return uniq(as, f)
	}
}
