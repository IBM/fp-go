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

package option

import (
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/ord"
	"github.com/stretchr/testify/assert"
)

// tup captures the exact tuple returned by an Operator, including the value of a None.
type tup[A any] struct {
	V  A
	Ok bool
}

func mk[A any](a A, ok bool) tup[A] {
	return tup[A]{a, ok}
}

func itoaK(a int) (string, bool) {
	return Some(strconv.Itoa(a))
}

func doubleK(a int) (int, bool) {
	return Some(utils.Double(a))
}

// TestOperators_Success pins the exact tuples of the core operators for Some inputs.
func TestOperators_Success(t *testing.T) {
	assert.Equal(t, mk(4, true), mk(Map(utils.Double)(Some(2))))
	assert.Equal(t, mk("x", true), mk(MapTo[int]("x")(Some(1))))
	assert.Equal(t, mk("1", true), mk(Chain(itoaK)(Some(1))))
	assert.Equal(t, mk("b", true), mk(ChainTo[int]("b", true)(Some(1))))
	assert.Equal(t, mk(3, true), mk(ChainFirst(itoaK)(Some(3))))
	assert.Equal(t, mk(1, true), mk(Alt(func() (int, bool) { return Some(2) })(Some(1))))
	assert.Equal(t, mk(5, true), mk(Filter(N.MoreThan(0))(Some(5))))
	assert.Equal(t, mk(10, true), mk(Flap[int](5)(Some(utils.Double))))
	assert.Equal(t, mk(10, true), mk(Ap[int](Some(5))(Some(utils.Double))))
	assert.Equal(t, 15, Reduce(utils.Sum, 10)(Some(5)))
	assert.Equal(t, 5, GetOrElse(lazy.Of(0))(Some(5)))
	assert.Equal(t, "some", Fold(lazy.Of("none"), F.Constant1[int]("some"))(Some(5)))
}

// TestOperators_Failure pins the exact tuples (including the value part) for None inputs and failing steps.
func TestOperators_Failure(t *testing.T) {
	assert.Equal(t, mk(0, false), mk(Map(utils.Double)(7, false)))
	assert.Equal(t, mk("x", false), mk(MapTo[int]("x")(7, false)))
	assert.Equal(t, mk("", false), mk(Chain(itoaK)(7, false)))
	assert.Equal(t, mk("b", false), mk(ChainTo[int]("b", true)(7, false)))
	assert.Equal(t, mk("b", false), mk(ChainTo[int]("b", false)(7, true)))
	assert.Equal(t, mk(7, false), mk(ChainFirst(itoaK)(7, false)))
	assert.Equal(t, mk(7, false), mk(ChainFirst(func(int) (string, bool) { return "y", false })(7, true)))
	assert.Equal(t, mk(2, true), mk(Alt(func() (int, bool) { return 2, true })(7, false)))
	assert.Equal(t, mk(3, false), mk(Alt(func() (int, bool) { return 3, false })(7, false)))
	assert.Equal(t, mk(-5, false), mk(Filter(N.MoreThan(0))(-5, true)))
	assert.Equal(t, mk(5, false), mk(Filter(N.MoreThan(0))(5, false)))
	assert.Equal(t, mk(0, false), mk(Flap[int](5)(utils.Double, false)))
	assert.Equal(t, mk(0, false), mk(Ap[int](5, false)(Some(utils.Double))))
	assert.Equal(t, mk(0, false), mk(Ap[int](Some(5))(utils.Double, false)))
	assert.Equal(t, 10, Reduce(utils.Sum, 10)(5, false))
	assert.Equal(t, 0, GetOrElse(lazy.Of(0))(5, false))
	assert.Equal(t, "none", Fold(lazy.Of("none"), F.Constant1[int]("some"))(5, false))
}

// TestOperators_EdgeCases verifies short-circuiting: the callbacks are not invoked for None.
func TestOperators_EdgeCases(t *testing.T) {
	calls := 0
	k := func(a int) (int, bool) { calls++; return a, true }
	f := func(a int) int { calls++; return a }
	p := func(int) bool { calls++; return true }
	alt := func() (int, bool) { calls++; return 0, true }

	Map(f)(1, false)
	Chain(k)(1, false)
	ChainFirst(k)(1, false)
	Filter(p)(1, false)
	Alt(alt)(1, true)
	Bind(func(int) func(int) int { return f }, k)(1, false)
	Let(func(int) func(int) int { return f }, f)(1, false)
	BindTo(f)(1, false)
	ApS(func(int) func(int) int { return f })(1, true)(1, false)
	GetOrElse(func() int { calls++; return 0 })(1, true)
	Fold(func() int { calls++; return 0 }, F.Identity[int])(1, true)
	assert.Equal(t, 0, calls)

	// Bind does not call the setter when f fails
	b, bok := Bind(func(int) func(int) string { calls++; return strconv.Itoa }, func(int) (int, bool) { return 0, false })(1, true)
	assert.Equal(t, mk("", false), mk(b, bok))
	assert.Equal(t, 0, calls)
}

