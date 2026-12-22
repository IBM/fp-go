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
	"sync"
	"testing"
	"time"

	thunk "github.com/IBM/fp-go/v2/context/readerioresult"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

// bracketLog records the steps of a bracket and the outcome that release receives.
// It is race-safe, so it can be used with parallel effects.
type bracketLog struct {
	mu       sync.Mutex
	steps    []string
	released []Result[int]
}

func (l *bracketLog) add(step string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.steps = append(l.steps, step)
}

func (l *bracketLog) Steps() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.steps...)
}

func (l *bracketLog) Released() []Result[int] {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]Result[int](nil), l.released...)
}

// acquire records the acquisition and produces the resource, or fails with err.
// It reports the cancellation cause if its context is cancelled when it runs.
func (l *bracketLog) acquire(res int, err error) Effect[int, int] {
	return FromThunk[int](func(ctx context.Context) IOResult[int] {
		return func() Result[int] {
			l.add("acquire")
			if ctx.Err() != nil {
				return result.Left[int](context.Cause(ctx))
			}
			if err != nil {
				return result.Left[int](err)
			}
			return result.Of(res)
		}
	})
}

// use records the use and produces the outcome.
func (l *bracketLog) use(out Result[int]) Kleisli[int, int, int] {
	return func(int) Effect[int, int] {
		return FromIOResult[int](func() Result[int] {
			l.add("use")
			return out
		})
	}
}

// release records the release and the outcome it receives, and fails with err if
// err is not nil. It fails with the cancellation cause if its context is cancelled.
func (l *bracketLog) release(err error) func(int, Result[int]) Effect[int, Void] {
	return func(_ int, out Result[int]) Effect[int, Void] {
		return FromThunk[int](func(ctx context.Context) IOResult[Void] {
			return func() Result[Void] {
				l.mu.Lock()
				l.steps = append(l.steps, "release")
				l.released = append(l.released, out)
				l.mu.Unlock()
				if ctx.Err() != nil {
					return result.Left[Void](context.Cause(ctx))
				}
				if err != nil {
					return result.Left[Void](err)
				}
				return result.Of(F.VOID)
			}
		})
	}
}

func TestBracketSemantics_Success(t *testing.T) {
	t.Run("returns the outcome of use and releases with it", func(t *testing.T) {
		l := &bracketLog{}
		res := Bracket(l.acquire(1, nil), l.use(result.Of(2)), l.release(nil))(0)(t.Context())()

		assert.Equal(t, result.Of(2), res)
		assert.Equal(t, []string{"acquire", "use", "release"}, l.Steps())
		assert.Equal(t, []Result[int]{result.Of(2)}, l.Released())
	})

	t.Run("passes the resource to use and release", func(t *testing.T) {
		var used, released int
		res := Bracket(
			Of[int](7),
			func(r int) Effect[int, int] { used = r; return Of[int](r * 2) },
			func(r int, _ Result[int]) Effect[int, Void] { released = r; return Of[int](F.VOID) },
		)(0)(t.Context())()

		assert.Equal(t, result.Of(14), res)
		assert.Equal(t, 7, used)
		assert.Equal(t, 7, released)
	})

	t.Run("passes the dependencies to all three phases", func(t *testing.T) {
		var seen []int
		record := func(c int) int { seen = append(seen, c); return c }
		res := Bracket(
			Asks(record),
			func(int) Effect[int, int] { return Asks(record) },
			func(int, Result[int]) Effect[int, int] { return Asks(record) },
		)(5)(t.Context())()

		assert.Equal(t, result.Of(5), res)
		assert.Equal(t, []int{5, 5, 5}, seen)
	})

	t.Run("runs again on every run", func(t *testing.T) {
		l := &bracketLog{}
		eff := Bracket(l.acquire(1, nil), l.use(result.Of(2)), l.release(nil))
		eff(0)(t.Context())()
		eff(0)(t.Context())()

		assert.Equal(t, []string{"acquire", "use", "release", "acquire", "use", "release"}, l.Steps())
	})
}

