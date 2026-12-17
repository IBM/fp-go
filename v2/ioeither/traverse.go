// Copyright (c) 2023 - 2025 IBM Corp.
// All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package ioeither

import (
	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/internal/parallel"
)

// The traversals below replace the Ap fold of internal/array and
// internal/record (one Map and one Ap closure, append or map growth and, for
// the parallel variants, one goroutine and result slot per element). They
// keep its semantics: f is applied to every element when the traversal is
// built, every element runs when the result runs (also after a Left), the
// leftmost Left (in input order, for records in the map iteration order seen
// at build time) wins, an empty array yields nil and an empty record yields an
// empty, non-nil map.

// TraverseArray transforms an array
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArray[E, A, B any](f Kleisli[E, A, B]) Kleisli[E, []A, []B] {
	return func(tas []A) IOEither[E, []B] {
		return sequenceArrayPar(traverseBuild(tas, f))
	}
}

// TraverseArrayWithIndex transforms an array
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArrayWithIndex[E, A, B any](f func(int, A) IOEither[E, B]) Kleisli[E, []A, []B] {
	return func(tas []A) IOEither[E, []B] {
		return sequenceArrayPar(traverseBuildWithIndex(tas, f))
	}
}

// SequenceArray converts a homogeneous sequence of either into an either of sequence
//
// For an empty input array the resulting array is nil, the canonical empty array.
func SequenceArray[E, A any](ma []IOEither[E, A]) IOEither[E, []A] {
	return sequenceArrayPar(copyArray(ma))
}

// TraverseRecord transforms a record
func TraverseRecord[K comparable, E, A, B any](f Kleisli[E, A, B]) Kleisli[E, map[K]A, map[K]B] {
	return func(m map[K]A) IOEither[E, map[K]B] {
		ks, fs := traverseRecordBuild(m, f)
		return sequenceRecordPar(ks, fs)
	}
}

// TraverseRecordWithIndex transforms a record
func TraverseRecordWithIndex[K comparable, E, A, B any](f func(K, A) IOEither[E, B]) Kleisli[E, map[K]A, map[K]B] {
	return func(m map[K]A) IOEither[E, map[K]B] {
		ks, fs := traverseRecordBuildWithIndex(m, f)
		return sequenceRecordPar(ks, fs)
	}
}

// SequenceRecord converts a homogeneous sequence of either into an either of sequence
func SequenceRecord[K comparable, E, A any](ma map[K]IOEither[E, A]) IOEither[E, map[K]A] {
	ks, fs := sequenceRecordBuild(ma)
	return sequenceRecordPar(ks, fs)
}

// TraverseArraySeq transforms an array
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArraySeq[E, A, B any](f Kleisli[E, A, B]) Kleisli[E, []A, []B] {
	return func(tas []A) IOEither[E, []B] {
		return sequenceArraySeq(traverseBuild(tas, f))
	}
}

// TraverseArrayWithIndexSeq transforms an array
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArrayWithIndexSeq[E, A, B any](f func(int, A) IOEither[E, B]) Kleisli[E, []A, []B] {
	return func(tas []A) IOEither[E, []B] {
		return sequenceArraySeq(traverseBuildWithIndex(tas, f))
	}
}

// SequenceArraySeq converts a homogeneous sequence of either into an either of sequence
//
// For an empty input array the resulting array is nil, the canonical empty array.
func SequenceArraySeq[E, A any](ma []IOEither[E, A]) IOEither[E, []A] {
	return sequenceArraySeq(copyArray(ma))
}

// TraverseRecordSeq transforms a record
func TraverseRecordSeq[K comparable, E, A, B any](f Kleisli[E, A, B]) Kleisli[E, map[K]A, map[K]B] {
	return func(m map[K]A) IOEither[E, map[K]B] {
		ks, fs := traverseRecordBuild(m, f)
		return sequenceRecordSeq(ks, fs)
	}
}

// TraverseRecordWithIndexSeq transforms a record
func TraverseRecordWithIndexSeq[K comparable, E, A, B any](f func(K, A) IOEither[E, B]) Kleisli[E, map[K]A, map[K]B] {
	return func(m map[K]A) IOEither[E, map[K]B] {
		ks, fs := traverseRecordBuildWithIndex(m, f)
		return sequenceRecordSeq(ks, fs)
	}
}

// SequenceRecordSeq converts a homogeneous sequence of either into an either of sequence
func SequenceRecordSeq[K comparable, E, A any](ma map[K]IOEither[E, A]) IOEither[E, map[K]A] {
	ks, fs := sequenceRecordBuild(ma)
	return sequenceRecordSeq(ks, fs)
}

// TraverseArrayPar transforms an array
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArrayPar[E, A, B any](f Kleisli[E, A, B]) Kleisli[E, []A, []B] {
	return TraverseArray(f)
}

// TraverseArrayWithIndexPar transforms an array
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArrayWithIndexPar[E, A, B any](f func(int, A) IOEither[E, B]) Kleisli[E, []A, []B] {
	return TraverseArrayWithIndex(f)
}

// SequenceArrayPar converts a homogeneous sequence of either into an either of sequence
//
// For an empty input array the resulting array is nil, the canonical empty array.
func SequenceArrayPar[E, A any](ma []IOEither[E, A]) IOEither[E, []A] {
	return SequenceArray(ma)
}

// TraverseRecordPar transforms a record
func TraverseRecordPar[K comparable, E, A, B any](f Kleisli[E, A, B]) Kleisli[E, map[K]A, map[K]B] {
	return TraverseRecord[K](f)
}

