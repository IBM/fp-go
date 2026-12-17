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

package iooption_test

import (
	"context"
	"strconv"
	"sync/atomic"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	IOO "github.com/IBM/fp-go/v2/iooption"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/optics/lens"
	"github.com/IBM/fp-go/v2/optics/prism"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/tuple"
	"github.com/stretchr/testify/assert"
)

type bindState struct {
	X int
	Y int
}

var (
	xLens = lens.MakeLens(
		func(s bindState) int { return s.X },
		func(s bindState, x int) bindState { s.X = x; return s },
	)
	setX = func(x int) func(bindState) bindState {
		return func(s bindState) bindState { s.X = x; return s }
	}
	setY = func(y int) func(bindState) bindState {
		return func(s bindState) bindState { s.Y = y; return s }
	}
)

func TestDoNotation_Success(t *testing.T) {
	t.Run("Let and LetTo attach pure values", func(t *testing.T) {
		res := F.Pipe2(
			IOO.Do(bindState{}),
			IOO.LetTo(setX, 2),
			IOO.Let(setY, func(s bindState) int { return s.X * 10 }),
		)
		assert.Equal(t, O.Some(bindState{X: 2, Y: 20}), res())
	})

	t.Run("BindTo and BindToP initialise the state", func(t *testing.T) {
		assert.Equal(t, O.Some(bindState{X: 3}), F.Pipe1(IOO.Of(3), IOO.BindTo(func(x int) bindState { return bindState{X: x} }))())

		p := prism.MakePrism(
			func(s bindState) O.Option[int] { return O.Some(s.X) },
			func(x int) bindState { return bindState{X: x} },
		)
		assert.Equal(t, O.Some(bindState{X: 4}), F.Pipe1(IOO.Of(4), IOO.BindToP(p))())
	})

	t.Run("lens variants update the focused field", func(t *testing.T) {
		res := F.Pipe4(
			IOO.Do(bindState{X: 1}),
			IOO.LetL(xLens, N.Mul(5)),
			IOO.BindL(xLens, F.Flow2(N.Add(1), IOO.Of[int])),
			IOO.ApSL(xLens, IOO.Of(7)),
			IOO.LetToL(xLens, 9),
		)
		assert.Equal(t, O.Some(bindState{X: 9}), res())
	})
}

func TestDoNotation_Failure(t *testing.T) {
	t.Run("None short-circuits Let, BindL and LetL", func(t *testing.T) {
		var calls atomic.Int32
		count := func(x int) int { calls.Add(1); return x }

		res := F.Pipe3(
			IOO.None[bindState](),
			IOO.Let(setY, func(s bindState) int { return count(s.X) }),
			IOO.LetL(xLens, count),
			IOO.BindL(xLens, F.Flow2(count, IOO.Of[int])),
		)
		assert.Equal(t, O.None[bindState](), res())
		assert.Equal(t, int32(0), calls.Load())
	})

	t.Run("ApSL with None yields None", func(t *testing.T) {
		res := F.Pipe1(IOO.Do(bindState{}), IOO.ApSL(xLens, IOO.None[int]()))
		assert.Equal(t, O.None[bindState](), res())
	})
}

func TestDoNotation_EdgeCases(t *testing.T) {
	t.Run("nothing runs at construction time", func(t *testing.T) {
		var calls atomic.Int32
		res := F.Pipe1(
			IOO.Do(bindState{}),
			IOO.Let(setX, func(bindState) int { calls.Add(1); return 1 }),
		)
		assert.Equal(t, int32(0), calls.Load())
		assert.Equal(t, O.Some(bindState{X: 1}), res())
		assert.Equal(t, int32(1), calls.Load())
	})
}

func TestFromStrictEquals_Success(t *testing.T) {
	eq := IOO.FromStrictEquals[int]()
	assert.True(t, eq.Equals(IOO.Of(1), IOO.Of(1)))
	assert.False(t, eq.Equals(IOO.Of(1), IOO.Of(2)))
	assert.False(t, eq.Equals(IOO.Of(1), IOO.None[int]()))
	assert.True(t, eq.Equals(IOO.None[int](), IOO.None[int]()))
}

func TestWithLock_Success(t *testing.T) {
	var locked, unlocked atomic.Int32
	lock := func() context.CancelFunc {
		locked.Add(1)
		return func() { unlocked.Add(1) }
	}

	res := IOO.WithLock[error, int](lock)(IOO.Of(42))
	assert.Equal(t, int32(0), locked.Load())
	assert.Equal(t, O.Some(42), res())
	assert.Equal(t, int32(1), locked.Load())
	assert.Equal(t, int32(1), unlocked.Load())
}

func TestSequenceT2_Success(t *testing.T) {
	expected := O.Some(tuple.MakeTuple2(1, "a"))
	assert.Equal(t, expected, IOO.SequenceT2(IOO.Of(1), IOO.Of("a"))())
	assert.Equal(t, expected, IOO.SequenceSeqT2(IOO.Of(1), IOO.Of("a"))())
	assert.Equal(t, expected, IOO.SequenceParT2(IOO.Of(1), IOO.Of("a"))())

	in := tuple.MakeTuple2(IOO.Of(1), IOO.Of("a"))
	assert.Equal(t, expected, IOO.SequenceTuple2(in)())
	assert.Equal(t, expected, IOO.SequenceSeqTuple2(in)())
	assert.Equal(t, expected, IOO.SequenceParTuple2(in)())
}

func TestSequenceT2_Failure(t *testing.T) {
	expected := O.None[tuple.Tuple2[int, string]]()
	assert.Equal(t, expected, IOO.SequenceT2(IOO.None[int](), IOO.Of("a"))())
	assert.Equal(t, expected, IOO.SequenceSeqT2(IOO.Of(1), IOO.None[string]())())
	assert.Equal(t, expected, IOO.SequenceParT2(IOO.None[int](), IOO.None[string]())())
}

func TestTraverseTuple2_Success(t *testing.T) {
	f1 := F.Flow2(N.Add(1), IOO.Of[int])
	f2 := F.Flow2(strconv.Itoa, IOO.Of[string])
	in := tuple.MakeTuple2(1, 2)
	expected := O.Some(tuple.MakeTuple2(2, "2"))

	assert.Equal(t, expected, IOO.TraverseTuple2(f1, f2)(in)())
	assert.Equal(t, expected, IOO.TraverseSeqTuple2(f1, f2)(in)())
	assert.Equal(t, expected, IOO.TraverseParTuple2(f1, f2)(in)())
}

func TestSequenceT3_Success(t *testing.T) {
	assert.Equal(t, O.Some(tuple.MakeTuple3(1, 2, 3)), IOO.SequenceT3(IOO.Of(1), IOO.Of(2), IOO.Of(3))())
	assert.Equal(t, O.Some(tuple.MakeTuple3(1, 2, 3)), IOO.SequenceSeqT3(IOO.Of(1), IOO.Of(2), IOO.Of(3))())
	assert.Equal(t, O.Some(tuple.MakeTuple3(1, 2, 3)), IOO.SequenceParT3(IOO.Of(1), IOO.Of(2), IOO.Of(3))())
}
