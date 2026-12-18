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

package ioresult

import (
	"sync"
	"sync/atomic"

	"github.com/IBM/fp-go/v2/idiomatic/result"
)

// TraverseArray transforms an array
// TraverseArray transforms an array by applying an IOResult-producing function to each element.
// Uses parallel execution by default. If any element fails, the entire traversal fails.
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArray[A, B any](f Kleisli[A, B]) Kleisli[[]A, []B] {
	return func(as []A) IOResult[[]B] {
		return sequenceArrayPar(traverseArrayBuild(as, f))
	}
}

// TraverseArrayWithIndex transforms an array
// TraverseArrayWithIndex transforms an array with access to element indices.
// Uses parallel execution by default.
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArrayWithIndex[A, B any](f func(int, A) IOResult[B]) Kleisli[[]A, []B] {
	return func(as []A) IOResult[[]B] {
		return sequenceArrayPar(traverseArrayBuildWithIndex(as, f))
	}
}

// SequenceArray converts a homogeneous sequence of either into an either of sequence
// SequenceArray converts an array of IOResults into an IOResult of an array.
// Uses parallel execution by default.
//
// For an empty input array the resulting array is nil, the canonical empty array.
func SequenceArray[A any](ma []IOResult[A]) IOResult[[]A] {
	return sequenceArrayPar(copyArray(ma))
}

// TraverseRecord transforms a record
// TraverseRecord transforms a map by applying an IOResult-producing function to each value.
// Uses parallel execution by default.
//
//go:inline
func TraverseRecord[K comparable, A, B any](f Kleisli[A, B]) Kleisli[map[K]A, map[K]B] {
	return func(m map[K]A) IOResult[map[K]B] {
		return sequenceRecordPar(traverseRecordBuild(m, f))
	}
}

// TraverseRecordWithIndex transforms a record
// TraverseRecordWithIndex transforms a map with access to keys.
// Uses parallel execution by default.
//
//go:inline
func TraverseRecordWithIndex[K comparable, A, B any](f func(K, A) IOResult[B]) Kleisli[map[K]A, map[K]B] {
	return func(m map[K]A) IOResult[map[K]B] {
		return sequenceRecordPar(traverseRecordBuildWithIndex(m, f))
	}
}

// SequenceRecord converts a homogeneous sequence of either into an either of sequence
// SequenceRecord converts a map of IOResults into an IOResult of a map.
// Uses parallel execution by default.
func SequenceRecord[K comparable, A any](ma map[K]IOResult[A]) IOResult[map[K]A] {
	return sequenceRecordPar(sequenceRecordBuild(ma))
}

// TraverseArraySeq transforms an array
// TraverseArraySeq transforms an array sequentially.
// Elements are processed one at a time in order.
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArraySeq[A, B any](f Kleisli[A, B]) Kleisli[[]A, []B] {
	return func(as []A) IOResult[[]B] {
		return sequenceArraySeq(traverseArrayBuild(as, f))
	}
}

// TraverseArrayWithIndexSeq transforms an array
// TraverseArrayWithIndexSeq transforms an array sequentially with indices.
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArrayWithIndexSeq[A, B any](f func(int, A) IOResult[B]) Kleisli[[]A, []B] {
	return func(as []A) IOResult[[]B] {
		return sequenceArraySeq(traverseArrayBuildWithIndex(as, f))
	}
}

// SequenceArraySeq converts a homogeneous sequence of either into an either of sequence
// SequenceArraySeq converts an array of IOResults sequentially.
//
// For an empty input array the resulting array is nil, the canonical empty array.
func SequenceArraySeq[A any](ma []IOResult[A]) IOResult[[]A] {
	return sequenceArraySeq(copyArray(ma))
}

// TraverseRecordSeq transforms a record
// TraverseRecordSeq transforms a map sequentially.
//
//go:inline
func TraverseRecordSeq[K comparable, A, B any](f Kleisli[A, B]) Kleisli[map[K]A, map[K]B] {
	return func(m map[K]A) IOResult[map[K]B] {
		return sequenceRecordSeq(traverseRecordBuild(m, f))
	}
}

// TraverseRecordWithIndexSeq transforms a record
// TraverseRecordWithIndexSeq transforms a map sequentially with keys.
//
//go:inline
func TraverseRecordWithIndexSeq[K comparable, A, B any](f func(K, A) IOResult[B]) Kleisli[map[K]A, map[K]B] {
	return func(m map[K]A) IOResult[map[K]B] {
		return sequenceRecordSeq(traverseRecordBuildWithIndex(m, f))
	}
}

