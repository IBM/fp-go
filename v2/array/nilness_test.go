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

package array

import (
	"strconv"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	M "github.com/IBM/fp-go/v2/monoid"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/stretchr/testify/assert"
)

// recordingMonoid is a string monoid that logs every call to Empty and Concat
func recordingMonoid(log *[]string) M.Monoid[string] {
	return M.MakeMonoid(func(l, r string) string {
		*log = append(*log, "concat("+l+","+r+")")
		return l + r
	}, "")
}

func TestFoldMap_EdgeCases(t *testing.T) {
	cases := [][]int{nil, {}, {1}, {1, 2}, {1, 2, 3}}
	expected := [][]string{
		nil,
		nil,
		{"f(1)"},
		{"f(1)", "f(2)", "concat(1,2)"},
		{"f(1)", "f(2)", "concat(1,2)", "f(3)", "concat(12,3)"},
	}
	for i, as := range cases {
		var log []string
		m := recordingMonoid(&log)
		f := func(a int) string {
			s := strconv.Itoa(a)
			log = append(log, "f("+s+")")
			return s
		}
		FoldMap[int](m)(f)(as)
		assert.Equal(t, expected[i], log, "FoldMap call sequence for %v", as)
	}
}

func TestFold_EdgeCases(t *testing.T) {
	cases := [][]string{nil, {}, {"a"}, {"a", "b"}, {"a", "b", "c"}}
	expected := [][]string{
		nil,
		nil,
		nil,
		{"concat(a,b)"},
		{"concat(a,b)", "concat(ab,c)"},
	}
	for i, as := range cases {
		var log []string
		Fold(recordingMonoid(&log))(as)
		assert.Equal(t, expected[i], log, "Fold call sequence for %v", as)
	}
}

func TestNilness_EdgeCases(t *testing.T) {
	empty := []int{}
	inputs := map[string][]int{"nil": nil, "empty": empty}

	for name, in := range inputs {
		t.Run(name, func(t *testing.T) {
			assert.Nil(t, MonadChain(in, Of[int]))
			assert.Nil(t, Chain(Of[int])(in))
			assert.Nil(t, Filter(isEvenInt)(in))
			assert.Nil(t, FilterWithIndex(func(int, int) bool { return true })(in))
			assert.Nil(t, FilterRef(func(*int) bool { return true })(in))
			assert.Nil(t, FilterMapRef(func(*int) bool { return true }, F.Deref[int])(in))
			assert.Nil(t, FilterMap(O.Of[int])(in))
			assert.Nil(t, FilterMapWithIndex(func(_ int, a int) O.Option[int] { return O.Of(a) })(in))
			p := Partition(isEvenInt)(in)
			assert.Nil(t, pair.Head(p))
			assert.Nil(t, pair.Tail(p))
			pi := PartitionWithIndex(func(int, int) bool { return true })(in)
			assert.Nil(t, pair.Head(pi))
			assert.Nil(t, pair.Tail(pi))
			pm := PartitionMap(E.Of[string, int])(in)
			assert.Nil(t, pair.Head(pm))
			assert.Nil(t, pair.Tail(pm))
			assert.Nil(t, Extend(Size[int])(in))
			assert.Nil(t, Uniq(F.Identity[int])(in))
			assert.Nil(t, StrictUniq(in))
			assert.Equal(t, O.None[int](), Head(in))
			assert.Equal(t, O.None[int](), Last(in))
			assert.Equal(t, O.None[int](), FindFirst(isEvenInt)(in))
			assert.Equal(t, O.None[int](), FindLast(isEvenInt)(in))
			assert.Equal(t, O.None[int](), FindFirstWithIndex(func(int, int) bool { return true })(in))
			assert.Equal(t, O.None[int](), FindLastWithIndex(func(int, int) bool { return true })(in))
			assert.False(t, Any(isEvenInt)(in))
			assert.Equal(t, 7, Reduce(func(b, a int) int { return b + a }, 7)(in))
			assert.Equal(t, 7, ReduceRight(func(a, b int) int { return b + a }, 7)(in))

			// operations that return a non-nil empty slice
			assert.NotNil(t, PrependAll(0)(in))
			assert.Empty(t, PrependAll(0)(in))
			assert.NotNil(t, Copy(in))
			assert.NotNil(t, MonadMapRef(in, F.Deref[int]))
			assert.NotNil(t, ZipWith(in, in, func(a, b int) int { return a + b }))
			assert.NotNil(t, ArrayConcatAll(in))
		})
	}

	t.Run("chain to empty inner slices", func(t *testing.T) {
		assert.Nil(t, MonadChain(From(1, 2), F.Constant1[int]([]int{})))
		assert.Nil(t, MonadChain(From(1, 2), F.Constant1[int]([]int(nil))))
	})

	t.Run("no match yields nil", func(t *testing.T) {
		assert.Nil(t, Filter(F.Constant1[int](false))(From(1, 2)))
		assert.Nil(t, FilterMap(F.Constant1[int](O.None[int]()))(From(1, 2)))
		p := Partition(F.Constant1[int](true))(From(1, 2))
		assert.Nil(t, pair.Head(p))
		assert.Equal(t, From(1, 2), pair.Tail(p))
	})

	t.Run("Intersperse keeps the input when empty", func(t *testing.T) {
		assert.Nil(t, Intersperse(0)(nil))
		assert.NotNil(t, Intersperse(0)(empty))
	})

	t.Run("Uniq keeps first occurrences and is reusable", func(t *testing.T) {
		u := Uniq(func(a int) int { return a % 3 })
		assert.Equal(t, From(1, 2, 3), u(From(1, 2, 4, 3, 5, 6)))
		assert.Equal(t, From(1, 2, 3), u(From(1, 2, 4, 3, 5, 6)))
	})

	t.Run("Find returns the matching element", func(t *testing.T) {
		as := From(1, 2, 3, 4)
		assert.Equal(t, O.Of(2), FindFirst(isEvenInt)(as))
		assert.Equal(t, O.Of(4), FindLast(isEvenInt)(as))
		assert.Equal(t, O.Of(3), FindFirstWithIndex(func(i, _ int) bool { return i == 2 })(as))
		assert.Equal(t, O.Of(1), FindLastWithIndex(func(i, _ int) bool { return i == 0 })(as))
	})
}

func isEvenInt(n int) bool { return n%2 == 0 }
