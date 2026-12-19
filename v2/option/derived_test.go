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

package option_test

import (
	"errors"
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	P "github.com/IBM/fp-go/v2/pair"
	"github.com/stretchr/testify/assert"
)

type point struct {
	x, y int
}

func setX(x int) func(point) point { return func(p point) point { p.x = x; return p } }
func setY(y int) func(point) point { return func(p point) point { p.y = y; return p } }

var isPositive = O.FromPredicate(N.MoreThan(0))

func TestDerived_Success(t *testing.T) {
	t.Run("ChainFirst keeps the original value", func(t *testing.T) {
		assert.Equal(t, O.Some(5), O.MonadChainFirst(O.Some(5), F.Flow2(strconv.Itoa, O.Of[string])))
		assert.Equal(t, O.Some(5), O.ChainFirst(F.Flow2(strconv.Itoa, O.Of[string]))(O.Some(5)))
		assert.Equal(t, O.Some(5), O.ChainFirstI(func(i int) (string, bool) { return "", true })(O.Some(5)))
		assert.Equal(t, O.Some(5), O.MonadChainFirstI(O.Some(5), func(i int) (string, bool) { return "", true }))
	})
	t.Run("Bind/Let/LetTo/ApS/BindTo match manual equivalents", func(t *testing.T) {
		manual := O.MonadChain(O.Some(point{}), func(p point) O.Option[point] {
			return O.MonadMap(O.Some(p.x+1), func(y int) point { return setY(y)(p) })
		})
		bound := F.Pipe2(O.Do(point{}), O.Bind(setX, F.Constant1[point](O.Some(0))), O.Bind(setY, func(p point) O.Option[int] { return O.Some(p.x + 1) }))
		assert.Equal(t, manual, bound)
		assert.Equal(t, O.Some(point{1, 2}), F.Pipe2(O.Do(point{}), O.Let(setX, F.Constant1[point](1)), O.LetTo(setY, 2)))
		assert.Equal(t, O.Some(point{1, 2}), F.Pipe2(O.Do(point{}), O.ApS(setX, O.Some(1)), O.ApS(setY, O.Some(2))))
		assert.Equal(t, O.Some(point{x: 3}), F.Pipe1(O.Some(3), O.BindTo(func(x int) point { return point{x: x} })))
		assert.Equal(t, O.Some(point{x: 4}), F.Pipe1(O.Do(point{}), O.BindI(setX, func(point) (int, bool) { return 4, true })))
	})
	t.Run("Fold of Some hits the onSome branch", func(t *testing.T) {
		assert.Equal(t, "some 1", O.Fold(F.Constant("none"), func(i int) string { return "some " + strconv.Itoa(i) })(O.Some(1)))
		assert.Equal(t, 2, O.MonadFold(O.Some(1), F.Constant(0), N.Add(1)))
		assert.Equal(t, 1, O.MonadGetOrElse(O.Some(1), F.Constant(0)))
		assert.Equal(t, 6, O.Reduce(func(b, a int) int { return b + a }, 1)(O.Some(5)))
	})
	t.Run("Map, MapTo, ChainTo, Flap, Flatten", func(t *testing.T) {
		assert.Equal(t, O.Some("x"), O.MonadMapTo(O.Some(1), "x"))
		assert.Equal(t, O.Some("x"), O.MapTo[int]("x")(O.Some(1)))
		assert.Equal(t, O.Some("x"), O.MonadChainTo(O.Some(1), O.Some("x")))
		assert.Equal(t, O.Some("x"), O.ChainTo[int](O.Some("x"))(O.Some(1)))
		assert.Equal(t, O.Some(6), O.MonadFlap(O.Some(N.Mul(2)), 3))
		assert.Equal(t, O.Some(6), O.Flap[int](3)(O.Some(N.Mul(2))))
		assert.Equal(t, O.Some(1), O.Flatten(O.Some(O.Some(1))))
		assert.Equal(t, O.Some(5), O.MonadSequence2(O.Some(2), O.Some(3), func(a, b int) O.Option[int] { return O.Some(a + b) }))
		assert.Equal(t, O.Some(5), O.Sequence2(func(a, b int) O.Option[int] { return O.Some(a + b) })(O.Some(2), O.Some(3)))
		assert.Equal(t, O.Some(2), O.ChainI(func(i int) (int, bool) { return i * 2, true })(O.Some(1)))
		assert.Equal(t, O.Some(2), O.MonadChainI(O.Some(1), func(i int) (int, bool) { return i * 2, true }))
	})
	t.Run("constructors", func(t *testing.T) {
		v := 3
		assert.Equal(t, O.Some(&v), O.FromNillable(&v))
		assert.Equal(t, O.Some(3), O.FromNillable2(&v))
		p := O.ToNillable2(O.Some(3))
		assert.Equal(t, 3, *p)
		assert.Equal(t, O.Some(3), O.TryCatch(func() (int, error) { return 3, nil }))
		assert.Equal(t, O.Some(0), O.FromZero[int]()(0))
		assert.Equal(t, O.Some(1), O.FromNonZero[int]()(1))
		assert.Equal(t, O.Some(1), O.FromStrictEq[int]()(1)(1))
		assert.Equal(t, O.Some(1), O.FromEq(EQ.FromStrictEquals[int]())(1)(1))
		assert.Equal(t, O.Some(1), O.FromValidation(func(i int) (int, bool) { return i, true })(1))
		assert.Equal(t, O.Some(1), O.InstanceOf[int](any(1)))
		assert.Equal(t, O.Some[any](1), O.ToAny(1))
		assert.Equal(t, O.None[int](), O.Zero[int]())
		var zero O.Option[int]
		assert.Equal(t, zero, O.Zero[int]())
	})
	t.Run("Exists and ForAll", func(t *testing.T) {
		assert.True(t, O.Exists(N.MoreThan(0))(O.Some(1)))
		assert.False(t, O.Exists(N.MoreThan(0))(O.Some(-1)))
		assert.True(t, O.ForAll(N.MoreThan(0))(O.Some(1)))
		assert.False(t, O.ForAll(N.MoreThan(0))(O.Some(-1)))
	})
}

