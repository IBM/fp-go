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

package readerio

import (
	"context"
	"sync"
	"testing"
	"time"

	CR "github.com/IBM/fp-go/v2/context/reader"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/stretchr/testify/assert"
)

type cancelKey struct{}

// recordingCancel returns a context transformation that records when it is
// invoked and when its cancel function is called.
func recordingCancel(log *[]string) func(context.Context) ContextCancel {
	return func(ctx context.Context) ContextCancel {
		recordEffect(log, "derive")
		newCtx, cancel := context.WithCancel(context.WithValue(ctx, cancelKey{}, "derived"))
		return pair.MakePair[context.CancelFunc](func() {
			recordEffect(log, "cancel")
			cancel()
		}, newCtx)
	}
}

// observe returns a ReaderIO that records the derived value and whether the context is still active.
func observe(log *[]string) ReaderIO[string] {
	return func(ctx context.Context) IO[string] {
		return func() string {
			v, _ := ctx.Value(cancelKey{}).(string)
			if ctx.Err() == nil {
				recordEffect(log, "use-active")
			} else {
				recordEffect(log, "use-cancelled")
			}
			return v
		}
	}
}

func TestLocal_Success(t *testing.T) {
	t.Run("derives context lazily and cancels after the computation", func(t *testing.T) {
		var log []string
		rio := Local[string](recordingCancel(&log))(observe(&log))
		assert.Empty(t, log, "no effect at construction")

		eff := rio(t.Context())
		assert.Empty(t, log, "no effect when applying the context")

		assert.Equal(t, "derived", eff())
		assert.Equal(t, []string{"derive", "use-active", "cancel"}, log)
	})

	t.Run("derives a fresh context on every execution", func(t *testing.T) {
		var log []string
		eff := Local[string](recordingCancel(&log))(observe(&log))(t.Context())
		eff()
		eff()
		assert.Equal(t, []string{"derive", "use-active", "cancel", "derive", "use-active", "cancel"}, log)
	})

	t.Run("works with a non-context environment", func(t *testing.T) {
		rio := Local[int](func(n int) ContextCancel {
			return CR.NopCancel(context.WithValue(t.Context(), cancelKey{}, n))
		})(func(ctx context.Context) IO[int] {
			return io.Of(ctx.Value(cancelKey{}).(int) * 2)
		})
		assert.Equal(t, 42, rio(21)())
	})
}

func TestLocal_EdgeCases(t *testing.T) {
	t.Run("cancel runs even if the computation panics", func(t *testing.T) {
		var log []string
		rio := Local[string](recordingCancel(&log))(func(ctx context.Context) IO[string] {
			return func() string {
				panic("boom")
			}
		})
		assert.Panics(t, func() { rio(t.Context())() })
		assert.Equal(t, []string{"derive", "cancel"}, log)
	})
}

func TestLocalIOK_Success(t *testing.T) {
	t.Run("builds the IO on context application, runs it on execution, cancels afterwards", func(t *testing.T) {
		var log []string
		derive := recordingCancel(&log)
		f := func(ctx context.Context) IO[ContextCancel] {
			recordEffect(&log, "build")
			return func() ContextCancel {
				return derive(ctx)
			}
		}
		rio := LocalIOK[string](f)(observe(&log))
		assert.Empty(t, log, "no effect at construction")

		eff := rio(t.Context())
		assert.Equal(t, []string{"build"}, log)

		assert.Equal(t, "derived", eff())
		assert.Equal(t, []string{"build", "derive", "use-active", "cancel"}, log)

		eff()
		assert.Equal(t, []string{"build", "derive", "use-active", "cancel", "derive", "use-active", "cancel"}, log)
	})
}

func TestLocalIOK_EdgeCases(t *testing.T) {
	t.Run("cancel runs even if the computation panics", func(t *testing.T) {
		var log []string
		rio := LocalIOK[string](F.Flow2(recordingCancel(&log), io.Of[ContextCancel]))(func(ctx context.Context) IO[string] {
			return func() string {
				panic("boom")
			}
		})
		assert.Panics(t, func() { rio(t.Context())() })
		assert.Equal(t, []string{"derive", "cancel"}, log)
	})
}

