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

package apply_test

import (
	"strconv"
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/apply"
	"github.com/IBM/fp-go/v2/internal/utils"
	O "github.com/IBM/fp-go/v2/option"
	T "github.com/IBM/fp-go/v2/tuple"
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

type (
	optInt    = O.Option[int]
	optStr    = O.Option[string]
	optIntStr = O.Option[func(int) string]
)

func TestAp_Success(t *testing.T) {
	fab := []optIntStr{O.Some(strconv.Itoa), O.None[func(int) string]()}
	fa := []optInt{O.Some(1), O.None[int](), O.Some(3)}
	expected := []optStr{O.Some("1"), O.None[string](), O.Some("3"), O.None[string](), O.None[string](), O.None[string]()}

	t.Run("MonadAp composes array and option", func(t *testing.T) {
		assert.Equal(t, expected, apply.MonadAp(
			A.MonadAp[optStr, optInt],
			A.MonadMap[optIntStr, func(optInt) optStr],
			O.MonadAp[string, int],
			fab, fa))
	})

	t.Run("Ap composes array and option", func(t *testing.T) {
		assert.Equal(t, expected, apply.Ap(
			A.Ap[optStr, optInt],
			A.Map[optIntStr, func(optInt) optStr],
			O.Ap[string, int],
			fa)(fab))
	})
}

func TestApFirst_Success(t *testing.T) {
	t.Run("keeps the first value for option", func(t *testing.T) {
		assert.Equal(t, O.Some(1), apply.MonadApFirst(O.MonadAp[int, string], O.MonadMap[int, func(string) int], O.Some(1), O.Some("a")))
		assert.Equal(t, O.Some(1), apply.ApFirst(O.Ap[int, string], O.Map[int, func(string) int], O.Some("a"))(O.Some(1)))
	})

	t.Run("keeps the first values for arrays in cartesian order", func(t *testing.T) {
		expected := []int{1, 1, 1, 2, 2, 2}
		assert.Equal(t, expected, apply.MonadApFirst(A.MonadAp[int, string], A.MonadMap[int, func(string) int], []int{1, 2}, []string{"a", "b", "c"}))
		assert.Equal(t, expected, apply.ApFirst(A.Ap[int, string], A.Map[int, func(string) int], []string{"a", "b", "c"})([]int{1, 2}))
	})
}

func TestApFirst_Failure(t *testing.T) {
	assert.Equal(t, O.None[int](), apply.MonadApFirst(O.MonadAp[int, string], O.MonadMap[int, func(string) int], O.Some(1), O.None[string]()))
	assert.Equal(t, O.None[int](), apply.ApFirst(O.Ap[int, string], O.Map[int, func(string) int], O.Some("a"))(O.None[int]()))
}

func TestApSecond_Success(t *testing.T) {
	t.Run("keeps the second value for option", func(t *testing.T) {
		assert.Equal(t, O.Some("a"), apply.MonadApSecond(O.MonadAp[string, string], O.MonadMap[int, func(string) string], O.Some(1), O.Some("a")))
		assert.Equal(t, O.Some("a"), apply.ApSecond(O.Ap[string, string], O.Map[int, func(string) string], O.Some("a"))(O.Some(1)))
	})

	t.Run("keeps the second values for arrays in cartesian order", func(t *testing.T) {
		expected := []string{"a", "b", "c", "a", "b", "c"}
		assert.Equal(t, expected, apply.MonadApSecond(A.MonadAp[string, string], A.MonadMap[int, func(string) string], []int{1, 2}, []string{"a", "b", "c"}))
		assert.Equal(t, expected, apply.ApSecond(A.Ap[string, string], A.Map[int, func(string) string], []string{"a", "b", "c"})([]int{1, 2}))
	})
}

func TestApSecond_Failure(t *testing.T) {
	assert.Equal(t, O.None[string](), apply.MonadApSecond(O.MonadAp[string, string], O.MonadMap[int, func(string) string], O.None[int](), O.Some("a")))
	assert.Equal(t, O.None[string](), apply.ApSecond(O.Ap[string, string], O.Map[int, func(string) string], O.None[string]())(O.Some(1)))
}

func TestApS_Success(t *testing.T) {
	manual := func(s O.Option[state], y optStr) O.Option[state] {
		return O.MonadAp(O.MonadMap(s, func(s state) func(string) state {
			return func(y string) state { return setY(y)(s) }
		}), y)
	}

	t.Run("MonadApS matches manual Ap", func(t *testing.T) {
		actual := apply.MonadApS(O.MonadAp[state, string], O.MonadMap[state, func(string) state], O.Some(state{x: 1}), setY, O.Some("a"))
		assert.Equal(t, manual(O.Some(state{x: 1}), O.Some("a")), actual)
		assert.Equal(t, O.Some(state{x: 1, y: "a"}), actual)
	})

	t.Run("ApS matches manual Ap", func(t *testing.T) {
		actual := apply.ApS(O.Ap[state, string], O.Map[state, func(string) state], setY, O.Some("b"))(O.Some(state{x: 2}))
		assert.Equal(t, manual(O.Some(state{x: 2}), O.Some("b")), actual)
	})
}

func TestApS_Failure(t *testing.T) {
	assert.Equal(t, O.None[state](), apply.MonadApS(O.MonadAp[state, string], O.MonadMap[state, func(string) state], O.None[state](), setY, O.Some("a")))
	assert.Equal(t, O.None[state](), apply.ApS(O.Ap[state, string], O.Map[state, func(string) state], setY, O.None[string]())(O.Some(state{x: 1})))
}

func TestToFunctor_Success(t *testing.T) {
	assert.Equal(t, O.Some("1"), apply.ToFunctor(O.Monad[int, string]()).Map(strconv.Itoa)(O.Some(1)))
}

func TestSequenceT2_Success(t *testing.T) {
	t.Run("SequenceT2 combines values", func(t *testing.T) {
		assert.Equal(t, O.Some(T.MakeTuple2(1, "a")), apply.SequenceT2(
			O.Map[int, func(string) T.Tuple2[int, string]],
			O.Ap[T.Tuple2[int, string], string],
			O.Some(1), O.Some("a")))
	})

	t.Run("TraverseTuple2 maps then combines values", func(t *testing.T) {
		assert.Equal(t, O.Some(T.MakeTuple2(2, "1")), apply.TraverseTuple2(
			O.Map[int, func(string) T.Tuple2[int, string]],
			O.Ap[T.Tuple2[int, string], string],
			F.Flow2(utils.Double, O.Of[int]),
			F.Flow2(strconv.Itoa, O.Of[string]),
			T.MakeTuple2(1, 1)))
	})
}