func TestDerived_Failure(t *testing.T) {
	none := O.None[int]()
	t.Run("None short-circuits without calling the continuation", func(t *testing.T) {
		calls := 0
		count := func(i int) O.Option[int] { calls++; return O.Some(i) }
		countFn := func(i int) int { calls++; return i }
		assert.Equal(t, none, O.MonadChain(none, count))
		assert.Equal(t, none, O.Chain(count)(none))
		assert.Equal(t, none, O.MonadChainFirst(none, count))
		assert.Equal(t, none, O.ChainFirst(count)(none))
		assert.Equal(t, none, O.MonadMap(none, countFn))
		assert.Equal(t, none, O.Map(countFn)(none))
		assert.Equal(t, none, O.MonadAp(O.None[func(int) int](), O.Some(1)))
		assert.Equal(t, none, O.MonadAp(O.Some(countFn), none))
		assert.Equal(t, none, O.Ap[int](none)(O.Some(countFn)))
		assert.Equal(t, none, O.Filter(func(int) bool { calls++; return true })(none))
		assert.Equal(t, none, O.MonadSequence2(none, O.Some(1), func(a, b int) O.Option[int] { calls++; return O.Some(a) }))
		assert.Equal(t, none, O.MonadSequence2(O.Some(1), none, func(a, b int) O.Option[int] { calls++; return O.Some(a) }))
		assert.Equal(t, none, O.ChainI(func(i int) (int, bool) { calls++; return i, true })(none))
		assert.Equal(t, 0, calls)
	})
	t.Run("ChainFirst is None if the continuation is None", func(t *testing.T) {
		assert.Equal(t, none, O.MonadChainFirst(O.Some(1), F.Constant1[int](O.None[string]())))
		assert.Equal(t, none, O.ChainFirstI(func(int) (string, bool) { return "", false })(O.Some(1)))
	})
	t.Run("Fold of None hits the onNone branch", func(t *testing.T) {
		assert.Equal(t, "none", O.Fold(F.Constant("none"), strconv.Itoa)(none))
		assert.Equal(t, 0, O.GetOrElse(F.Constant(0))(none))
		assert.Equal(t, 1, O.Reduce(func(b, a int) int { return b + a }, 1)(none))
	})
	t.Run("MapTo, ChainTo, Flap, Flatten on None", func(t *testing.T) {
		assert.Equal(t, O.None[string](), O.MapTo[int]("x")(none))
		assert.Equal(t, O.None[string](), O.ChainTo[int](O.Some("x"))(none))
		assert.Equal(t, O.None[string](), O.MonadChainTo(O.Some(1), O.None[string]()))
		assert.Equal(t, none, O.Flap[int](3)(O.None[func(int) int]()))
		assert.Equal(t, none, O.Flatten(O.Some(none)))
		assert.Equal(t, none, O.Flatten(O.None[O.Option[int]]()))
	})
	t.Run("constructors yield None", func(t *testing.T) {
		assert.Equal(t, O.None[*int](), O.FromNillable[int](nil))
		assert.Equal(t, none, O.FromNillable2[int](nil))
		assert.Nil(t, O.ToNillable2(none))
		assert.Equal(t, none, O.TryCatch(func() (int, error) { return 3, errors.New("boom") }))
		assert.Equal(t, none, O.FromZero[int]()(1))
		assert.Equal(t, none, O.FromNonZero[int]()(0))
		assert.Equal(t, none, O.FromStrictEq[int]()(1)(2))
		assert.Equal(t, none, O.FromValidation(func(i int) (int, bool) { return i, false })(1))
		assert.Equal(t, none, O.InstanceOf[int](any("x")))
		assert.Equal(t, none, isPositive(-1))
	})
	t.Run("Exists and ForAll on None", func(t *testing.T) {
		assert.False(t, O.Exists(N.MoreThan(0))(none))
		assert.True(t, O.ForAll(N.MoreThan(0))(none))
	})
}

