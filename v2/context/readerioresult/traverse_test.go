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

package readerioresult

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync/atomic"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

type (
	arrayTraversal   = func(Kleisli[int, string]) Kleisli[[]int, []string]
	arrayTraversalI  = func(func(int, int) ReaderIOResult[string]) Kleisli[[]int, []string]
	recordTraversal  = func(Kleisli[int, string]) Kleisli[map[string]int, map[string]string]
	recordTraversalI = func(func(string, int) ReaderIOResult[string]) Kleisli[map[string]int, map[string]string]
)

var errTraverse = errors.New("traverse failure")

func toStr(i int) ReaderIOResult[string] {
	return Of(strconv.Itoa(i))
}

func failOn(n int) Kleisli[int, string] {
	return func(i int) ReaderIOResult[string] {
		if i == n {
			return Left[string](errTraverse)
		}
		return toStr(i)
	}
}

func arrayTraversals() map[string]arrayTraversal {
	return map[string]arrayTraversal{
		"TraverseArray":    TraverseArray[int, string],
		"TraverseArraySeq": TraverseArraySeq[int, string],
		"TraverseArrayPar": TraverseArrayPar[int, string],
		"MonadTraverseArraySeq": func(f Kleisli[int, string]) Kleisli[[]int, []string] {
			return func(as []int) ReaderIOResult[[]string] { return MonadTraverseArraySeq(as, f) }
		},
		"MonadTraverseArrayPar": func(f Kleisli[int, string]) Kleisli[[]int, []string] {
			return func(as []int) ReaderIOResult[[]string] { return MonadTraverseArrayPar(as, f) }
		},
	}
}

func arrayTraversalsI() map[string]arrayTraversalI {
	return map[string]arrayTraversalI{
		"TraverseArrayWithIndex":    TraverseArrayWithIndex[int, string],
		"TraverseArrayWithIndexSeq": TraverseArrayWithIndexSeq[int, string],
		"TraverseArrayWithIndexPar": TraverseArrayWithIndexPar[int, string],
	}
}

func recordTraversals() map[string]recordTraversal {
	return map[string]recordTraversal{
		"TraverseRecord":    TraverseRecord[string, int, string],
		"TraverseRecordSeq": TraverseRecordSeq[string, int, string],
		"TraverseRecordPar": TraverseRecordPar[string, int, string],
		"MonadTraverseRecordSeq": func(f Kleisli[int, string]) Kleisli[map[string]int, map[string]string] {
			return func(as map[string]int) ReaderIOResult[map[string]string] { return MonadTraverseRecordSeq(as, f) }
		},
		"MonadTraverseRecordPar": func(f Kleisli[int, string]) Kleisli[map[string]int, map[string]string] {
			return func(as map[string]int) ReaderIOResult[map[string]string] { return MonadTraverseRecordPar(as, f) }
		},
	}
}

func recordTraversalsI() map[string]recordTraversalI {
	return map[string]recordTraversalI{
		"TraverseRecordWithIndex":    TraverseRecordWithIndex[string, int, string],
		"TraverseRecordWithIndexSeq": TraverseRecordWithIndexSeq[string, int, string],
		"TraverseRecordWithIndexPar": TraverseRecordWithIndexPar[string, int, string],
	}
}

func TestTraverseArrayVariants_Success(t *testing.T) {
	for name, trav := range arrayTraversals() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, result.Of([]string{"1", "2", "3"}), trav(toStr)([]int{1, 2, 3})(t.Context())())
		})
	}
	for name, trav := range arrayTraversalsI() {
		t.Run(name, func(t *testing.T) {
			f := func(i, a int) ReaderIOResult[string] { return Of(fmt.Sprintf("%d:%d", i, a)) }
			assert.Equal(t, result.Of([]string{"0:1", "1:2"}), trav(f)([]int{1, 2})(t.Context())())
		})
	}
}

func TestTraverseArrayVariants_Failure(t *testing.T) {
	for name, trav := range arrayTraversals() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, result.Left[[]string](errTraverse), trav(failOn(2))([]int{1, 2, 3})(t.Context())())
		})
	}
	for name, trav := range arrayTraversalsI() {
		t.Run(name, func(t *testing.T) {
			f := func(i, a int) ReaderIOResult[string] { return failOn(1)(i) }
			assert.Equal(t, result.Left[[]string](errTraverse), trav(f)([]int{5, 6})(t.Context())())
		})
	}
}

func TestTraverseArrayVariants_EdgeCases(t *testing.T) {
	cancelled, cancel := context.WithCancelCause(t.Context())
	cancel(errTraverse)

	for name, trav := range arrayTraversals() {
		t.Run(name+"/empty", func(t *testing.T) {
			assert.Equal(t, result.Of[[]string](nil), trav(toStr)(nil)(t.Context())())
		})
		t.Run(name+"/cancelled", func(t *testing.T) {
			var calls atomic.Int32
			f := func(i int) ReaderIOResult[string] {
				return FromIO(func() string { calls.Add(1); return strconv.Itoa(i) })
			}
			assert.True(t, result.IsLeft(trav(f)([]int{1, 2})(cancelled)()))
			assert.Equal(t, int32(0), calls.Load())
		})
	}
	for name, trav := range arrayTraversalsI() {
		t.Run(name+"/empty", func(t *testing.T) {
			f := func(i, a int) ReaderIOResult[string] { return toStr(a) }
			assert.Equal(t, result.Of[[]string](nil), trav(f)(nil)(t.Context())())
		})
	}
}

