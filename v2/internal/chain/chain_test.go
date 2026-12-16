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

package chain_test

import (
	"strconv"
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/chain"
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

func setX(x int) state {
	return state{x: x}
}

func getY(s state) O.Option[string] {
	return O.Some(strconv.Itoa(s.x))
}

func noneY(state) O.Option[string] {
	return O.None[string]()
}

func itoaOpt(i int) O.Option[string] {
	return O.Some(strconv.Itoa(i))
}

func dup(i int) []int {
	return []int{i, i * 10}
}

func TestChain_Success(t *testing.T) {
	assert.Equal(t, O.Some("1"), chain.MonadChain[int, string](O.MonadChain[int, string], O.Some(1), itoaOpt))
	assert.Equal(t, O.Some("1"), chain.Chain[int, string](O.Chain[int, string], itoaOpt)(O.Some(1)))
	assert.Equal(t, []int{1, 10, 2, 20}, chain.Chain[int, int](A.Chain[int, int], dup)([]int{1, 2}))
}

func TestChainFirst_Success(t *testing.T) {
	t.Run("keeps the original value for option", func(t *testing.T) {
		assert.Equal(t, O.Some(1), chain.MonadChainFirst(O.MonadChain[int, int], O.MonadMap[string, int], O.Some(1), itoaOpt))
		assert.Equal(t, O.Some(1), chain.ChainFirst(O.Chain[int, int], O.Map[string, int], itoaOpt)(O.Some(1)))
	})

	t.Run("keeps the original value once per produced element", func(t *testing.T) {
		assert.Equal(t, []int{1, 1, 2, 2}, chain.MonadChainFirst(A.MonadChain[int, int], A.MonadMap[int, int], []int{1, 2}, dup))
		assert.Equal(t, []int{1, 1, 2, 2}, chain.ChainFirst(A.Chain[int, int], A.Map[int, int], dup)([]int{1, 2}))
	})

	t.Run("calls f exactly once per value", func(t *testing.T) {
		calls := 0
		f := func(i int) O.Option[string] { calls++; return itoaOpt(i) }
		chain.MonadChainFirst(O.MonadChain[int, int], O.MonadMap[string, int], O.Some(1), f)
		chain.ChainFirst(O.Chain[int, int], O.Map[string, int], f)(O.Some(1))
		assert.Equal(t, 2, calls)
	})
}

func TestChainFirst_Failure(t *testing.T) {
	none := F.Constant1[int](O.None[string]())

	t.Run("fails when f fails", func(t *testing.T) {
		assert.Equal(t, O.None[int](), chain.MonadChainFirst(O.MonadChain[int, int], O.MonadMap[string, int], O.Some(1), none))
		assert.Equal(t, O.None[int](), chain.ChainFirst(O.Chain[int, int], O.Map[string, int], none)(O.Some(1)))
	})

	t.Run("does not call f on failure", func(t *testing.T) {
		calls := 0
		f := func(i int) O.Option[string] { calls++; return itoaOpt(i) }
		assert.Equal(t, O.None[int](), chain.MonadChainFirst(O.MonadChain[int, int], O.MonadMap[string, int], O.None[int](), f))
		assert.Equal(t, O.None[int](), chain.ChainFirst(O.Chain[int, int], O.Map[string, int], f)(O.None[int]()))
		assert.Equal(t, 0, calls)
	})
}

func TestChainFirst_EdgeCases(t *testing.T) {
	empty := F.Constant1[int]([]int{})
	assert.Empty(t, chain.ChainFirst(A.Chain[int, int], A.Map[int, int], empty)([]int{1, 2}))
	assert.Empty(t, chain.MonadChainFirst(A.MonadChain[int, int], A.MonadMap[int, int], []int{}, dup))
}

func TestBind_Success(t *testing.T) {
	manual := func(s state) O.Option[state] {
		return O.MonadMap(getY(s), func(y string) state { return setY(y)(s) })
	}

	t.Run("MonadBind matches manual Chain", func(t *testing.T) {
		actual := chain.MonadBind(O.MonadChain[state, state], O.MonadMap[string, state], O.Some(state{x: 1}), setY, getY)
		assert.Equal(t, O.MonadChain(O.Some(state{x: 1}), manual), actual)
		assert.Equal(t, O.Some(state{x: 1, y: "1"}), actual)
	})

	t.Run("Bind matches manual Chain", func(t *testing.T) {
		actual := chain.Bind(O.Chain[state, state], O.Map[string, state], setY, getY)(O.Some(state{x: 2}))
		assert.Equal(t, O.MonadChain(O.Some(state{x: 2}), manual), actual)
	})

	t.Run("Bind on arrays", func(t *testing.T) {
		ys := func(s state) []string { return []string{"a", strconv.Itoa(s.x)} }
		expected := []state{{1, "a"}, {1, "1"}, {2, "a"}, {2, "2"}}
		assert.Equal(t, expected, chain.Bind(A.Chain[state, state], A.Map[string, state], setY, ys)([]state{{x: 1}, {x: 2}}))
		assert.Equal(t, expected, chain.MonadBind(A.MonadChain[state, state], A.MonadMap[string, state], []state{{x: 1}, {x: 2}}, setY, ys))
	})
}

func TestBind_Failure(t *testing.T) {
	assert.Equal(t, O.None[state](), chain.MonadBind(O.MonadChain[state, state], O.MonadMap[string, state], O.Some(state{x: 1}), setY, noneY))
	assert.Equal(t, O.None[state](), chain.Bind(O.Chain[state, state], O.Map[string, state], setY, noneY)(O.Some(state{x: 1})))
	assert.Equal(t, O.None[state](), chain.Bind(O.Chain[state, state], O.Map[string, state], setY, getY)(O.None[state]()))
}

func TestBindTo_Success(t *testing.T) {
	assert.Equal(t, O.Some(state{x: 1}), chain.BindTo(O.Map[int, state], setX)(O.Some(1)))
	assert.Equal(t, O.Some(state{x: 1}), chain.MonadBindTo(O.MonadMap[int, state], O.Some(1), setX))
	assert.Equal(t, O.None[state](), chain.BindTo(O.Map[int, state], setX)(O.None[int]()))
}

func TestConversions_Success(t *testing.T) {
	m := O.Monad[int, string]()
	assert.Equal(t, O.Some("1"), chain.ToFunctor(m).Map(strconv.Itoa)(O.Some(1)))
	assert.Equal(t, O.Some("1"), chain.ToApply(m).Ap(O.Some(1))(O.Some(strconv.Itoa)))
}

func TestBind_Integration(t *testing.T) {
	assert.Equal(t, O.Some(state{x: 2, y: "2"}), F.Pipe3(
		O.Some(1),
		O.Map(utils.Double),
		chain.BindTo(O.Map[int, state], setX),
		chain.Bind(O.Chain[state, state], O.Map[string, state], setY, getY),
	))
}
