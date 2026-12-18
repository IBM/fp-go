package readerreaderioeither

import (
	"github.com/IBM/fp-go/v2/internal/parallel"
)

// TraverseArray transforms an array by applying a function that returns a ReaderReaderIOEither
// to each element, collecting the results. The first Left short-circuits the traversal.
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArray[R, C, E, A, B any](f Kleisli[R, C, E, A, B]) Kleisli[R, C, E, []A, []B] {
	return func(as []A) ReaderReaderIOEither[R, C, E, []B] {
		return sequenceArray(traverseBuild(as, f))
	}
}

// traverseBuild applies f to every element when the traversal is built, like
// the Ap fold it replaces; nil for an empty input.
func traverseBuild[R, C, E, A, B any](as []A, f Kleisli[R, C, E, A, B]) []ReaderReaderIOEither[R, C, E, B] {
	if len(as) == 0 {
		return nil
	}
	fs := make([]ReaderReaderIOEither[R, C, E, B], len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return fs
}

// sequenceArray reproduces the Ap fold of the traversal: the element readers get the
// outer environment last to first (readert.Ap applies the value before the function),
// the inner environment first to last, and the resulting IOs run on their own
// goroutines; the leftmost Left wins, all elements run, an empty input yields Right(nil).
// fused: the Ap fold costs a Map and an Ap closure per element and environment, and a
// goroutine slot and append growth per element and run
func sequenceArray[R, C, E, B any](fs []ReaderReaderIOEither[R, C, E, B]) ReaderReaderIOEither[R, C, E, []B] {
	if len(fs) == 0 {
		return Of[R, C, E, []B](nil)
	}
	return func(r R) ReaderIOEither[C, E, []B] {
		rios := make([]ReaderIOEither[C, E, B], len(fs))
		for i := len(fs) - 1; i >= 0; i-- {
			rios[i] = fs[i](r)
		}
		return func(c C) IOEither[E, []B] {
			ios := make([]IOEither[E, B], len(rios))
			for i, rio := range rios {
				ios[i] = rio(c)
			}
			return func() Either[E, []B] {
				return parallel.SequenceEither(ios)
			}
		}
	}
}
