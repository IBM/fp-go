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

package generic

// Tests for the fused single-pass bodies of this package. They are exercised
// through the array package as well, these tests pin them here directly.

import (
	"strconv"
	"testing"

	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	ORD "github.com/IBM/fp-go/v2/ord"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/stretchr/testify/assert"
)

func isEven(n int) bool { return n%2 == 0 }

func evenIndex(i, _ int) bool { return i%2 == 0 }

func evenToString(n int) O.Option[string] {
	if n%2 == 0 {
		return O.Some(strconv.Itoa(n))
	}
	return O.None[string]()
}

func TestFilterFused(t *testing.T) {
	t.Run("FilterWithIndex", func(t *testing.T) {
		assert.Equal(t, []int{10, 30}, FilterWithIndex[[]int](evenIndex)([]int{10, 20, 30}))
		assert.Nil(t, FilterWithIndex[[]int](evenIndex)(nil))
	})
	t.Run("FilterMap", func(t *testing.T) {
		assert.Equal(t, []string{"2", "4"}, FilterMap[[]int, []string](evenToString)([]int{1, 2, 3, 4}))
		assert.Empty(t, FilterMap[[]int, []string](evenToString)([]int{1, 3}))
		assert.Empty(t, FilterMap[[]int, []string](evenToString)(nil))
	})
	t.Run("FilterMapWithIndex", func(t *testing.T) {
		f := func(i, n int) O.Option[string] {
			if i > 0 {
				return O.Some(strconv.Itoa(n))
			}
			return O.None[string]()
		}
		assert.Equal(t, []string{"2", "3"}, FilterMapWithIndex[[]int, []string](f)([]int{1, 2, 3}))
		assert.Empty(t, FilterMapWithIndex[[]int, []string](f)(nil))
	})
}

func TestPartitionFused(t *testing.T) {
	t.Run("Partition keeps the input order on both sides", func(t *testing.T) {
		p := Partition[[]int](isEven)([]int{1, 2, 3, 4, 5, 6})
		assert.Equal(t, []int{1, 3, 5}, pair.Head(p))
		assert.Equal(t, []int{2, 4, 6}, pair.Tail(p))
	})
	t.Run("Partition with one empty side", func(t *testing.T) {
		all := MonadPartition([]int{2, 4}, isEven)
		assert.Empty(t, pair.Head(all))
		assert.Equal(t, []int{2, 4}, pair.Tail(all))
		none := MonadPartition([]int{1, 3}, isEven)
		assert.Equal(t, []int{1, 3}, pair.Head(none))
		assert.Empty(t, pair.Tail(none))
	})
	t.Run("Partition of nil", func(t *testing.T) {
		p := MonadPartition([]int(nil), isEven)
		assert.Nil(t, pair.Head(p))
		assert.Nil(t, pair.Tail(p))
	})
	t.Run("PartitionWithIndex", func(t *testing.T) {
		p := PartitionWithIndex[[]int](evenIndex)([]int{10, 20, 30, 40, 50})
		assert.Equal(t, []int{20, 40}, pair.Head(p))
		assert.Equal(t, []int{10, 30, 50}, pair.Tail(p))
		e := MonadPartitionWithIndex([]int(nil), evenIndex)
		assert.Nil(t, pair.Head(e))
		assert.Nil(t, pair.Tail(e))
	})
	t.Run("the sides do not share memory", func(t *testing.T) {
		p := MonadPartition([]int{1, 2, 3, 4}, isEven)
		l, r := pair.Head(p), pair.Tail(p)
		l = append(l, 99)
		assert.Equal(t, []int{2, 4}, r)
		assert.Equal(t, []int{1, 3, 99}, l)
	})
}

func TestChainFused(t *testing.T) {
	dup := func(n int) []int { return []int{n, n} }
	t.Run("Chain flattens in order", func(t *testing.T) {
		assert.Equal(t, []int{1, 1, 2, 2}, Chain[[]int, []int](dup)([]int{1, 2}))
	})
	t.Run("Chain with empty results", func(t *testing.T) {
		none := func(int) []int { return nil }
		assert.Empty(t, MonadChain[[]int, []int]([]int{1, 2}, none))
		assert.Empty(t, MonadChain[[]int, []int](nil, dup))
	})
	t.Run("Chain with results of different lengths", func(t *testing.T) {
		rep := func(n int) []int {
			out := make([]int, n)
			for i := range out {
				out[i] = n
			}
			return out
		}
		assert.Equal(t, []int{1, 2, 2, 3, 3, 3}, MonadChain[[]int, []int]([]int{1, 0, 2, 3}, rep))
	})
}

func TestFoldFused(t *testing.T) {
	m := N.MonoidSum[int]()
	t.Run("Fold", func(t *testing.T) {
		assert.Equal(t, 10, Fold[[]int](m)([]int{1, 2, 3, 4}))
		assert.Equal(t, 0, Fold[[]int](m)(nil))
	})
	t.Run("FoldMap", func(t *testing.T) {
		assert.Equal(t, 20, FoldMap[[]int](m)(N.Mul(2))([]int{1, 2, 3, 4}))
		assert.Equal(t, 0, FoldMap[[]int](m)(N.Mul(2))(nil))
	})
	t.Run("FoldMapWithIndex", func(t *testing.T) {
		f := func(i, n int) int { return i * n }
		assert.Equal(t, 0*1+1*2+2*3, FoldMapWithIndex[[]int](m)(f)([]int{1, 2, 3}))
		assert.Equal(t, 0, FoldMapWithIndex[[]int](m)(f)(nil))
	})
}

func TestSortUniqFused(t *testing.T) {
	t.Run("Sort copies and sorts", func(t *testing.T) {
		in := []int{3, 1, 2}
		assert.Equal(t, []int{1, 2, 3}, Sort[[]int](ORD.FromStrictCompare[int]())(in))
		assert.Equal(t, []int{3, 1, 2}, in)
		assert.Empty(t, Sort[[]int](ORD.FromStrictCompare[int]())(nil))
	})
	t.Run("Uniq keeps the first of each key", func(t *testing.T) {
		mod3 := func(n int) int { return n % 3 }
		assert.Equal(t, []int{1, 2, 3}, Uniq[[]int](mod3)([]int{1, 2, 4, 3, 5, 6}))
		assert.Equal(t, []int{1, 2}, StrictUniq([]int{1, 2, 1, 2}))
		assert.Empty(t, StrictUniq([]int(nil)))
	})
}