func TestFilter_EdgeCases(t *testing.T) {
	t.Run("Filter keeps matching Some values", func(t *testing.T) {
		assert.Equal(t, O.Some(1), O.Filter(N.MoreThan(0))(O.Some(1)))
		assert.Equal(t, O.None[int](), O.Filter(N.MoreThan(0))(O.Some(-1)))
	})
	t.Run("Filter == Chain(FromPredicate)", func(t *testing.T) {
		for _, fa := range someAndNone {
			assert.Equal(t, O.Chain(isPositive)(fa), O.Filter(N.MoreThan(0))(fa))
		}
	})
	t.Run("filter-map via TraverseArray and CompactArray", func(t *testing.T) {
		filterMap := F.Flow2(O.TraverseArray(F.Flow2(O.Chain(isPositive), O.Of[O.Option[int]])), O.Map(O.CompactArray[int]))
		assert.Equal(t, O.Some([]int{1, 2}), filterMap(someAndNone))
	})
	t.Run("CompactArray drops None and returns nil when empty", func(t *testing.T) {
		assert.Equal(t, []int{1, 2, -3}, O.CompactArray(someAndNone))
		assert.Nil(t, O.CompactArray([]O.Option[int]{O.None[int]()}))
		assert.Nil(t, O.CompactArray[int](nil))
		type ints []int
		assert.Equal(t, ints{1}, O.CompactArrayG[[]O.Option[int], ints]([]O.Option[int]{O.Some(1), O.None[int]()}))
	})
	t.Run("CompactRecord drops None", func(t *testing.T) {
		assert.Equal(t, map[string]int{"a": 1}, O.CompactRecord(map[string]O.Option[int]{"a": O.Some(1), "b": O.None[int]()}))
		assert.Equal(t, map[string]int{}, O.CompactRecord(map[string]O.Option[int]{}))
	})
	t.Run("Partition via Filter and its negation", func(t *testing.T) {
		pos, nonPos := O.Filter(N.MoreThan(0)), O.Filter(N.LessThan(1))
		for _, fa := range someAndNone {
			assert.Equal(t, fa, O.MonadAlt(pos(fa), F.Constant(nonPos(fa))))
			assert.False(t, O.IsSome(pos(fa)) && O.IsSome(nonPos(fa)))
		}
	})
}

func TestAlt_EdgeCases(t *testing.T) {
	t.Run("Alt is lazy on Some", func(t *testing.T) {
		calls := 0
		that := func() O.Option[int] { calls++; return O.Some(0) }
		assert.Equal(t, O.Some(1), O.MonadAlt(O.Some(1), that))
		assert.Equal(t, O.Some(1), O.Alt(that)(O.Some(1)))
		assert.Equal(t, O.Some(1), O.ChainNone(that)(O.Some(1)))
		assert.Equal(t, 0, calls)
		assert.Equal(t, O.Some(0), O.ChainNone(that)(O.None[int]()))
		assert.Equal(t, 1, calls)
	})
	t.Run("AltAllArray picks the first Some", func(t *testing.T) {
		assert.Equal(t, O.Some(1), O.AltAllArray(O.None[int]())(someAndNone))
		assert.Equal(t, O.Some(9), O.AltAllArray(O.Some(9))(someAndNone))
		assert.Equal(t, O.None[int](), O.AltAllArray(O.None[int]())([]O.Option[int]{O.None[int]()}))
		assert.Equal(t, O.Some(9), O.AltAllArray(O.Some(9))(nil))
	})
	t.Run("AltAllSeq stops on infinite sequences", func(t *testing.T) {
		infinite := func(yield func(O.Option[int]) bool) {
			for i := 0; ; i++ {
				if !yield(O.FromPredicate(N.MoreThan(2))(i)) {
					return
				}
			}
		}
		assert.Equal(t, O.Some(3), O.AltAllSeq(O.None[int]())(infinite))
		assert.Equal(t, O.Some(9), O.AltAllSeq(O.Some(9))(infinite))
	})
}

func TestSequencePair_EdgeCases(t *testing.T) {
	assert.Equal(t, O.None[P.Pair[int, int]](), O.SequencePair(P.MakePair(O.Some(1), O.None[int]())))
	assert.Equal(t, O.None[P.Pair[int, int]](), O.SequencePair(P.MakePair(O.None[int](), O.Some(2))))
	assert.Equal(t, O.Some(P.MakePair(1, 2)), O.SequencePair(P.MakePair(O.Some(1), O.Some(2))))
}
