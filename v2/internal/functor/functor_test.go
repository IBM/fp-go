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

package functor_test

import (
	"strconv"
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/utils"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type state struct {
	x int
	y string
}

func setY(y string) func(state) state {
	return func(s state) state {
		s.y = y
		return s
	}
}

func getX(s state) string {
	return strconv.Itoa(s.x)
}

func TestMap_Success(t *testing.T) {
	input := []O.Option[int]{O.Some(1), O.None[int](), O.Some(3)}
	expected := []O.Option[string]{O.Some("1"), O.None[string](), O.Some("3")}

	t.Run("MonadMap maps through both functors", func(t *testing.T) {
		assert.Equal(t, expected, functor.MonadMap(A.MonadMap[O.Option[int], O.Option[string]], O.MonadMap[int, string], input, strconv.Itoa))
	})

	t.Run("Map maps through both functors", func(t *testing.T) {
		assert.Equal(t, expected, functor.Map(A.Map[O.Option[int], O.Option[string]], O.Map[int, string], strconv.Itoa)(input))
	})
}

func TestMap_EdgeCases(t *testing.T) {
	t.Run("empty outer functor", func(t *testing.T) {
		assert.Empty(t, functor.Map(A.Map[O.Option[int], O.Option[string]], O.Map[int, string], strconv.Itoa)([]O.Option[int]{}))
	})
}

func TestLet_Success(t *testing.T) {
	manual := func(s state) state { return setY(getX(s))(s) }

	t.Run("MonadLet matches manual Map", func(t *testing.T) {
		assert.Equal(t, O.MonadMap(O.Some(state{x: 1}), manual), functor.MonadLet(O.MonadMap[state, state], O.Some(state{x: 1}), setY, getX))
		assert.Equal(t, O.Some(state{x: 1, y: "1"}), functor.MonadLet(O.MonadMap[state, state], O.Some(state{x: 1}), setY, getX))
	})

	t.Run("Let matches manual Map", func(t *testing.T) {
		assert.Equal(t, O.MonadMap(O.Some(state{x: 2}), manual), functor.Let(O.Map[state, state], setY, getX)(O.Some(state{x: 2})))
	})

	t.Run("Let applies to every element", func(t *testing.T) {
		assert.Equal(t, []state{{1, "1"}, {2, "2"}}, functor.Let(A.Map[state, state], setY, getX)([]state{{x: 1}, {x: 2}}))
	})

	t.Run("LetTo sets constant", func(t *testing.T) {
		assert.Equal(t, O.Some(state{x: 1, y: "c"}), functor.LetTo(O.Map[state, state], setY, "c")(O.Some(state{x: 1})))
	})
}

func TestLet_Failure(t *testing.T) {
	calls := 0
	count := func(s state) string { calls++; return getX(s) }

	assert.Equal(t, O.None[state](), functor.MonadLet(O.MonadMap[state, state], O.None[state](), setY, count))
	assert.Equal(t, O.None[state](), functor.Let(O.Map[state, state], setY, count)(O.None[state]()))
	assert.Equal(t, O.None[state](), functor.LetTo(O.Map[state, state], setY, "c")(O.None[state]()))
	assert.Equal(t, 0, calls)
}

func TestFlap_Success(t *testing.T) {
	fns := []func(int) int{utils.Inc, utils.Double, utils.Triple}

	t.Run("Flap equals Ap of Of", func(t *testing.T) {
		assert.Equal(t, A.Ap[int](A.Of(3))(fns), functor.Flap[func(int) int](A.Map[func(int) int, int], 3)(fns))
		assert.Equal(t, []int{4, 6, 9}, functor.Flap[func(int) int](A.Map[func(int) int, int], 3)(fns))
	})

	t.Run("MonadFlap equals Ap of Of", func(t *testing.T) {
		assert.Equal(t, A.MonadAp(fns, A.Of(3)), functor.MonadFlap[func(int) int](A.MonadMap[func(int) int, int], fns, 3))
	})

	t.Run("Flap on option", func(t *testing.T) {
		assert.Equal(t, O.Some("5"), functor.Flap[func(int) string](O.Map[func(int) string, string], 5)(O.Some(strconv.Itoa)))
		assert.Equal(t, O.None[string](), functor.MonadFlap[func(int) string](O.MonadMap[func(int) string, string], O.None[func(int) string](), 5))
	})
}

func TestFlap_Integration(t *testing.T) {
	assert.Equal(t, []string{"4", "6"}, F.Pipe2(
		[]func(int) int{utils.Inc, utils.Double},
		functor.Flap[func(int) int](A.Map[func(int) int, int], 3),
		A.Map(strconv.Itoa),
	))
}
