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

package readerreaderioresult_test

// Cancellation between applying a step to the context and running its IO:
// a step whose reader cancels the context must not have its IO run, and the
// result is the cause of the cancellation.

import (
	"context"
	"errors"
	"testing"

	RRIOR "github.com/IBM/fp-go/v2/context/readerreaderioresult"
	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

var errCancelStep = errors.New("cancelled by step")

// cancellingStep returns a computation whose reader cancels the context with
// errCancelStep when it is applied and records whether its IO ran.
func cancellingStep[A any](cancel context.CancelCauseFunc, ran *bool, a A) RRIOR.ReaderReaderIOResult[string, A] {
	return func(string) RRIOR.ReaderIOResult[context.Context, A] {
		return func(context.Context) RRIOR.IOResult[A] {
			cancel(errCancelStep)
			return func() RRIOR.Result[A] {
				*ran = true
				return either.Right[error](a)
			}
		}
	}
}

func TestCancellation_DuringStep(t *testing.T) {
	t.Run("MonadChain", func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(t.Context())
		defer cancel(nil)
		ran := false
		m := RRIOR.MonadChain(RRIOR.Of[string](1), func(a int) RRIOR.ReaderReaderIOResult[string, int] {
			return cancellingStep(cancel, &ran, a+1)
		})
		assert.Equal(t, either.Left[int](errCancelStep), m("r")(ctx)())
		assert.False(t, ran)
	})
	t.Run("MonadChainFirst", func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(t.Context())
		defer cancel(nil)
		ran := false
		m := RRIOR.MonadChainFirst(RRIOR.Of[string](1), func(a int) RRIOR.ReaderReaderIOResult[string, int] {
			return cancellingStep(cancel, &ran, a+1)
		})
		assert.Equal(t, either.Left[int](errCancelStep), m("r")(ctx)())
		assert.False(t, ran)
	})
	t.Run("Bind", func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(t.Context())
		defer cancel(nil)
		ran := false
		setter := func(t int) func(int) int { return func(s int) int { return s + t } }
		m := RRIOR.Bind(setter, func(s int) RRIOR.ReaderReaderIOResult[string, int] {
			return cancellingStep(cancel, &ran, s)
		})(RRIOR.Of[string](1))
		assert.Equal(t, either.Left[int](errCancelStep), m("r")(ctx)())
		assert.False(t, ran)
	})
	t.Run("TailRec", func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(t.Context())
		defer cancel(nil)
		ran := false
		m := RRIOR.TailRec(func(n int) RRIOR.ReaderReaderIOResult[string, tailrec.Trampoline[int, int]] {
			if n == 0 {
				return cancellingStep(cancel, &ran, tailrec.Land[int](n))
			}
			return RRIOR.Of[string](tailrec.Bounce[int](n - 1))
		})(3)
		assert.Equal(t, either.Left[int](errCancelStep), m("r")(ctx)())
		assert.False(t, ran)
	})
}