func TestWithTimeout_Success(t *testing.T) {
	t.Run("computation sees a deadline and the context is cancelled afterwards", func(t *testing.T) {
		var inner context.Context
		rio := WithTimeout[bool](time.Hour)(func(ctx context.Context) IO[bool] {
			return func() bool {
				inner = ctx
				_, ok := ctx.Deadline()
				return ok && ctx.Err() == nil
			}
		})
		assert.Nil(t, inner, "no effect at construction")
		assert.True(t, rio(t.Context())())
		assert.ErrorIs(t, inner.Err(), context.Canceled)
	})

	t.Run("the timeout starts when the IO executes", func(t *testing.T) {
		eff := WithTimeout[bool](50 * time.Millisecond)(func(ctx context.Context) IO[bool] {
			return func() bool {
				return ctx.Err() == nil
			}
		})(t.Context())
		time.Sleep(100 * time.Millisecond)
		assert.True(t, eff())
	})
}

func TestWithTimeout_Failure(t *testing.T) {
	t.Run("computation observes the expired timeout", func(t *testing.T) {
		rio := WithTimeout[error](10 * time.Millisecond)(func(ctx context.Context) IO[error] {
			return func() error {
				<-ctx.Done()
				return ctx.Err()
			}
		})
		assert.ErrorIs(t, rio(t.Context())(), context.DeadlineExceeded)
	})
}

func TestWithDeadline_Success(t *testing.T) {
	t.Run("computation sees the deadline and the context is cancelled afterwards", func(t *testing.T) {
		deadline := time.Now().Add(time.Hour)
		var inner context.Context
		rio := WithDeadline[time.Time](deadline)(func(ctx context.Context) IO[time.Time] {
			return func() time.Time {
				inner = ctx
				d, _ := ctx.Deadline()
				return d
			}
		})
		assert.Equal(t, deadline, rio(t.Context())())
		assert.ErrorIs(t, inner.Err(), context.Canceled)
	})
}

func TestWithDeadline_Failure(t *testing.T) {
	t.Run("past deadline cancels immediately", func(t *testing.T) {
		rio := WithDeadline[error](time.Now().Add(-time.Second))(func(ctx context.Context) IO[error] {
			return func() error {
				return ctx.Err()
			}
		})
		assert.ErrorIs(t, rio(t.Context())(), context.DeadlineExceeded)
	})

	t.Run("cancelled parent propagates", func(t *testing.T) {
		parent, cancel := context.WithCancel(t.Context())
		cancel()
		rio := WithDeadline[error](time.Now().Add(time.Hour))(func(ctx context.Context) IO[error] {
			return func() error {
				return ctx.Err()
			}
		})
		assert.ErrorIs(t, rio(parent)(), context.Canceled)
	})
}

func TestPromap_Success(t *testing.T) {
	t.Run("Promap equals ProMap", func(t *testing.T) {
		var log []string
		g := func(s string) int { return len(s) }
		a := Promap(recordingCancel(&log), g)(observe(&log))(t.Context())()
		b := ProMap(recordingCancel(&log), g)(observe(&log))(t.Context())()
		assert.Equal(t, 7, a)
		assert.Equal(t, a, b)
		assert.Equal(t, []string{"derive", "use-active", "cancel", "derive", "use-active", "cancel"}, log)
	})
}

// effectMu guards the effect logs and counters of the test fixtures, which may run
// concurrently under the parallel Ap, the parallel traversals or the parallel Eq.
var effectMu sync.Mutex

// recordEffect appends values to log, safe for concurrent use.
func recordEffect[T any](log *[]T, values ...T) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*log = append(*log, values...)
}

// countEffect increments counter, safe for concurrent use.
func countEffect[N ~int | ~int32 | ~int64 | ~uint32 | ~uint64](counter *N) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*counter++
}