// SequenceRecordSeq converts a homogeneous sequence of either into an either of sequence
// SequenceRecordSeq converts a map of IOResults sequentially.
func SequenceRecordSeq[K comparable, A any](ma map[K]IOResult[A]) IOResult[map[K]A] {
	return sequenceRecordSeq(sequenceRecordBuild(ma))
}

// TraverseArrayPar transforms an array
// TraverseArrayPar transforms an array in parallel (explicit).
// This is equivalent to TraverseArray but makes parallelism explicit.
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArrayPar[A, B any](f Kleisli[A, B]) Kleisli[[]A, []B] {
	return func(as []A) IOResult[[]B] {
		return sequenceArrayPar(traverseArrayBuild(as, f))
	}
}

// TraverseArrayWithIndexPar transforms an array
// TraverseArrayWithIndexPar transforms an array in parallel with indices (explicit).
//
// For an empty input array the resulting array is nil, the canonical empty array.
//
//go:inline
func TraverseArrayWithIndexPar[A, B any](f func(int, A) IOResult[B]) Kleisli[[]A, []B] {
	return func(as []A) IOResult[[]B] {
		return sequenceArrayPar(traverseArrayBuildWithIndex(as, f))
	}
}

// SequenceArrayPar converts a homogeneous Paruence of either into an either of Paruence
// SequenceArrayPar converts an array of IOResults in parallel (explicit).
//
// For an empty input array the resulting array is nil, the canonical empty array.
func SequenceArrayPar[A any](ma []IOResult[A]) IOResult[[]A] {
	return sequenceArrayPar(copyArray(ma))
}

// TraverseRecordPar transforms a record
// TraverseRecordPar transforms a map in parallel (explicit).
//
//go:inline
func TraverseRecordPar[K comparable, A, B any](f Kleisli[A, B]) Kleisli[map[K]A, map[K]B] {
	return func(m map[K]A) IOResult[map[K]B] {
		return sequenceRecordPar(traverseRecordBuild(m, f))
	}
}

// TraverseRecordWithIndexPar transforms a record
// TraverseRecordWithIndexPar transforms a map in parallel with keys (explicit).
//
//go:inline
func TraverseRecordWithIndexPar[K comparable, A, B any](f func(K, A) IOResult[B]) Kleisli[map[K]A, map[K]B] {
	// sequential, like the ApSeq fold it replaces
	return func(m map[K]A) IOResult[map[K]B] {
		return sequenceRecordSeq(traverseRecordBuildWithIndex(m, f))
	}
}

// SequenceRecordPar converts a homogeneous Paruence of either into an either of Paruence
// SequenceRecordPar converts a map of IOResults in parallel (explicit).
func SequenceRecordPar[K comparable, A any](ma map[K]IOResult[A]) IOResult[map[K]A] {
	return sequenceRecordPar(sequenceRecordBuild(ma))
}