func TestTraverseRecordVariants_Success(t *testing.T) {
	in := map[string]int{"a": 1, "b": 2}
	for name, trav := range recordTraversals() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, result.Of(map[string]string{"a": "1", "b": "2"}), trav(toStr)(in)(t.Context())())
		})
	}
	for name, trav := range recordTraversalsI() {
		t.Run(name, func(t *testing.T) {
			f := func(k string, a int) ReaderIOResult[string] { return Of(fmt.Sprintf("%s%d", k, a)) }
			assert.Equal(t, result.Of(map[string]string{"a": "a1", "b": "b2"}), trav(f)(in)(t.Context())())
		})
	}
}

func TestTraverseRecordVariants_Failure(t *testing.T) {
	in := map[string]int{"a": 1, "b": 2}
	for name, trav := range recordTraversals() {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, result.Left[map[string]string](errTraverse), trav(failOn(2))(in)(t.Context())())
		})
	}
	for name, trav := range recordTraversalsI() {
		t.Run(name, func(t *testing.T) {
			f := func(_ string, a int) ReaderIOResult[string] { return failOn(1)(a) }
			assert.Equal(t, result.Left[map[string]string](errTraverse), trav(f)(in)(t.Context())())
		})
	}
}

func TestTraverseRecordVariants_EdgeCases(t *testing.T) {
	cancelled, cancel := context.WithCancelCause(t.Context())
	cancel(errTraverse)

	for name, trav := range recordTraversals() {
		t.Run(name+"/cancelled", func(t *testing.T) {
			var calls atomic.Int32
			f := func(i int) ReaderIOResult[string] {
				return FromIO(func() string { calls.Add(1); return strconv.Itoa(i) })
			}
			assert.True(t, result.IsLeft(trav(f)(map[string]int{"a": 1})(cancelled)()))
			assert.Equal(t, int32(0), calls.Load())
		})
	}
}

func TestSequenceVariants_Success(t *testing.T) {
	arr := []ReaderIOResult[int]{Of(1), Of(2)}
	rec := map[string]ReaderIOResult[int]{"a": Of(1)}

	assert.Equal(t, result.Of([]int{1, 2}), SequenceArray(arr)(t.Context())())
	assert.Equal(t, result.Of([]int{1, 2}), SequenceArraySeq(arr)(t.Context())())
	assert.Equal(t, result.Of([]int{1, 2}), SequenceArrayPar(arr)(t.Context())())
	assert.Equal(t, result.Of(map[string]int{"a": 1}), SequenceRecord(rec)(t.Context())())
	assert.Equal(t, result.Of(map[string]int{"a": 1}), SequenceRecordSeq(rec)(t.Context())())
	assert.Equal(t, result.Of(map[string]int{"a": 1}), SequenceRecordPar(rec)(t.Context())())
}

func TestSequenceVariants_Failure(t *testing.T) {
	arr := []ReaderIOResult[int]{Of(1), Left[int](errTraverse)}
	rec := map[string]ReaderIOResult[int]{"a": Of(1), "b": Left[int](errTraverse)}

	for _, r := range []ReaderIOResult[[]int]{SequenceArray(arr), SequenceArraySeq(arr), SequenceArrayPar(arr)} {
		assert.Equal(t, result.Left[[]int](errTraverse), r(t.Context())())
	}
	for _, r := range []ReaderIOResult[map[string]int]{SequenceRecord(rec), SequenceRecordSeq(rec), SequenceRecordPar(rec)} {
		assert.Equal(t, result.Left[map[string]int](errTraverse), r(t.Context())())
	}
}

// TestTraverseArraySeq_Integration checks that the sequential traversal runs the effects
// exactly once each and in order; being applicative it does not short-circuit.
func TestTraverseArraySeq_Integration(t *testing.T) {
	var log []int
	f := func(i int) ReaderIOResult[string] {
		return F.Pipe1(
			FromIO(func() int { recordEffect(&log, i); return i }),
			Chain(failOn(2)),
		)
	}
	trav := TraverseArraySeq(f)([]int{1, 2, 3})
	assert.Empty(t, log)

	assert.Equal(t, result.Left[[]string](errTraverse), trav(t.Context())())
	assert.Equal(t, []int{1, 2, 3}, log)
}

// TestSequenceArray_Laws checks that Sequence equals Traverse(Identity) and that
// traversing with Of equals Of.
func TestSequenceArray_Laws(t *testing.T) {
	in := []int{1, 2, 3}
	arr := []ReaderIOResult[int]{Of(1), Of(2), Of(3)}

	assert.Equal(t, TraverseArray(F.Identity[ReaderIOResult[int]])(arr)(t.Context())(), SequenceArray(arr)(t.Context())())
	assert.Equal(t, Of(in)(t.Context())(), TraverseArray(Of[int])(in)(t.Context())())
	assert.Equal(t, Of(in)(t.Context())(), TraverseArraySeq(Of[int])(in)(t.Context())())
	assert.Equal(t, Of(in)(t.Context())(), TraverseArrayPar(Of[int])(in)(t.Context())())
}