func TestBracketSemantics_Failure(t *testing.T) {
	acquireErr := errors.New("acquire")
	useErr := errors.New("use")
	releaseErr := errors.New("release")

	t.Run("use fails, release succeeds: the error of use", func(t *testing.T) {
		l := &bracketLog{}
		res := Bracket(l.acquire(1, nil), l.use(result.Left[int](useErr)), l.release(nil))(0)(t.Context())()

		assert.Equal(t, result.Left[int](useErr), res)
		assert.Equal(t, []string{"acquire", "use", "release"}, l.Steps())
		assert.Equal(t, []Result[int]{result.Left[int](useErr)}, l.Released())
	})

	t.Run("use succeeds, release fails: the error of release", func(t *testing.T) {
		l := &bracketLog{}
		res := Bracket(l.acquire(1, nil), l.use(result.Of(2)), l.release(releaseErr))(0)(t.Context())()

		assert.Equal(t, result.Left[int](releaseErr), res)
		assert.Equal(t, []string{"acquire", "use", "release"}, l.Steps())
	})

	t.Run("use fails, release fails: both errors, the error of use first", func(t *testing.T) {
		l := &bracketLog{}
		res := Bracket(l.acquire(1, nil), l.use(result.Left[int](useErr)), l.release(releaseErr))(0)(t.Context())()

		err := F.Pipe1(res, result.Fold(F.Identity[error], func(int) error {
			t.Fatal("expected a failure")
			return nil
		}))
		assert.ErrorIs(t, err, useErr)
		assert.ErrorIs(t, err, releaseErr)
		assert.Equal(t, []error{useErr, releaseErr}, err.(interface{ Unwrap() []error }).Unwrap())
		assert.Equal(t, []string{"acquire", "use", "release"}, l.Steps())
	})

	t.Run("acquire fails: neither use nor release runs", func(t *testing.T) {
		l := &bracketLog{}
		res := Bracket(l.acquire(0, acquireErr), l.use(result.Of(2)), l.release(nil))(0)(t.Context())()

		assert.Equal(t, result.Left[int](acquireErr), res)
		assert.Equal(t, []string{"acquire"}, l.Steps())
	})

	t.Run("use panics: the panic propagates", func(t *testing.T) {
		l := &bracketLog{}
		eff := Bracket(
			l.acquire(1, nil),
			func(int) Effect[int, int] {
				return FromIO[int](func() int { panic("boom") })
			},
			l.release(nil),
		)

		assert.PanicsWithValue(t, "boom", func() { eff(0)(t.Context())() })
	})
}

func TestBracketSemantics_Cancellation(t *testing.T) {
	t.Run("context cancelled before the run: nothing runs", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		l := &bracketLog{}
		res := Bracket(l.acquire(1, nil), l.use(result.Of(2)), l.release(nil))(0)(ctx)()

		assert.Equal(t, result.Left[int](context.Canceled), res)
		assert.Empty(t, l.Steps())
	})

	t.Run("cancellation cause is reported", func(t *testing.T) {
		cause := errors.New("shutdown")
		ctx, cancel := context.WithCancelCause(t.Context())
		cancel(cause)

		l := &bracketLog{}
		res := Bracket(l.acquire(1, nil), l.use(result.Of(2)), l.release(nil))(0)(ctx)()

		assert.Equal(t, result.Left[int](cause), res)
		assert.Empty(t, l.Steps())
	})

	t.Run("acquire is uninterruptible", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		var acquireCtxErr error
		acquire := FromThunk[int](func(actx context.Context) IOResult[int] {
			return func() Result[int] {
				cancel()
				acquireCtxErr = actx.Err()
				return result.Of(1)
			}
		})
		l := &bracketLog{}
		res := Bracket(acquire, l.use(result.Of(2)), l.release(nil))(0)(ctx)()

		assert.NoError(t, acquireCtxErr, "acquire must not see the cancellation")
		assert.Equal(t, result.Left[int](context.Canceled), res)
		assert.Equal(t, []string{"release"}, l.Steps(), "use must not start, release must run")
		assert.Equal(t, []Result[int]{result.Left[int](context.Canceled)}, l.Released())
	})

	t.Run("use is interruptible", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		l := &bracketLog{}
		use := func(int) Effect[int, int] {
			return FromThunk[int](func(uctx context.Context) IOResult[int] {
				return func() Result[int] {
					cancel()
					<-uctx.Done()
					return result.Left[int](context.Cause(uctx))
				}
			})
		}
		res := Bracket(l.acquire(1, nil), use, l.release(nil))(0)(ctx)()

		assert.Equal(t, result.Left[int](context.Canceled), res)
		assert.Equal(t, []string{"acquire", "release"}, l.Steps())
		assert.Equal(t, []Result[int]{result.Left[int](context.Canceled)}, l.Released())
	})

	t.Run("release runs uninterruptibly after a cancellation during use", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		l := &bracketLog{}
		use := func(int) Effect[int, int] {
			return FromIO[int](func() int { cancel(); return 2 })
		}
		res := Bracket(l.acquire(1, nil), use, l.release(nil))(0)(ctx)()

		assert.Equal(t, result.Of(2), res)
		assert.Equal(t, []string{"acquire", "release"}, l.Steps())
	})

	t.Run("release runs after a timeout of use", func(t *testing.T) {
		l := &bracketLog{}
		blocking := FromThunk[int](func(ctx context.Context) IOResult[int] {
			return func() Result[int] {
				<-ctx.Done()
				return result.Left[int](context.Cause(ctx))
			}
		})
		use := func(int) Effect[int, int] {
			return F.Pipe1(blocking, WithTimeout[int, int](5*time.Millisecond))
		}
		res := Bracket(l.acquire(1, nil), use, l.release(nil))(0)(t.Context())()

		assert.Equal(t, result.Left[int](context.DeadlineExceeded), res)
		assert.Equal(t, []string{"acquire", "release"}, l.Steps())
	})

	t.Run("release keeps the values of the context", func(t *testing.T) {
		type key struct{}
		ctx, cancel := context.WithCancel(context.WithValue(t.Context(), key{}, "v"))
		defer cancel()

		var seen any
		release := func(int, Result[int]) Effect[int, Void] {
			return FromThunk[int](func(rctx context.Context) IOResult[Void] {
				return func() Result[Void] { seen = rctx.Value(key{}); return result.Of(F.VOID) }
			})
		}
		use := func(int) Effect[int, int] { return FromIO[int](func() int { cancel(); return 2 }) }
		Bracket(Of[int](1), use, release)(0)(ctx)()

		assert.Equal(t, "v", seen)
	})
}

