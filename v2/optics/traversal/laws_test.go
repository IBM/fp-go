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

package traversal

import (
	"strconv"
	"testing"

	AR "github.com/IBM/fp-go/v2/array"
	C "github.com/IBM/fp-go/v2/constant"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	I "github.com/IBM/fp-go/v2/identity"
	N "github.com/IBM/fp-go/v2/number"
	OP "github.com/IBM/fp-go/v2/optics/optional"
	OA "github.com/IBM/fp-go/v2/optics/optional/array"
	AT "github.com/IBM/fp-go/v2/optics/traversal/array/const"
	AI "github.com/IBM/fp-go/v2/optics/traversal/array/identity"
	RI "github.com/IBM/fp-go/v2/optics/traversal/record/identity"
	TT "github.com/IBM/fp-go/v2/optics/traversal/testing"
	RR "github.com/IBM/fp-go/v2/record"
	"github.com/stretchr/testify/assert"
)

var (
	eqInts   = AR.Eq(EQ.FromStrictEquals[int]())
	eqRecord = RR.Eq[string](EQ.FromStrictEquals[int]())
	samples  = [][]int{nil, {}, {1}, {-1, 2, -3, 4}}
)

func arrayTraversal() Traversal[[]int, int, []int, int] {
	return F.Pipe1(
		Id[[]int, []int](),
		Compose[[]int, []int, []int, int](AI.FromArray[int]()),
	)
}

func TestModify_Success(t *testing.T) {
	assert.Equal(t, []int{2, 4, 6}, Modify[[]int](N.Mul(2))(arrayTraversal())([]int{1, 2, 3}))
}

func TestModify_EdgeCases(t *testing.T) {
	// the identity traversal of an empty array yields a nil array
	assert.Nil(t, Modify[[]int](N.Mul(2))(arrayTraversal())([]int{}))
}

func TestSet_Success(t *testing.T) {
	assert.Equal(t, []int{7, 7, 7}, Set[[]int](7)(arrayTraversal())([]int{1, 2, 3}))
}

func TestFoldMap_Success(t *testing.T) {
	tr := AT.FromArray[int](N.MonoidSum[int]())
	sum := FoldMap[[]int](N.Mul(10))(tr)
	assert.Equal(t, 60, sum([]int{1, 2, 3}))
	assert.Equal(t, 0, sum(nil))
}

func TestFoldMap_Integration(t *testing.T) {
	tr := AT.FromArray[int](AR.Monoid[string]())
	assert.Equal(t, []string{"1", "2"}, FoldMap[[]int](F.Flow2(strconv.Itoa, AR.Of[string]))(tr)([]int{1, 2}))
	assert.Equal(t, C.Make[[]string, []int]([]string{"1"}), tr(F.Flow3(strconv.Itoa, AR.Of[string], C.Make[[]string, int]))([]int{1}))
}

func TestTraversal_Laws(t *testing.T) {
	t.Run("Id", func(t *testing.T) {
		laws := TT.AssertLaws[[]int, []int](t, eqInts)(Id[[]int, []int]())
		for _, s := range samples {
			assert.True(t, laws(s, AR.Map(N.Mul(2)), AR.Map(N.Add(1))))
		}
	})
	t.Run("array", func(t *testing.T) {
		laws := TT.AssertLaws[[]int, int](t, eqInts)(arrayTraversal())
		for _, s := range samples {
			assert.True(t, laws(s, N.Mul(2), N.Add(1)))
		}
	})
	t.Run("record", func(t *testing.T) {
		laws := TT.AssertLaws[map[string]int, int](t, eqRecord)(RI.FromRecord[string, int]())
		for _, s := range []map[string]int{nil, {}, {"a": 1, "b": -2}} {
			assert.True(t, laws(s, N.Mul(2), N.Add(1)))
		}
	})
	t.Run("filtered", func(t *testing.T) {
		tr := F.Pipe1(
			arrayTraversal(),
			Filter[[]int, []int](I.Of[int], I.Map[int, int])(N.MoreThan(0)),
		)
		laws := TT.AssertLaws[[]int, int](t, eqInts)(tr)
		for _, s := range samples {
			// f and g preserve positivity so the filter is stable
			assert.True(t, laws(s, N.Mul(2), N.Add(1)))
		}
	})
	t.Run("optional as traversal", func(t *testing.T) {
		tr := F.Pipe1(
			arrayTraversal(),
			Compose[[]int, []int, int, int](OP.AsTraversal[Traversal[int, int, int, int]](I.Of[int], I.Map[int, int])(OP.Id[int]())),
		)
		laws := TT.AssertLaws[[]int, int](t, eqInts)(tr)
		at := OP.AsTraversal[Traversal[[]int, int, []int, int]](I.Of[[]int], I.Map[int, []int])(OA.At[int](1))
		atLaws := TT.AssertLaws[[]int, int](t, eqInts)(at)
		for _, s := range samples {
			assert.True(t, laws(s, N.Mul(2), N.Add(1)))
			assert.True(t, atLaws(s, N.Mul(2), N.Add(1)))
		}
	})
}

func TestTraversal_Integration(t *testing.T) {
	t.Run("composition of traversals is associative", func(t *testing.T) {
		nested := AI.FromArray[[]int]()
		inner := AI.FromArray[int]()
		left := F.Pipe2(Id[[][]int, [][]int](), Compose[[][]int, [][]int, [][]int, []int](nested), Compose[[][]int, [][]int, []int, int](inner))
		right := F.Pipe1(Id[[][]int, [][]int](), Compose[[][]int, [][]int, [][]int, int](F.Pipe1(nested, Compose[[][]int, [][]int, []int, int](inner))))
		s := [][]int{{1, 2}, {}, {3}}
		assert.Equal(t, left(N.Mul(3))(s), right(N.Mul(3))(s))
		assert.Equal(t, [][]int{{3, 6}, nil, {9}}, left(N.Mul(3))(s))
	})
	t.Run("GetAll after Modify", func(t *testing.T) {
		tr := AT.FromArray[int](AR.Monoid[int]())
		s := Modify[[]int](N.Add(1))(arrayTraversal())([]int{1, 2})
		assert.Equal(t, []int{2, 3}, GetAll[int](s)(tr))
	})
}
