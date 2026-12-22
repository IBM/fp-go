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

package effect

import (
	"context"
	"errors"
	"strconv"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

// These tests pin two documented deviations from effect-ts (see "Traversal" and
// "Errors and Cancellation" in the package documentation).

// recordingStep records its input and fails for the input 2.
func recordingStep(l *opsLog) Kleisli[int, int, int] {
	return func(n int) Effect[int, int] {
		return FromIOResult[int](func() Result[int] {
			l.add(strconv.Itoa(n))
			if n == 2 {
				return result.Left[int](errOps)
			}
			return result.Of(n)
		})
	}
}

func TestSequentialVariants_DoNotStopAtTheFirstFailure(t *testing.T) {
	t.Run("TraverseArraySeq", func(t *testing.T) {
		l := &opsLog{}
		assert.Equal(t, result.Left[[]int](errOps), runOps(t, TraverseArraySeq(recordingStep(l))([]int{1, 2, 3})))
		assert.Equal(t, []string{"1", "2", "3"}, l.Items())
	})
	t.Run("SequenceArraySeq", func(t *testing.T) {
		l := &opsLog{}
		step := recordingStep(l)
		assert.Equal(t, result.Left[[]int](errOps), runOps(t, SequenceArraySeq([]Effect[int, int]{step(1), step(2), step(3)})))
		assert.Equal(t, []string{"1", "2", "3"}, l.Items())
	})
	t.Run("TraverseRecordSeq", func(t *testing.T) {
		l := &opsLog{}
		res := runOps(t, TraverseRecordSeq[string](recordingStep(l))(map[string]int{"a": 1, "b": 2, "c": 3}))
		assert.Equal(t, result.Left[map[string]int](errOps), res)
		assert.ElementsMatch(t, []string{"1", "2", "3"}, l.Items())
	})
	t.Run("SequenceRecordSeq", func(t *testing.T) {
		l := &opsLog{}
		step := recordingStep(l)
		res := runOps(t, SequenceRecordSeq(map[string]Effect[int, int]{"a": step(1), "b": step(2), "c": step(3)}))
		assert.Equal(t, result.Left[map[string]int](errOps), res)
		assert.ElementsMatch(t, []string{"1", "2", "3"}, l.Items())
	})
	t.Run("ApSeq and MonadApSeq run fa after a failed function effect", func(t *testing.T) {
		l := &opsLog{}
		fa := recordingStep(l)(1)
		assert.Equal(t, result.Left[int](errOps), runOps(t, MonadApSeq(Fail[int, func(int) int](errOps), fa)))
		assert.Equal(t, result.Left[int](errOps), runOps(t, F.Pipe1(Fail[int, func(int) int](errOps), ApSeq[int](fa))))
		assert.Equal(t, []string{"1", "1"}, l.Items())
	})
	t.Run("the first error wins", func(t *testing.T) {
		first, second := errors.New("first"), errors.New("second")
		effs := []Effect[int, int]{Of[int](1), Fail[int, int](first), Fail[int, int](second)}
		assert.Equal(t, result.Left[[]int](first), runOps(t, SequenceArraySeq(effs)))
	})
}

func TestErrorHandlers_SeeCancellations(t *testing.T) {
	// cancelled fails with the cancellation cause of its context.
	cancelled := FromThunk[int](func(ctx context.Context) IOResult[int] {
		return func() Result[int] { return result.Left[int](context.Cause(ctx)) }
	})
	recovered := Of[int](1)
	handlers := map[string]Operator[int, int, int]{
		"ChainLeft": ChainLeft(F.Constant1[error](recovered)),
		"OrElse":    OrElse(F.Constant1[error](recovered)),
		"ChainLeftI": ChainLeftI(func(error) func(context.Context, int) (int, error) {
			return func(context.Context, int) (int, error) { return 1, nil }
		}),
		"GetOrElse": GetOrElse[int](F.Constant1[error](1)),
		"Fold":      Fold(F.Constant1[error](recovered), Of[int, int]),
		"Alt":       Alt(lazy.Of(recovered)),
		"CatchIs":   CatchIs[int, int](context.Canceled, F.Constant1[error](recovered)),
		"CatchAs":   CatchAs(F.Constant1[error](recovered)),
	}

	for name, handler := range handlers {
		t.Run(name+" turns a cancellation into a success", func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			assert.Equal(t, result.Of(1), handler(cancelled)(0)(ctx)())
		})
	}

	t.Run("the handler receives the cancellation cause", func(t *testing.T) {
		cause := errors.New("shutdown")
		ctx, cancel := context.WithCancelCause(t.Context())
		cancel(cause)

		var seen error
		res := F.Pipe1(cancelled, ChainLeft(func(err error) Effect[int, int] { seen = err; return recovered }))(0)(ctx)()
		assert.Equal(t, result.Of(1), res)
		assert.Equal(t, cause, seen)
	})

	t.Run("a recovery that checks the context fails again", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		assert.Equal(t, result.Left[int](context.Canceled), F.Pipe1(cancelled, ChainLeft(F.Constant1[error](cancelled)))(0)(ctx)())
	})

	t.Run("a later Chain reports the cancellation again", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		eff := F.Pipe2(cancelled, ChainLeft(F.Constant1[error](recovered)), Chain(F.Flow2(N.Add(1), Of[int, int])))
		assert.Equal(t, result.Left[int](context.Canceled), eff(0)(ctx)())
	})

	t.Run("rethrowing in the handler lets the cancellation through", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		rethrow := func(err error) Effect[int, int] {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return Fail[int, int](err)
			}
			return recovered
		}
		assert.Equal(t, result.Left[int](context.Canceled), F.Pipe1(cancelled, ChainLeft(rethrow))(0)(ctx)())
		assert.Equal(t, result.Of(1), F.Pipe1(Fail[int, int](errOps), ChainLeft(rethrow))(0)(t.Context())())
	})

	t.Run("CatchIs with another target lets the cancellation through", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		eff := F.Pipe1(cancelled, CatchIs[int, int](errOps, F.Constant1[error](recovered)))
		assert.Equal(t, result.Left[int](context.Canceled), eff(0)(ctx)())
	})
}