// TestBindFamily_Integration pins the exact tuples of the do-notation operators.
func TestBindFamily_Integration(t *testing.T) {
	set := func(a int) func(int) string { return func(s int) string { return strconv.Itoa(s + a) } }
	assert.Equal(t, mk("3", true), mk(Bind(set, doubleK)(Some(1))))
	assert.Equal(t, mk("", false), mk(Bind(set, doubleK)(1, false)))
	assert.Equal(t, mk("3", true), mk(Let(set, utils.Double)(Some(1))))
	assert.Equal(t, mk("", false), mk(Let(set, utils.Double)(1, false)))
	assert.Equal(t, mk("6", true), mk(LetTo(set, 5)(Some(1))))
	assert.Equal(t, mk("", false), mk(LetTo(set, 5)(1, false)))
	assert.Equal(t, mk("1", true), mk(BindTo(strconv.Itoa)(Some(1))))
	assert.Equal(t, mk("", false), mk(BindTo(strconv.Itoa)(1, false)))
	assert.Equal(t, mk("6", true), mk(ApS(set)(Some(5))(Some(1))))
	assert.Equal(t, mk("", false), mk(ApS(set)(5, false)(Some(1))))
	assert.Equal(t, mk("", false), mk(ApS(set)(Some(5))(1, false)))
	assert.Equal(t, mk(7, true), mk(Do(7)))
}

// TestTraverse_EdgeCases pins the exact results of the traversals, including partial results on failure.
func TestTraverse_EdgeCases(t *testing.T) {
	pos := func(a int) (int, bool) { return a * 10, a > 0 }
	posI := func(i, a int) (int, bool) { return a + i, a > 0 }
	posK := func(k string, a int) (string, bool) { return k + strconv.Itoa(a), a > 0 }

	assert.Equal(t, mk([]int(nil), true), mk(TraverseArray(pos)([]int{})))
	assert.Equal(t, mk([]int{10, 20}, true), mk(TraverseArray(pos)([]int{1, 2})))
	assert.Equal(t, mk([]int{10, 0, 0}, false), mk(TraverseArray(pos)([]int{1, -1, 3})))
	assert.Equal(t, mk([]int(nil), true), mk(TraverseArrayWithIndex(posI)(nil)))
	assert.Equal(t, mk([]int{1, 3}, true), mk(TraverseArrayWithIndex(posI)([]int{1, 2})))
	assert.Equal(t, mk([]int{1, 0, 0}, false), mk(TraverseArrayWithIndex(posI)([]int{1, -1, 3})))

	assert.Equal(t, mk(map[string]int{}, true), mk(TraverseRecord[string](pos)(nil)))
	assert.Equal(t, mk(map[string]int{"a": 10}, true), mk(TraverseRecord[string](pos)(map[string]int{"a": 1})))
	assert.Equal(t, mk(map[string]int{}, false), mk(TraverseRecord[string](pos)(map[string]int{"a": -1})))
	assert.Equal(t, mk(map[string]string{"a": "a1"}, true), mk(TraverseRecordWithIndex(posK)(map[string]int{"a": 1})))
	assert.Equal(t, mk(map[string]string{}, false), mk(TraverseRecordWithIndex(posK)(map[string]int{"a": -1})))
}

// TestEqOrd_Success pins Eq and Ord on all four Some/None combinations.
func TestEqOrd_Success(t *testing.T) {
	e := Eq(EQ.FromStrictEquals[int]())
	assert.True(t, e(Some(1))(Some(1)))
	assert.False(t, e(Some(1))(Some(2)))
	assert.False(t, e(Some(1))(1, false))
	assert.False(t, e(1, false)(Some(1)))
	assert.True(t, e(1, false)(2, false))

	o := Ord(ord.FromStrictCompare[int]())
	assert.Equal(t, -1, o(Some(1))(Some(2)))
	assert.Equal(t, 0, o(Some(2))(Some(2)))
	assert.Equal(t, 1, o(Some(3))(Some(2)))
	assert.Equal(t, 1, o(Some(1))(1, false))
	assert.Equal(t, -1, o(1, false)(Some(1)))
	assert.Equal(t, 0, o(1, false)(2, false))
}

// TestToType_EdgeCases pins ToType and ToAny.
func TestToType_EdgeCases(t *testing.T) {
	assert.Equal(t, mk(1, true), mk(ToType[int](any(1))))
	assert.Equal(t, mk(0, false), mk(ToType[int](any("x"))))
	assert.Equal(t, mk(0, false), mk(ToType[int](nil)))
	assert.Equal(t, mk[any](1, true), mk(ToAny(1)))
}
