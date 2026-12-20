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

package state

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/stretchr/testify/assert"
)

type directAcc struct {
	X int
	Y int
}

// push appends a marker to the state (a []int log) and returns the given value.
func push[A any](marker int, a A) State[[]int, A] {
	return func(s []int) Pair[[]int, A] {
		return pair.MakePair(append(append([]int{}, s...), marker), a)
	}
}

func TestDirectOperators_Laziness(t *testing.T) {
	t.Run("nothing runs at construction time", func(t *testing.T) {
		calls := 0
		count := func(a int) int { calls++; return a }
		countK := func(a int) State[[]int, int] { calls++; return Of[[]int](a) }
		ma := func(s []int) Pair[[]int, int] { calls++; return pair.MakePair(s, 1) }
		acc := func(s []int) Pair[[]int, directAcc] { calls++; return pair.MakePair(s, directAcc{}) }
		setX := func(x int) func(directAcc) directAcc {
			return func(a directAcc) directAcc { calls++; a.X = x; return a }
		}

		_ = MonadMap(ma, count)
		_ = Map[[]int](count)(ma)
		_ = MonadChainFirst(ma, countK)
		_ = ChainFirst[[]int](countK)(ma)
		_ = Bind(setX, func(directAcc) State[[]int, int] { calls++; return Of[[]int](1) })(acc)
		_ = Let[[]int](setX, func(directAcc) int { calls++; return 1 })(acc)
		_ = ApS(setX, ma)(acc)

		assert.Equal(t, 0, calls)
	})
}

func TestDirectOperators_EvaluationOrder(t *testing.T) {
	t.Run("MonadChainFirst runs ma first, keeps its value and the state of f", func(t *testing.T) {
		res := MonadChainFirst(push(1, 10), func(a int) State[[]int, string] {
			return push(2, "ignored")
		})([]int{0})
		assert.Equal(t, pair.MakePair([]int{0, 1, 2}, 10), res)
	})

	t.Run("ChainFirst passes the value of ma to f", func(t *testing.T) {
		var seen int
		res := F.Pipe1(push(1, 10), ChainFirst[[]int](func(a int) State[[]int, int] {
			seen = a
			return push(2, a*2)
		}))([]int{})
		assert.Equal(t, 10, seen)
		assert.Equal(t, pair.MakePair([]int{1, 2}, 10), res)
	})

	t.Run("Map keeps the state", func(t *testing.T) {
		res := Map[[]int](func(a int) int { return a + 1 })(push(1, 10))([]int{0})
		assert.Equal(t, pair.MakePair([]int{0, 1}, 11), res)
	})

	t.Run("Bind threads the state through ma then f", func(t *testing.T) {
		setX := func(x int) func(directAcc) directAcc {
			return func(a directAcc) directAcc { a.X = x; return a }
		}
		res := F.Pipe1(push(1, directAcc{Y: 3}), Bind(setX, func(a directAcc) State[[]int, int] {
			return push(2, a.Y+1)
		}))([]int{0})
		assert.Equal(t, pair.MakePair([]int{0, 1, 2}, directAcc{X: 4, Y: 3}), res)
	})

	t.Run("Let keeps the state and sees the accumulator", func(t *testing.T) {
		setY := func(y int) func(directAcc) directAcc {
			return func(a directAcc) directAcc { a.Y = y; return a }
		}
		res := F.Pipe1(push(1, directAcc{X: 5}), Let[[]int](setY, func(a directAcc) int { return a.X * 2 }))([]int{})
		assert.Equal(t, pair.MakePair([]int{1}, directAcc{X: 5, Y: 10}), res)
	})

	t.Run("ApS runs ma first, then fa on the resulting state", func(t *testing.T) {
		setX := func(x int) func(directAcc) directAcc {
			return func(a directAcc) directAcc { a.X = x; return a }
		}
		res := F.Pipe1(push(1, directAcc{Y: 2}), ApS(setX, push(2, 7)))([]int{0})
		assert.Equal(t, pair.MakePair([]int{0, 1, 2}, directAcc{X: 7, Y: 2}), res)
	})
}