func TestBracketSemantics_EdgeCases(t *testing.T) {
	t.Run("nested brackets release in reverse order", func(t *testing.T) {
		l := &bracketLog{}
		step := func(name string) Effect[int, Void] {
			return FromIO[int](func() Void { l.add(name); return F.VOID })
		}
		inner := func(Void) Effect[int, int] {
			return Bracket(
				step("acquire inner"),
				func(Void) Effect[int, int] { return F.Pipe1(step("use"), MapTo[int, Void](1)) },
				func(Void, Result[int]) Effect[int, Void] { return step("release inner") },
			)
		}
		res := Bracket(
			step("acquire outer"),
			inner,
			func(Void, Result[int]) Effect[int, Void] { return step("release outer") },
		)(0)(t.Context())()

		assert.Equal(t, result.Of(1), res)
		assert.Equal(t, []string{"acquire outer", "acquire inner", "use", "release inner", "release outer"}, l.Steps())
	})

	t.Run("parallel brackets release every resource", func(t *testing.T) {
		l := &bracketLog{}
		eff := TraverseArrayPar(func(n int) Effect[int, int] {
			return Bracket(l.acquire(n, nil), func(r int) Effect[int, int] { return Of[int](r * 10) }, l.release(nil))
		})([]int{1, 2, 3, 4})

		assert.Equal(t, result.Of([]int{10, 20, 30, 40}), eff(0)(t.Context())())
		assert.Len(t, l.Released(), 4)
	})

	t.Run("a release error does not hide an interruption of use", func(t *testing.T) {
		releaseErr := errors.New("release")
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		l := &bracketLog{}
		use := func(int) Effect[int, int] {
			return FromThunk[int](func(uctx context.Context) IOResult[int] {
				return func() Result[int] {
					cancel()
					return result.Left[int](context.Cause(uctx))
				}
			})
		}
		res := Bracket(l.acquire(1, nil), use, l.release(releaseErr))(0)(ctx)()

		_, err := result.Unwrap(res)
		assert.ErrorIs(t, err, context.Canceled)
		assert.ErrorIs(t, err, releaseErr)
		assert.Equal(t, []string{"acquire", "release"}, l.Steps())
	})
}

func TestWithResourceSemantics_Failure(t *testing.T) {
	useErr := errors.New("use")
	releaseErr := errors.New("release")
	onRelease := func(err error) Kleisli[int, int, Void] {
		return func(int) Effect[int, Void] { return Fail[int, Void](err) }
	}

	t.Run("release fails after a successful use: the error of release", func(t *testing.T) {
		res := WithResource[int](Of[int](1), onRelease(releaseErr))(func(int) Effect[int, int] {
			return Of[int](2)
		})(0)(t.Context())()

		assert.Equal(t, result.Left[int](releaseErr), res)
	})

	t.Run("use and release fail: both errors", func(t *testing.T) {
		res := WithResource[int](Of[int](1), onRelease(releaseErr))(func(int) Effect[int, int] {
			return Fail[int, int](useErr)
		})(0)(t.Context())()

		_, err := result.Unwrap(res)
		assert.ErrorIs(t, err, useErr)
		assert.ErrorIs(t, err, releaseErr)
	})
}

func TestWithLockSemantics_Cancellation(t *testing.T) {
	t.Run("acquiring the lock is uninterruptible and it is released", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		var unlocked bool
		lock := FromThunk[int](F.Pipe1(
			thunk.FromIO(func() context.CancelFunc {
				cancel()
				return func() { unlocked = true }
			}),
			thunk.WithContext[context.CancelFunc],
		))
		var ran bool
		guarded := FromIO[int](func() int { ran = true; return 1 })

		res := WithLock[int, int](lock)(guarded)(0)(ctx)()

		assert.Equal(t, result.Left[int](context.Canceled), res)
		assert.False(t, ran, "the guarded effect must not start after the cancellation")
		assert.True(t, unlocked, "the lock must be released")
	})
}
