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

package parallel

import (
	"errors"
	"sync"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

// barrier returns n computations that only finish once all n have started,
// so a test using them deadlocks unless they really run concurrently.
func barrier[B any](n int, results []B) []func() B {
	var wg sync.WaitGroup
	wg.Add(n)
	fs := make([]func() B, n)
	for i := range n {
		fs[i] = func() B {
			wg.Done()
			wg.Wait()
			return results[i]
		}
	}
	return fs
}

func TestRun_Success(t *testing.T) {
	t.Run("runs both concurrently and returns both results", func(t *testing.T) {
		fs := barrier(2, []int{1, 2})
		a, b := Run(fs[0], fs[1])
		assert.Equal(t, 1, a)
		assert.Equal(t, 2, b)
	})
}

func TestSequence_Success(t *testing.T) {
	t.Run("runs all concurrently and keeps the order", func(t *testing.T) {
		assert.Equal(t, []int{1, 2, 3}, Sequence(barrier(3, []int{1, 2, 3})))
	})
}

func TestSequence_EdgeCases(t *testing.T) {
	t.Run("empty input yields nil", func(t *testing.T) {
		assert.Nil(t, Sequence[int](nil))
		assert.Nil(t, Sequence([]func() int{}))
	})
}

func TestSequenceEither_Success(t *testing.T) {
	t.Run("collects all Rights in order", func(t *testing.T) {
		fs := barrier(3, []either.Either[error, int]{either.Right[error](1), either.Right[error](2), either.Right[error](3)})
		assert.Equal(t, either.Right[error]([]int{1, 2, 3}), SequenceEither(fs))
	})
}

func TestSequenceEither_Failure(t *testing.T) {
	t.Run("leftmost Left wins and all computations run", func(t *testing.T) {
		e1, e2 := errors.New("e1"), errors.New("e2")
		fs := barrier(4, []either.Either[error, int]{either.Right[error](1), either.Left[int](e1), either.Right[error](3), either.Left[int](e2)})
		assert.Equal(t, either.Left[[]int](e1), SequenceEither(fs))
	})
}

func TestSequenceEither_EdgeCases(t *testing.T) {
	t.Run("empty input yields a nil Right", func(t *testing.T) {
		assert.Equal(t, either.Right[error, []int](nil), SequenceEither[error, int](nil))
	})
}

func TestSequenceOption_Success(t *testing.T) {
	t.Run("collects all values in order", func(t *testing.T) {
		fs := barrier(2, []option.Option[int]{option.Some(1), option.Some(2)})
		assert.Equal(t, option.Some([]int{1, 2}), SequenceOption(fs))
	})
}

func TestSequenceOption_Failure(t *testing.T) {
	t.Run("any None yields None and all computations run", func(t *testing.T) {
		fs := barrier(3, []option.Option[int]{option.Some(1), option.None[int](), option.Some(3)})
		assert.Equal(t, option.None[[]int](), SequenceOption(fs))
	})
}

func TestSequenceOption_EdgeCases(t *testing.T) {
	t.Run("empty input yields a nil Some", func(t *testing.T) {
		assert.Equal(t, option.Some[[]int](nil), SequenceOption[int](nil))
	})
}
