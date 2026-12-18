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

package array_test

import (
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/array"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/stretchr/testify/assert"
)

func TestReduce_Success(t *testing.T) {
	as := []string{"a", "b", "c"}
	cat := func(acc, s string) string { return acc + s }

	assert.Equal(t, "abc", INTA.Reduce(as, cat, ""))
	assert.Equal(t, "cba", INTA.ReduceRight(as, F.Swap(cat), ""))
	assert.Equal(t, "0a1b2c", INTA.ReduceWithIndex(as, func(i int, acc, s string) string { return acc + strconv.Itoa(i) + s }, ""))
	assert.Equal(t, "2c1b0a", INTA.ReduceRightWithIndex(as, func(i int, s, acc string) string { return acc + strconv.Itoa(i) + s }, ""))
	assert.Equal(t, "x", INTA.Reduce([]string(nil), cat, "x"))
	assert.Equal(t, "x", INTA.ReduceRight([]string(nil), F.Swap(cat), "x"))
}

func TestMap_Success(t *testing.T) {
	assert.Equal(t, []int{2, 4, 6}, INTA.MonadMap[[]int, []int]([]int{1, 2, 3}, N.Mul(2)))
	assert.Equal(t, []string{"1", "2"}, INTA.Map[[]int, []string](strconv.Itoa)([]int{1, 2}))
	assert.Equal(t, []int{0, 2, 6}, INTA.MonadMapWithIndex[[]int, []int]([]int{1, 2, 3}, func(i, n int) int { return i * n }))
	assert.Nil(t, INTA.MonadMap[[]int, []int]([]int{}, N.Mul(2)))
	assert.Nil(t, INTA.MonadMapWithIndex[[]int, []int](nil, func(i, n int) int { return i * n }))
}

func TestSlice_EdgeCases(t *testing.T) {
	as := []int{0, 1, 2, 3, 4}
	assert.Equal(t, []int{1, 2}, INTA.Slice[[]int](1, 3)(as))
	assert.Equal(t, []int{3}, INTA.Slice[[]int](-2, -1)(as))
	assert.Equal(t, []int{2, 3, 4}, INTA.Slice[[]int](2, 10)(as))
	assert.Equal(t, []int{0, 1}, INTA.Slice[[]int](-10, 2)(as))
	assert.Nil(t, INTA.Slice[[]int](6, 8)(as))
	assert.Nil(t, INTA.Slice[[]int](3, 1)(as))
	assert.Equal(t, []int{3, 4}, INTA.SliceRight[[]int](3)(as))
	assert.Equal(t, []int{4}, INTA.SliceRight[[]int](-1)(as))
	assert.Nil(t, INTA.SliceRight[[]int](5)(as))
}

func TestPredicates_Success(t *testing.T) {
	assert.True(t, INTA.IsEmpty([]int{}))
	assert.False(t, INTA.IsEmpty([]int{1}))
	assert.True(t, INTA.IsNil([]int(nil)))
	assert.False(t, INTA.IsNil([]int{}))
	assert.True(t, INTA.IsNonNil([]int{}))
	assert.Nil(t, INTA.EmptyToNil([]int{}))
	assert.Equal(t, []int{1}, INTA.EmptyToNil([]int{1}))
}

func TestConstruction_Success(t *testing.T) {
	assert.Equal(t, []int{1}, INTA.Of[[]int](1))
	assert.Nil(t, INTA.Empty[[]int]())
	assert.Nil(t, INTA.ConstNil[[]int]())
	assert.Equal(t, []int{0, 1, 4}, INTA.MakeBy[[]int](3, func(i int) int { return i * i }))
	assert.Nil(t, INTA.MakeBy[[]int](0, F.Identity[int]))
}

func TestCopying_Success(t *testing.T) {
	as := []int{1, 2}

	assert.Equal(t, []int{1, 2, 3}, INTA.Append(as, 3))
	assert.Equal(t, []int{1, 2, 3}, INTA.Push(as, 3))
	assert.Equal(t, []int{1, 2, 3}, INTA.UpsertAt[[]int](3)(as))
	assert.Equal(t, []int{0, 1, 2}, INTA.Prepend[func([]int) []int](0)(as))
	assert.Equal(t, []int{1, 9}, INTA.UnsafeUpdateAt(as, 1, 9))
	assert.Equal(t, []int{1, 2}, as)

	assert.Equal(t, []int{1, 2, 1, 2}, INTA.Concat(as, as))
	assert.Equal(t, as, INTA.Concat(nil, as))
	assert.Equal(t, as, INTA.Concat(as, nil))

	assert.Equal(t, []int{3, 2, 1}, INTA.Reverse([]int{1, 2, 3}))
	assert.Nil(t, INTA.Reverse([]int(nil)))
}

func TestClone_Success(t *testing.T) {
	t.Run("copies the elements into a new array", func(t *testing.T) {
		in := []int{1, 2, 3}
		out := INTA.Clone(in)
		assert.Equal(t, in, out)
		out[0] = 9
		assert.Equal(t, 1, in[0])
	})
}

func TestClone_EdgeCases(t *testing.T) {
	t.Run("nil and empty yield nil", func(t *testing.T) {
		assert.Nil(t, INTA.Clone([]int(nil)))
		assert.Nil(t, INTA.Clone([]int{}))
	})
}
