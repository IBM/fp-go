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

package readerioresult

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/ioresult"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

var errInvariant = errors.New("invariant failure")

// TestLaziness_Success checks that constructing pipelines runs no effect and that
// running them executes every effect exactly once.
func TestLaziness_Success(t *testing.T) {
	var calls atomic.Int32
	eff := FromIO(func() int { calls.Add(1); return 1 })

	pipelines := map[string]ReaderIOResult[int]{
		"Map":        Map(F.Identity[int])(eff),
		"Chain":      Chain(F.Constant1[int](eff))(Of(0)),
		"ChainFirst": ChainFirst(F.Constant1[int](Of(0)))(eff),
		"ApPar":      MonadApPar(Of(F.Identity[int]), eff),
		"ApSeq":      MonadApSeq(Of(F.Identity[int]), eff),
		"Delay":      Delay[int](0)(eff),
	}
	for name, p := range pipelines {
		t.Run(name, func(t *testing.T) {
			calls.Store(0)
			io := p(t.Context())
			assert.Equal(t, int32(0), calls.Load())
			assert.Equal(t, result.Of(1), io())
			assert.Equal(t, int32(1), calls.Load())
		})
	}
}

// TestChain_Failure checks short-circuiting on errors and on a cancelled context.
func TestChain_Failure(t *testing.T) {
	var calls atomic.Int32
	next := func(int) ReaderIOResult[int] {
		return FromIO(func() int { calls.Add(1); return 1 })
	}

	assert.Equal(t, result.Left[int](errInvariant), Chain(next)(Left[int](errInvariant))(t.Context())())
	assert.Equal(t, int32(0), calls.Load())

	ctx, cancel := context.WithCancelCause(t.Context())
	cancel(errInvariant)
	assert.Equal(t, result.Left[int](errInvariant), Chain(next)(Of(0))(ctx)())
	assert.Equal(t, int32(0), calls.Load())
}

// TestMonadApPar_EdgeCases checks that a failing branch cancels the sub-context of the
// other branch with its error and that a cancelled context fails immediately.
func TestMonadApPar_EdgeCases(t *testing.T) {
	var seen atomic.Value
	fab := func(ctx context.Context) IOResult[func(int) int] {
		return func() Result[func(int) int] {
			<-ctx.Done()
			seen.Store(context.Cause(ctx))
			return result.Left[func(int) int](context.Cause(ctx))
		}
	}
	res := MonadApPar(fab, Left[int](errInvariant))(t.Context())()
	assert.True(t, result.IsLeft(res))
	assert.Equal(t, errInvariant, seen.Load())

	ctx, cancel := context.WithCancelCause(t.Context())
	cancel(errInvariant)
	assert.Equal(t, result.Left[int](errInvariant), MonadApPar(Of(F.Identity[int]), Of(1))(ctx)())
	assert.Equal(t, result.Left[int](errInvariant), MonadAp(Of(F.Identity[int]), Of(1))(ctx)())
}

// TestWithCancelCauseFunc_Success checks that the cancel function is invoked with the
// error of a failing computation only.
func TestWithCancelCauseFunc_Success(t *testing.T) {
	var got []error
	cancel := func(err error) { got = append(got, err) }

	assert.Equal(t, result.Of(1), withCancelCauseFunc(cancel, ioresult.Of(1))())
	assert.Empty(t, got)

	assert.Equal(t, result.Left[int](errInvariant), withCancelCauseFunc(cancel, ioresult.Left[int](errInvariant))())
	assert.Equal(t, []error{errInvariant}, got)
}

// TestTimer_EdgeCases checks that Timer returns a time after the delay and fails with
// the cause of a cancelled context.
func TestTimer_EdgeCases(t *testing.T) {
	before := time.Now()
	tm, err := result.Unwrap(Timer(time.Millisecond)(t.Context())())
	assert.NoError(t, err)
	assert.False(t, tm.Before(before.Add(time.Millisecond)))

	ctx, cancel := context.WithCancelCause(t.Context())
	cancel(errInvariant)
	assert.Equal(t, result.Left[time.Time](errInvariant), Timer(time.Hour)(ctx)())
}
