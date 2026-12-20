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

package stateio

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

// directPush appends a marker to the state (a []int log) and to the effect log when the IO runs.
func directPush[A any](effects *[]int, marker int, a A) StateIO[[]int, A] {
	return func(s []int) IO[Pair[[]int, A]] {
		return func() Pair[[]int, A] {
			*effects = append(*effects, marker)
			return pair.MakePair(append(append([]int{}, s...), marker), a)
		}
	}
}

func TestDirectOperators_Laziness(t *testing.T) {
	t.Run("nothing runs before the IO is executed", func(t *testing.T) {
		var effects []int
		calls := 0
		setX := func(x int) func(directAcc) directAcc {
			return func(a directAcc) directAcc { calls++; a.X = x; return a }
		}
		acc := directPush(&effects, 0, directAcc{})
		ma := directPush(&effects, 1, 1)

		ios := []IO[Pair[[]int, int]]{
			Of[[]int](1)([]int{}),
			MonadMap(ma, func(a int) int { calls++; return a })([]int{}),
			Map[[]int](func(a int) int { calls++; return a })(ma)([]int{}),
			MonadChain(ma, func(a int) StateIO[[]int, int] { calls++; return Of[[]int](a) })([]int{}),
			Chain(func(a int) StateIO[[]int, int] { calls++; return Of[[]int](a) })(ma)([]int{}),
			MonadAp(directPush(&effects, 2, func(a int) int { calls++; return a }), ma)([]int{}),
			Ap[int](ma)(directPush(&effects, 2, func(a int) int { calls++; return a }))([]int{}),
		}
		accs := []IO[Pair[[]int, directAcc]]{
			Bind(setX, func(directAcc) StateIO[[]int, int] { calls++; return Of[[]int](1) })(acc)([]int{}),
			ApS(setX, ma)(acc)([]int{}),
		}

		assert.Len(t, ios, 7)
		assert.Len(t, accs, 2)
		assert.Equal(t, 0, calls)
		assert.Empty(t, effects)
	})
}

func TestDirectOperators_EvaluationOrder(t *testing.T) {
	t.Run("Chain threads the state from fa to f", func(t *testing.T) {
		var effects []int
		res := F.Pipe1(directPush(&effects, 1, 10), Chain(func(a int) StateIO[[]int, int] {
			return directPush(&effects, 2, a+1)
		}))([]int{0})()
		assert.Equal(t, pair.MakePair([]int{0, 1, 2}, 11), res)
		assert.Equal(t, []int{1, 2}, effects)
	})

	t.Run("Map keeps the state", func(t *testing.T) {
		var effects []int
		res := Map[[]int](func(a int) int { return a * 2 })(directPush(&effects, 1, 21))([]int{0})()
		assert.Equal(t, pair.MakePair([]int{0, 1}, 42), res)
	})

	t.Run("Ap runs the function computation first", func(t *testing.T) {
		var effects []int
		fab := directPush(&effects, 1, func(a int) int { return a * 2 })
		res := F.Pipe1(fab, Ap[int](directPush(&effects, 2, 21)))([]int{0})()
		assert.Equal(t, pair.MakePair([]int{0, 1, 2}, 42), res)
		assert.Equal(t, []int{1, 2}, effects)
		effects = nil
		assert.Equal(t, res, MonadAp(fab, directPush(&effects, 2, 21))([]int{0})())
		assert.Equal(t, []int{1, 2}, effects)
	})

	t.Run("Bind runs ma, then f with the accumulator", func(t *testing.T) {
		var effects []int
		setX := func(x int) func(directAcc) directAcc {
			return func(a directAcc) directAcc { a.X = x; return a }
		}
		res := F.Pipe1(directPush(&effects, 1, directAcc{Y: 3}), Bind(setX, func(a directAcc) StateIO[[]int, int] {
			return directPush(&effects, 2, a.Y+1)
		}))([]int{0})()
		assert.Equal(t, pair.MakePair([]int{0, 1, 2}, directAcc{X: 4, Y: 3}), res)
		assert.Equal(t, []int{1, 2}, effects)
	})

	t.Run("ApS runs ma, then fa on the resulting state", func(t *testing.T) {
		var effects []int
		setX := func(x int) func(directAcc) directAcc {
			return func(a directAcc) directAcc { a.X = x; return a }
		}
		res := F.Pipe1(directPush(&effects, 1, directAcc{Y: 2}), ApS(setX, directPush(&effects, 2, 7)))([]int{0})()
		assert.Equal(t, pair.MakePair([]int{0, 1, 2}, directAcc{X: 7, Y: 2}), res)
		assert.Equal(t, []int{1, 2}, effects)
	})
}