// TraverseRecordWithIndexPar transforms a record
func TraverseRecordWithIndexPar[K comparable, E, A, B any](f func(K, A) IOEither[E, B]) Kleisli[E, map[K]A, map[K]B] {
	return TraverseRecordWithIndex(f)
}

// SequenceRecordPar converts a homogeneous sequence of either into an either of sequence
func SequenceRecordPar[K comparable, E, A any](ma map[K]IOEither[E, A]) IOEither[E, map[K]A] {
	return SequenceRecord(ma)
}

// traverseBuild applies f to every element when the traversal is built; nil
// for an empty input.
func traverseBuild[E, A, B any](tas []A, f Kleisli[E, A, B]) []IOEither[E, B] {
	if len(tas) == 0 {
		return nil
	}
	fs := make([]IOEither[E, B], len(tas))
	for i, a := range tas {
		fs[i] = f(a)
	}
	return fs
}

func traverseBuildWithIndex[E, A, B any](tas []A, f func(int, A) IOEither[E, B]) []IOEither[E, B] {
	if len(tas) == 0 {
		return nil
	}
	fs := make([]IOEither[E, B], len(tas))
	for i, a := range tas {
		fs[i] = f(i, a)
	}
	return fs
}

// copyArray snapshots the input of a sequence, like the fold it replaces.
func copyArray[E, A any](ma []IOEither[E, A]) []IOEither[E, A] {
	if len(ma) == 0 {
		return nil
	}
	fs := make([]IOEither[E, A], len(ma))
	copy(fs, ma)
	return fs
}

// sequenceArrayPar runs every element on its own goroutine.
// fused: the Ap fold costs a Map and an Ap closure, a goroutine slot and append growth per element
func sequenceArrayPar[E, B any](fs []IOEither[E, B]) IOEither[E, []B] {
	return func() Either[E, []B] {
		return parallel.SequenceEither(fs)
	}
}

// sequenceArraySeq runs the elements one after another, all of them, and
// reports the leftmost Left.
// fused: the ApSeq fold costs a Map and an Ap closure and append growth per element
func sequenceArraySeq[E, B any](fs []IOEither[E, B]) IOEither[E, []B] {
	return func() Either[E, []B] {
		if len(fs) == 0 {
			return either.Right[E, []B](nil)
		}
		out := make([]B, len(fs))
		left := -1
		var le E
		for i, f := range fs {
			eb := f()
			b, e := either.Unwrap(eb)
			if either.IsLeft(eb) {
				if left < 0 {
					left, le = i, e
				}
				continue
			}
			out[i] = b
		}
		if left >= 0 {
			return either.Left[[]B](le)
		}
		return either.Right[E](out)
	}
}

// traverseRecordBuild collects the keys and applies f to the values, both in
// the map iteration order, when the traversal is built.
func traverseRecordBuild[K comparable, E, A, B any](m map[K]A, f Kleisli[E, A, B]) ([]K, []IOEither[E, B]) {
	if len(m) == 0 {
		return nil, nil
	}
	ks := make([]K, 0, len(m))
	fs := make([]IOEither[E, B], 0, len(m))
	for k, a := range m {
		ks = append(ks, k)
		fs = append(fs, f(a))
	}
	return ks, fs
}

func traverseRecordBuildWithIndex[K comparable, E, A, B any](m map[K]A, f func(K, A) IOEither[E, B]) ([]K, []IOEither[E, B]) {
	if len(m) == 0 {
		return nil, nil
	}
	ks := make([]K, 0, len(m))
	fs := make([]IOEither[E, B], 0, len(m))
	for k, a := range m {
		ks = append(ks, k)
		fs = append(fs, f(k, a))
	}
	return ks, fs
}

func sequenceRecordBuild[K comparable, E, A any](m map[K]IOEither[E, A]) ([]K, []IOEither[E, A]) {
	if len(m) == 0 {
		return nil, nil
	}
	ks := make([]K, 0, len(m))
	fs := make([]IOEither[E, A], 0, len(m))
	for k, fa := range m {
		ks = append(ks, k)
		fs = append(fs, fa)
	}
	return ks, fs
}

// toRecord zips keys and values into a new map; empty, non-nil for no keys.
func toRecord[K comparable, B any](ks []K, bs []B) map[K]B {
	out := make(map[K]B, len(ks))
	for i, k := range ks {
		out[k] = bs[i]
	}
	return out
}

// sequenceRecordPar runs every value on its own goroutine.
// fused: the Ap fold costs a Map and an Ap closure, a goroutine slot and map growth per entry
func sequenceRecordPar[K comparable, E, B any](ks []K, fs []IOEither[E, B]) IOEither[E, map[K]B] {
	return func() Either[E, map[K]B] {
		ebs := parallel.SequenceEither(fs)
		bs, e := either.Unwrap(ebs)
		if either.IsLeft(ebs) {
			return either.Left[map[K]B](e)
		}
		return either.Right[E](toRecord(ks, bs))
	}
}

// sequenceRecordSeq runs the values one after another, all of them, and
// reports the leftmost Left.
// fused: the ApSeq fold costs a Map and an Ap closure and map growth per entry
func sequenceRecordSeq[K comparable, E, B any](ks []K, fs []IOEither[E, B]) IOEither[E, map[K]B] {
	return func() Either[E, map[K]B] {
		out := make(map[K]B, len(ks))
		left := false
		var le E
		for i, f := range fs {
			eb := f()
			b, e := either.Unwrap(eb)
			if either.IsLeft(eb) {
				if !left {
					left, le = true, e
				}
				continue
			}
			out[ks[i]] = b
		}
		if left {
			return either.Left[map[K]B](le)
		}
		return either.Right[E](out)
	}
}