// traverseArrayBuild applies f to every element, in order, when the traversal
// is built, like the Ap fold it replaces.
func traverseArrayBuild[A, B any](as []A, f Kleisli[A, B]) []IOResult[B] {
	if len(as) == 0 {
		return nil
	}
	fs := make([]IOResult[B], len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return fs
}

func traverseArrayBuildWithIndex[A, B any](as []A, f func(int, A) IOResult[B]) []IOResult[B] {
	if len(as) == 0 {
		return nil
	}
	fs := make([]IOResult[B], len(as))
	for i, a := range as {
		fs[i] = f(i, a)
	}
	return fs
}

// copyArray snapshots the input of a sequence, like the fold it replaces.
func copyArray[A any](ma []IOResult[A]) []IOResult[A] {
	if len(ma) == 0 {
		return nil
	}
	fs := make([]IOResult[A], len(ma))
	copy(fs, ma)
	return fs
}

// parAllState collects the outcomes of a parallel traversal.
type parAllState[B any] struct {
	wg sync.WaitGroup
	mu sync.Mutex
	// left is the index of the leftmost failure seen so far, len(out) if none
	left int
	err  error
	next atomic.Int64
	fs   []IOResult[B]
	out  []B
}

// run claims the index of its element from next, so that all goroutines can
// start from one shared method value instead of one closure per element.
func (st *parAllState[B]) run() {
	defer st.wg.Done()
	i := int(st.next.Add(1) - 1)
	b, err := st.fs[i]()
	if err != nil {
		st.mu.Lock()
		if i < st.left {
			st.left, st.err = i, err
		}
		st.mu.Unlock()
		return
	}
	st.out[i] = b
}

// runAllPar runs every element on its own goroutine, all of them even if one
// fails, and returns the values in input order, the index of the leftmost
// failure (len(fs) if none) and its error.
func runAllPar[B any](fs []IOResult[B]) ([]B, int, error) {
	st := &parAllState[B]{fs: fs, out: make([]B, len(fs)), left: len(fs)}
	st.wg.Add(len(fs))
	run := st.run
	for range fs {
		go run()
	}
	st.wg.Wait()
	return st.out, st.left, st.err
}

// sequenceArrayPar runs every element on its own goroutine; the leftmost error wins.
// fused: the Ap fold costs a Map and an Ap closure, a goroutine slot and append growth per element
func sequenceArrayPar[B any](fs []IOResult[B]) IOResult[[]B] {
	return func() ([]B, error) {
		if len(fs) == 0 {
			return nil, nil
		}
		out, _, err := runAllPar(fs)
		if err != nil {
			return result.Left[[]B](err)
		}
		return result.Of(out)
	}
}

// sequenceArraySeq runs the elements one after another and stops at the first error.
// fused: the ApSeq fold costs a Map and an Ap closure and append growth per element
func sequenceArraySeq[B any](fs []IOResult[B]) IOResult[[]B] {
	return func() ([]B, error) {
		if len(fs) == 0 {
			return nil, nil
		}
		out := make([]B, len(fs))
		for i, f := range fs {
			b, err := f()
			if err != nil {
				return result.Left[[]B](err)
			}
			out[i] = b
		}
		return result.Of(out)
	}
}

// traverseRecordBuild collects the keys and applies f to the values, both in
// the map iteration order, when the traversal is built.
func traverseRecordBuild[K comparable, A, B any](m map[K]A, f Kleisli[A, B]) ([]K, []IOResult[B]) {
	if len(m) == 0 {
		return nil, nil
	}
	ks := make([]K, 0, len(m))
	fs := make([]IOResult[B], 0, len(m))
	for k, a := range m {
		ks = append(ks, k)
		fs = append(fs, f(a))
	}
	return ks, fs
}

func traverseRecordBuildWithIndex[K comparable, A, B any](m map[K]A, f func(K, A) IOResult[B]) ([]K, []IOResult[B]) {
	if len(m) == 0 {
		return nil, nil
	}
	ks := make([]K, 0, len(m))
	fs := make([]IOResult[B], 0, len(m))
	for k, a := range m {
		ks = append(ks, k)
		fs = append(fs, f(k, a))
	}
	return ks, fs
}

func sequenceRecordBuild[K comparable, A any](m map[K]IOResult[A]) ([]K, []IOResult[A]) {
	if len(m) == 0 {
		return nil, nil
	}
	ks := make([]K, 0, len(m))
	fs := make([]IOResult[A], 0, len(m))
	for k, fa := range m {
		ks = append(ks, k)
		fs = append(fs, fa)
	}
	return ks, fs
}

// sequenceRecordPar runs every value on its own goroutine; the leftmost error
// (in the build order of the keys) wins.
//
// Like the Ap fold it replaces, the result map is created once, when the
// traversal is built, and every run writes into it (in key order, up to the
// first failure) and returns it.
// fused: the Ap fold costs a Map and an Ap closure and a goroutine slot per entry
func sequenceRecordPar[K comparable, B any](ks []K, fs []IOResult[B]) IOResult[map[K]B] {
	out := make(map[K]B, len(ks))
	return func() (map[K]B, error) {
		if len(fs) == 0 {
			return result.Of(out)
		}
		bs, left, err := runAllPar(fs)
		for i := range left {
			out[ks[i]] = bs[i]
		}
		if err != nil {
			return result.Left[map[K]B](err)
		}
		return result.Of(out)
	}
}

// sequenceRecordSeq runs the values one after another and stops at the first error.
//
// Like the ApSeq fold it replaces, the result map is created once, when the
// traversal is built, and every run writes into it and returns it.
// fused: the ApSeq fold costs a Map and an Ap closure per entry
func sequenceRecordSeq[K comparable, B any](ks []K, fs []IOResult[B]) IOResult[map[K]B] {
	out := make(map[K]B, len(ks))
	return func() (map[K]B, error) {
		for i, f := range fs {
			b, err := f()
			if err != nil {
				return result.Left[map[K]B](err)
			}
			out[ks[i]] = b
		}
		return result.Of(out)
	}
}
