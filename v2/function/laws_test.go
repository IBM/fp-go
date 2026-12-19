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

package function

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

func lawInc(i int) int    { return i + 1 }
func lawDouble(i int) int { return i * 2 }
func lawSub(a, b int) int { return a - b }

// TestCategoryLaws_Success checks identity and associativity of function composition.
func TestCategoryLaws_Success(t *testing.T) {
	for i := range 10 {
		t.Run("left identity", func(t *testing.T) {
			assert.Equal(t, lawInc(i), Flow2(Identity[int], lawInc)(i))
		})
		t.Run("right identity", func(t *testing.T) {
			assert.Equal(t, lawInc(i), Flow2(lawInc, Identity[int])(i))
		})
		t.Run("associativity", func(t *testing.T) {
			left := Flow2(Flow2(lawInc, lawDouble), strconv.Itoa)
			right := Flow2(lawInc, Flow2(lawDouble, strconv.Itoa))
			assert.Equal(t, left(i), right(i))
			assert.Equal(t, left(i), Flow3(lawInc, lawDouble, strconv.Itoa)(i))
		})
		t.Run("pipe equals flow", func(t *testing.T) {
			assert.Equal(t, Flow3(lawInc, lawDouble, strconv.Itoa)(i), Pipe3(i, lawInc, lawDouble, strconv.Itoa))
		})
	}
}

// TestCurryLaws_Success checks round-trip and permutation laws of curry, swap and flip.
func TestCurryLaws_Success(t *testing.T) {
	curried := Curry2(lawSub)
	for a := range 5 {
		for b := range 5 {
			t.Run("uncurry after curry", func(t *testing.T) {
				assert.Equal(t, lawSub(a, b), Uncurry2(curried)(a, b))
			})
			t.Run("swap involution", func(t *testing.T) {
				assert.Equal(t, lawSub(a, b), Swap(Swap(lawSub))(a, b))
				assert.Equal(t, lawSub(b, a), Swap(lawSub)(a, b))
			})
			t.Run("flip involution", func(t *testing.T) {
				assert.Equal(t, curried(a)(b), Flip(Flip(curried))(a)(b))
				assert.Equal(t, curried(b)(a), Flip(curried)(a)(b))
			})
			t.Run("flip of curry equals curry of swap", func(t *testing.T) {
				assert.Equal(t, Curry2(Swap(lawSub))(a)(b), Flip(curried)(a)(b))
				assert.Equal(t, CurryBA(lawSub)(a)(b), Flip(curried)(a)(b))
			})
			t.Run("bind matches curry", func(t *testing.T) {
				assert.Equal(t, curried(a)(b), Bind1st(lawSub, a)(b))
				assert.Equal(t, curried(a)(b), Bind2nd(lawSub, b)(a))
				assert.Equal(t, curried(a)(b), Bind1of2(lawSub)(a)(b))
			})
		}
	}
}

// TestFlip_EdgeCases checks that Flip is lazy and evaluates f once per full application.
func TestFlip_EdgeCases(t *testing.T) {
	calls := 0
	f := func(a int) func(int) int {
		calls++
		return Bind1st(lawSub, a)
	}
	flipped := Flip(f)
	partial := flipped(1)
	assert.Equal(t, 0, calls)
	assert.Equal(t, 2, partial(3))
	assert.Equal(t, 1, calls)
	assert.Equal(t, 4, partial(5))
	assert.Equal(t, 2, calls)
}

// TestDerefSafe_EdgeCases checks that the fallback is evaluated lazily and on every nil input.
func TestDerefSafe_EdgeCases(t *testing.T) {
	calls := 0
	deref := DerefSafe(func() int {
		calls++
		return -1
	})
	assert.Equal(t, 0, calls)
	assert.Equal(t, 7, deref(Ref(7)))
	assert.Equal(t, 0, calls)
	assert.Equal(t, -1, deref(nil))
	assert.Equal(t, -1, deref(nil))
	assert.Equal(t, 2, calls)
}

// TestConstantLaws_Success checks that constants ignore their inputs and compose as absorbing elements.
func TestConstantLaws_Success(t *testing.T) {
	for i := range 5 {
		assert.Equal(t, 42, Constant1[int](42)(i))
		assert.Equal(t, 42, Flow2(lawInc, Constant1[int](42))(i))
		assert.Equal(t, 42, Constant2[int, string](42)(i, strconv.Itoa(i)))
		assert.Equal(t, i, First(i, "x"))
		assert.Equal(t, i, Second("x", i))
		assert.Equal(t, Second("x", i), SK("x", i))
	}
}

// TestTernary_Integration checks that Ternary evaluates exactly one branch.
func TestTernary_Integration(t *testing.T) {
	trueCalls, falseCalls := 0, 0
	f := Ternary(
		func(i int) bool { return i > 0 },
		func(i int) int { trueCalls++; return i },
		func(i int) int { falseCalls++; return -i },
	)
	assert.Equal(t, 3, f(3))
	assert.Equal(t, 3, f(-3))
	assert.Equal(t, 1, trueCalls)
	assert.Equal(t, 1, falseCalls)
}
