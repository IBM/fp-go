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

package ioeither_test

// Tests for the operations that are written as direct closures for
// allocation reasons: they must keep laziness, evaluation order and
// short-circuiting of the point-free versions.

import (
	"testing"
	"time"

	E "github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/internal/utils"
	. "github.com/IBM/fp-go/v2/ioeither"
	"github.com/stretchr/testify/assert"
)

func TestDirect_ShortCircuit_Failure(t *testing.T) {
	t.Run("Map does not call f on Left", func(t *testing.T) {
		var r recorder
		f := func(n int) int { r.add("f"); return n }
		assert.Equal(t, E.Left[int](errA), Map[error](f)(left[int](&r, "la", errA))())
		assert.Equal(t, E.Left[int](errA), MonadMap(left[int](&r, "la", errA), f)())
		assert.Equal(t, []string{"la", "la"}, r.entries())
	})

	t.Run("ChainFirst does not call f on Left", func(t *testing.T) {
		var r recorder
		k := func(n int) IOEither[error, string] { r.add("k"); return right(&r, "k-io", "x") }
		assert.Equal(t, E.Left[int](errA), ChainFirst(k)(left[int](&r, "la", errA))())
		assert.Equal(t, E.Left[int](errA), MonadChainFirst(left[int](&r, "la", errA), k)())
		assert.Equal(t, []string{"la", "la"}, r.entries())
	})

	t.Run("Fold and GetOrElse run only the matching handler", func(t *testing.T) {
		var r recorder
		onLeft := func(e error) IO[int] { r.add("onLeft"); return effect(&r, "onLeft-io", 0) }
		onRight := func(n int) IO[int] { r.add("onRight"); return effect(&r, "onRight-io", n) }
		assert.Equal(t, 1, Fold(onLeft, onRight)(right(&r, "ra", 1))())
		assert.Equal(t, []string{"ra", "onRight", "onRight-io"}, r.entries())

		var r2 recorder
		onLeft2 := func(e error) IO[int] { r2.add("onLeft"); return effect(&r2, "onLeft-io", 0) }
		assert.Equal(t, 0, GetOrElse(onLeft2)(left[int](&r2, "la", errA))())
		assert.Equal(t, 1, GetOrElse(onLeft2)(right(&r2, "ra", 1))())
		assert.Equal(t, []string{"la", "onLeft", "onLeft-io", "ra"}, r2.entries())
	})

	t.Run("ChainLeft on Left reports the error of the recovery", func(t *testing.T) {
		assert.Equal(t, E.Left[int](errB), ChainLeft(func(error) IOEither[error, int] { return Left[int](errB) })(Left[int](errA))())
	})
}

func TestDirect_Alt_EdgeCases(t *testing.T) {
	t.Run("MonadAlt does not evaluate the alternative on Right", func(t *testing.T) {
		var r recorder
		second := func() IOEither[error, int] { r.add("second"); return right(&r, "second-io", 2) }
		assert.Equal(t, E.Right[error](1), MonadAlt(right(&r, "first", 1), second)())
		assert.Equal(t, []string{"first"}, r.entries())
	})

	t.Run("MonadAlt evaluates the alternative at run time on Left", func(t *testing.T) {
		var r recorder
		second := func() IOEither[error, int] { r.add("second"); return right(&r, "second-io", 2) }
		m := MonadAlt(left[int](&r, "first", errA), second)
		assert.Empty(t, r.entries())
		assert.Equal(t, E.Right[error](2), m())
		assert.Equal(t, []string{"first", "second", "second-io"}, r.entries())
	})
}

func TestDirect_Delay_Success(t *testing.T) {
	t.Run("Delay and After do not run the IO at construction", func(t *testing.T) {
		var r recorder
		d := Delay[error, int](time.Millisecond)(right(&r, "fa", 1))
		a := After[error, int](time.Now().Add(time.Millisecond))(right(&r, "fb", 2))
		assert.Empty(t, r.entries())
		assert.Equal(t, E.Right[error](1), d())
		assert.Equal(t, E.Right[error](2), a())
		assert.Equal(t, []string{"fa", "fb"}, r.entries())
	})

	t.Run("Delay waits at least the given duration", func(t *testing.T) {
		start := time.Now()
		assert.Equal(t, E.Right[error](2), Delay[error, int](5*time.Millisecond)(Map[error](utils.Double)(Of[error](1)))())
		assert.GreaterOrEqual(t, time.Since(start), 5*time.Millisecond)
	})

	t.Run("After waits until the timestamp", func(t *testing.T) {
		ts := time.Now().Add(5 * time.Millisecond)
		assert.Equal(t, E.Right[error](1), After[error, int](ts)(Of[error](1))())
		assert.False(t, time.Now().Before(ts))
	})
}
