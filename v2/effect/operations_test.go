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
	"fmt"
	"strconv"
	"sync"
	"testing"
	"time"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerio"
	"github.com/IBM/fp-go/v2/readeroption"
	"github.com/IBM/fp-go/v2/readerresult"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

// runOps runs an effect with the dependency 10.
func runOps[A any](t *testing.T, eff Effect[int, A]) Result[A] {
	return eff(10)(t.Context())()
}

// opsLog is a race-safe recorder for effects.
type opsLog struct {
	mu    sync.Mutex
	items []string
}

func (l *opsLog) add(s string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.items = append(l.items, s)
}

func (l *opsLog) Items() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.items...)
}

var errOps = errors.New("ops")

func TestCoreOperations_Success(t *testing.T) {
	t.Run("MonadMap", func(t *testing.T) {
		assert.Equal(t, result.Of(4), runOps(t, MonadMap(Of[int](2), N.Mul(2))))
	})
	t.Run("MonadMapTo and MapTo", func(t *testing.T) {
		assert.Equal(t, result.Of("x"), runOps(t, MonadMapTo(Of[int](2), "x")))
		assert.Equal(t, result.Of("x"), runOps(t, F.Pipe1(Of[int](2), MapTo[int, int]("x"))))
	})
	t.Run("MonadChain reads the dependencies", func(t *testing.T) {
		assert.Equal(t, result.Of(12), runOps(t, MonadChain(Of[int](2), func(n int) Effect[int, int] {
			return Asks(N.Add(n))
		})))
	})
	t.Run("MonadChainFirst and MonadTap keep the value", func(t *testing.T) {
		l := &opsLog{}
		side := func(n int) Effect[int, string] {
			return FromIO[int](func() string { l.add(strconv.Itoa(n)); return "ignored" })
		}
		assert.Equal(t, result.Of(2), runOps(t, MonadChainFirst(Of[int](2), side)))
		assert.Equal(t, result.Of(3), runOps(t, MonadTap(Of[int](3), side)))
		assert.Equal(t, []string{"2", "3"}, l.Items())
	})
	t.Run("MonadAp, MonadApSeq and MonadApPar", func(t *testing.T) {
		fab := Of[int](N.Add(1))
		assert.Equal(t, result.Of(3), runOps(t, MonadAp(fab, Of[int](2))))
		assert.Equal(t, result.Of(3), runOps(t, MonadApSeq(fab, Of[int](2))))
		assert.Equal(t, result.Of(3), runOps(t, MonadApPar(fab, Of[int](2))))
	})
	t.Run("MonadFlap and Flap", func(t *testing.T) {
		assert.Equal(t, result.Of(6), runOps(t, MonadFlap(Of[int](N.Mul(3)), 2)))
		assert.Equal(t, result.Of(6), runOps(t, F.Pipe1(Of[int](N.Mul(3)), Flap[int, int](2))))
	})
}

func TestCoreOperations_Failure(t *testing.T) {
	failed := Fail[int, int](errOps)

	t.Run("MonadMap and MonadMapTo keep the error", func(t *testing.T) {
		assert.Equal(t, result.Left[int](errOps), runOps(t, MonadMap(failed, N.Mul(2))))
		assert.Equal(t, result.Left[string](errOps), runOps(t, MonadMapTo(failed, "x")))
	})
	t.Run("MonadChain does not call f", func(t *testing.T) {
		called := false
		res := runOps(t, MonadChain(failed, func(int) Effect[int, int] { called = true; return Of[int](1) }))
		assert.Equal(t, result.Left[int](errOps), res)
		assert.False(t, called)
	})
	t.Run("MonadChainFirst fails with the error of f", func(t *testing.T) {
		assert.Equal(t, result.Left[int](errOps), runOps(t, MonadChainFirst(Of[int](1), func(int) Effect[int, int] { return failed })))
	})
	t.Run("MonadAp fails if one side fails", func(t *testing.T) {
		assert.Equal(t, result.Left[int](errOps), runOps(t, MonadAp(Of[int](N.Add(1)), failed)))
		assert.Equal(t, result.Left[int](errOps), runOps(t, MonadApSeq(Fail[int, func(int) int](errOps), Of[int](1))))
	})
	t.Run("MonadFlap keeps the error", func(t *testing.T) {
		assert.Equal(t, result.Left[int](errOps), runOps(t, MonadFlap(Fail[int, func(int) int](errOps), 1)))
	})
}

func TestCoreOperations_Integration(t *testing.T) {
	t.Run("MonadAp runs in parallel and MonadApSeq in order", func(t *testing.T) {
		l := &opsLog{}
		slow := func(name string, d time.Duration) Effect[int, int] {
			return F.Pipe1(
				FromIO[int](func() int { l.add(name); return 1 }),
				Delay[int, int](d),
			)
		}
		fab := F.Pipe1(slow("fab", 40*time.Millisecond), MapTo[int, int](N.Add(1)))

		start := time.Now()
		assert.Equal(t, result.Of(2), runOps(t, MonadAp(fab, slow("fa", 40*time.Millisecond))))
		assert.Less(t, time.Since(start), 75*time.Millisecond)

		l = &opsLog{}
		fabSeq := F.Pipe1(slow("fab", time.Millisecond), MapTo[int, int](N.Add(1)))
		assert.Equal(t, result.Of(2), runOps(t, MonadApSeq(fabSeq, slow("fa", 0))))
		assert.Equal(t, []string{"fab", "fa"}, l.Items())
	})
	t.Run("the uncurried and curried forms agree", func(t *testing.T) {
		f := func(n int) Effect[int, int] { return Asks(N.Add(n)) }
		assert.Equal(t, runOps(t, F.Pipe1(Of[int](1), Chain(f))), runOps(t, MonadChain(Of[int](1), f)))
		assert.Equal(t, runOps(t, F.Pipe1(Of[int](1), Map[int](N.Mul(5)))), runOps(t, MonadMap(Of[int](1), N.Mul(5))))
		assert.Equal(t, runOps(t, F.Pipe1(Of[int](N.Add(1)), Ap[int](Of[int](1)))), runOps(t, MonadAp(Of[int](N.Add(1)), Of[int](1))))
	})
}

func TestRecoverOperations_Success(t *testing.T) {
	wrap := func(err error) error { return fmt.Errorf("wrapped: %w", err) }

	t.Run("MapLeft transforms the error", func(t *testing.T) {
		res := runOps(t, F.Pipe1(Fail[int, int](errOps), MapLeft[int, int](wrap)))
		_, err := result.Unwrap(res)
		assert.ErrorIs(t, err, errOps)
		assert.EqualError(t, err, "wrapped: ops")
	})
	t.Run("MapLeft keeps a success", func(t *testing.T) {
		assert.Equal(t, result.Of(1), runOps(t, MonadMapLeft(Of[int](1), wrap)))
	})
	t.Run("Fold handles a success", func(t *testing.T) {
		res := runOps(t, F.Pipe1(Of[int](2), Fold(
			func(error) Effect[int, string] { return Of[int]("error") },
			func(n int) Effect[int, string] { return Of[int](strconv.Itoa(n)) },
		)))
		assert.Equal(t, result.Of("2"), res)
	})
	t.Run("Fold handles a failure", func(t *testing.T) {
		res := runOps(t, MonadFold(Fail[int, int](errOps),
			func(err error) Effect[int, string] { return Of[int](err.Error()) },
			func(n int) Effect[int, string] { return Of[int](strconv.Itoa(n)) },
		))
		assert.Equal(t, result.Of("ops"), res)
	})
	t.Run("Fold handlers read the dependencies", func(t *testing.T) {
		res := runOps(t, F.Pipe1(Fail[int, int](errOps), Fold(
			func(error) Effect[int, int] { return Ask[int]() },
			Of[int, int],
		)))
		assert.Equal(t, result.Of(10), res)
	})
	t.Run("GetOrElse recovers with a value", func(t *testing.T) {
		assert.Equal(t, result.Of(0), runOps(t, F.Pipe1(Fail[int, int](errOps), GetOrElse[int](F.Constant1[error](0)))))
		assert.Equal(t, result.Of(5), runOps(t, F.Pipe1(Of[int](5), GetOrElse[int](F.Constant1[error](0)))))
	})
	t.Run("OrElse recovers with an effect", func(t *testing.T) {
		res := runOps(t, F.Pipe1(Fail[int, int](errOps), OrElse(func(error) Effect[int, int] { return Ask[int]() })))
		assert.Equal(t, result.Of(10), res)
	})
}

func TestRecoverOperations_Failure(t *testing.T) {
	other := errors.New("other")

	t.Run("a failure of onRight is not passed to onLeft", func(t *testing.T) {
		calledLeft := false
		res := runOps(t, F.Pipe1(Of[int](1), Fold(
			func(error) Effect[int, int] { calledLeft = true; return Of[int](0) },
			func(int) Effect[int, int] { return Fail[int, int](other) },
		)))
		assert.Equal(t, result.Left[int](other), res)
		assert.False(t, calledLeft)
	})
	t.Run("a failure of onLeft is the failure of the result", func(t *testing.T) {
		res := runOps(t, F.Pipe1(Fail[int, int](errOps), Fold(
			func(error) Effect[int, int] { return Fail[int, int](other) },
			Of[int, int],
		)))
		assert.Equal(t, result.Left[int](other), res)
	})
	t.Run("OrElse fails with the error of the recovery", func(t *testing.T) {
		res := runOps(t, F.Pipe1(Fail[int, int](errOps), OrElse(func(error) Effect[int, int] { return Fail[int, int](other) })))
		assert.Equal(t, result.Left[int](other), res)
	})
	t.Run("OrElse does not run the recovery on success", func(t *testing.T) {
		called := false
		res := runOps(t, F.Pipe1(Of[int](1), OrElse(func(error) Effect[int, int] { called = true; return Of[int](0) })))
		assert.Equal(t, result.Of(1), res)
		assert.False(t, called)
	})
}

func TestRecoverOperations_Cancellation(t *testing.T) {
	t.Run("Fold passes a cancellation to onLeft like any failure", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		eff := F.Pipe1(
			FromThunk[int](func(ctx context.Context) IOResult[int] {
				return func() Result[int] { return result.Left[int](context.Cause(ctx)) }
			}),
			Fold(func(err error) Effect[int, string] { return Of[int](err.Error()) }, F.Flow2(strconv.Itoa, Of[int, string])),
		)
		assert.Equal(t, result.Of("context canceled"), eff(0)(ctx)())
	})
}

func TestOptionOperations(t *testing.T) {
	onNone := lazy.Of(errOps)

	t.Run("FromOption", func(t *testing.T) {
		assert.Equal(t, result.Of(1), runOps(t, FromOption[int, int](onNone)(option.Some(1))))
		assert.Equal(t, result.Left[int](errOps), runOps(t, FromOption[int, int](onNone)(option.None[int]())))
	})
	t.Run("FromPredicate", func(t *testing.T) {
		positive := FromPredicate[int](N.MoreThan(0), func(n int) error { return fmt.Errorf("%d is not positive", n) })
		assert.Equal(t, result.Of(1), runOps(t, positive(1)))
		_, err := result.Unwrap(runOps(t, positive(-1)))
		assert.EqualError(t, err, "-1 is not positive")
	})
	t.Run("ChainOptionK", func(t *testing.T) {
		half := func(n int) Option[int] {
			return F.Pipe1(option.FromPredicate(func(n int) bool { return n%2 == 0 })(n), option.Map(N.Div(2)))
		}
		assert.Equal(t, result.Of(2), runOps(t, F.Pipe1(Of[int](4), ChainOptionK[int, int, int](onNone)(half))))
		assert.Equal(t, result.Left[int](errOps), runOps(t, F.Pipe1(Of[int](3), ChainOptionK[int, int, int](onNone)(half))))
		assert.Equal(t, result.Left[int](errOps), runOps(t, F.Pipe1(Fail[int, int](errOps), ChainOptionK[int, int, int](lazy.Of(errors.New("unused")))(half))))
	})
	t.Run("FromReaderOption", func(t *testing.T) {
		some := readeroption.ReaderOption[int, int](option.Some[int])
		none := readeroption.None[int, int]()
		assert.Equal(t, result.Of(10), runOps(t, FromReaderOption[int, int](onNone)(some)))
		assert.Equal(t, result.Left[int](errOps), runOps(t, FromReaderOption[int, int](onNone)(none)))
	})
	t.Run("ChainReaderOptionK, ChainFirstReaderOptionK and TapReaderOptionK", func(t *testing.T) {
		addDep := func(n int) readeroption.ReaderOption[int, int] {
			return func(c int) Option[int] { return option.Some(n + c) }
		}
		none := func(int) readeroption.ReaderOption[int, int] { return readeroption.None[int, int]() }
		assert.Equal(t, result.Of(11), runOps(t, F.Pipe1(Of[int](1), ChainReaderOptionK[int, int, int](onNone)(addDep))))
		assert.Equal(t, result.Of(1), runOps(t, F.Pipe1(Of[int](1), ChainFirstReaderOptionK[int, int, int](onNone)(addDep))))
		assert.Equal(t, result.Of(1), runOps(t, F.Pipe1(Of[int](1), TapReaderOptionK[int, int, int](onNone)(addDep))))
		assert.Equal(t, result.Left[int](errOps), runOps(t, F.Pipe1(Of[int](1), ChainReaderOptionK[int, int, int](onNone)(none))))
		assert.Equal(t, result.Left[int](errOps), runOps(t, F.Pipe1(Of[int](1), TapReaderOptionK[int, int, int](onNone)(none))))
	})
}

func TestReaderOperations(t *testing.T) {
	addDep := func(n int) reader.Reader[int, int] { return N.Add(n) }

	t.Run("ReaderK", func(t *testing.T) {
		assert.Equal(t, result.Of(11), runOps(t, MonadChainReaderK(Of[int](1), addDep)))
		assert.Equal(t, result.Of(1), runOps(t, MonadChainFirstReaderK(Of[int](1), addDep)))
		assert.Equal(t, result.Of(1), runOps(t, MonadTapReaderK(Of[int](1), addDep)))
		assert.Equal(t, result.Of(1), runOps(t, F.Pipe1(Of[int](1), ChainFirstReaderK(addDep))))
		assert.Equal(t, result.Of(1), runOps(t, F.Pipe1(Of[int](1), TapReaderK(addDep))))
		assert.Equal(t, result.Left[int](errOps), runOps(t, MonadChainReaderK(Fail[int, int](errOps), addDep)))
	})

	t.Run("ReaderIOK", func(t *testing.T) {
		l := &opsLog{}
		logDep := func(n int) readerio.ReaderIO[int, int] {
			return func(c int) IO[int] {
				return func() int { l.add(strconv.Itoa(n + c)); return n + c }
			}
		}
		assert.Equal(t, result.Of(11), runOps(t, MonadChainReaderIOK(Of[int](1), logDep)))
		assert.Equal(t, result.Of(2), runOps(t, MonadChainFirstReaderIOK(Of[int](2), logDep)))
		assert.Equal(t, result.Of(3), runOps(t, MonadTapReaderIOK(Of[int](3), logDep)))
		assert.Equal(t, result.Of(4), runOps(t, F.Pipe1(Of[int](4), ChainFirstReaderIOK(logDep))))
		assert.Equal(t, result.Of(5), runOps(t, F.Pipe1(Of[int](5), TapReaderIOK(logDep))))
		assert.Equal(t, result.Left[int](errOps), runOps(t, F.Pipe1(Fail[int, int](errOps), TapReaderIOK(logDep))))
		assert.Equal(t, []string{"11", "12", "13", "14", "15"}, l.Items())
	})

	t.Run("ReaderResultK", func(t *testing.T) {
		checked := func(n int) readerresult.ReaderResult[int, int] {
			return func(c int) Result[int] {
				if n < 0 {
					return result.Left[int](errOps)
				}
				return result.Of(n + c)
			}
		}
		assert.Equal(t, result.Of(11), runOps(t, MonadChainReaderResultK(Of[int](1), checked)))
		assert.Equal(t, result.Of(11), runOps(t, F.Pipe1(Of[int](1), ChainReaderResultK(checked))))
		assert.Equal(t, result.Of(1), runOps(t, MonadChainFirstReaderResultK(Of[int](1), checked)))
		assert.Equal(t, result.Of(1), runOps(t, MonadTapReaderResultK(Of[int](1), checked)))
		assert.Equal(t, result.Of(1), runOps(t, F.Pipe1(Of[int](1), ChainFirstReaderResultK(checked))))
		assert.Equal(t, result.Of(1), runOps(t, F.Pipe1(Of[int](1), TapReaderResultK(checked))))
		assert.Equal(t, result.Left[int](errOps), runOps(t, F.Pipe1(Of[int](-1), ChainReaderResultK(checked))))
		assert.Equal(t, result.Left[int](errOps), runOps(t, F.Pipe1(Of[int](-1), TapReaderResultK(checked))))
	})
}

func TestCollectionOperations_Success(t *testing.T) {
	addDep := func(n int) Effect[int, int] { return Asks(N.Add(n)) }

	t.Run("SequenceArray and SequenceArraySeq", func(t *testing.T) {
		effs := []Effect[int, int]{addDep(1), addDep(2), addDep(3)}
		assert.Equal(t, result.Of([]int{11, 12, 13}), runOps(t, SequenceArray(effs)))
		assert.Equal(t, result.Of([]int{11, 12, 13}), runOps(t, SequenceArraySeq(effs)))
	})
	t.Run("TraverseRecord and TraverseRecordSeq", func(t *testing.T) {
		in := map[string]int{"a": 1, "b": 2}
		want := result.Of(map[string]int{"a": 11, "b": 12})
		assert.Equal(t, want, runOps(t, TraverseRecord[string](addDep)(in)))
		assert.Equal(t, want, runOps(t, TraverseRecordSeq[string](addDep)(in)))
	})
	t.Run("SequenceRecord and SequenceRecordSeq", func(t *testing.T) {
		in := map[string]Effect[int, int]{"a": addDep(1), "b": addDep(2)}
		want := result.Of(map[string]int{"a": 11, "b": 12})
		assert.Equal(t, want, runOps(t, SequenceRecord(in)))
		assert.Equal(t, want, runOps(t, SequenceRecordSeq(in)))
	})
}

func TestCollectionOperations_Failure(t *testing.T) {
	failOn := func(bad int) Kleisli[int, int, int] {
		return func(n int) Effect[int, int] {
			if n == bad {
				return Fail[int, int](errOps)
			}
			return Of[int](n)
		}
	}

	t.Run("arrays", func(t *testing.T) {
		effs := []Effect[int, int]{Of[int](1), Fail[int, int](errOps), Of[int](3)}
		assert.Equal(t, result.Left[[]int](errOps), runOps(t, SequenceArray(effs)))
		assert.Equal(t, result.Left[[]int](errOps), runOps(t, SequenceArraySeq(effs)))
	})
	t.Run("records", func(t *testing.T) {
		in := map[string]int{"a": 1, "b": 2}
		assert.Equal(t, result.Left[map[string]int](errOps), runOps(t, TraverseRecord[string](failOn(2))(in)))
		assert.Equal(t, result.Left[map[string]int](errOps), runOps(t, TraverseRecordSeq[string](failOn(2))(in)))
		effs := map[string]Effect[int, int]{"a": Of[int](1), "b": Fail[int, int](errOps)}
		assert.Equal(t, result.Left[map[string]int](errOps), runOps(t, SequenceRecord(effs)))
		assert.Equal(t, result.Left[map[string]int](errOps), runOps(t, SequenceRecordSeq(effs)))
	})
	t.Run("the sequential variants run all effects in order and fail with the first error", func(t *testing.T) {
		l := &opsLog{}
		step := func(n int) Effect[int, int] {
			return FromIOResult[int](func() Result[int] {
				l.add(strconv.Itoa(n))
				if n == 2 {
					return result.Left[int](errOps)
				}
				return result.Of(n)
			})
		}
		assert.Equal(t, result.Left[[]int](errOps), runOps(t, SequenceArraySeq([]Effect[int, int]{step(1), step(2), step(3)})))
		assert.Equal(t, []string{"1", "2", "3"}, l.Items())
	})
}

func TestCollectionOperations_EdgeCases(t *testing.T) {
	t.Run("empty inputs", func(t *testing.T) {
		assert.Equal(t, result.Of[[]int](nil), runOps(t, SequenceArray[int, int](nil)))
		assert.Equal(t, result.Of[[]int](nil), runOps(t, SequenceArraySeq[int, int](nil)))
		assert.Equal(t, result.Of(map[string]int{}), runOps(t, SequenceRecord[string, int, int](nil)))
		assert.Equal(t, result.Of(map[string]int{}), runOps(t, SequenceRecordSeq[string, int, int](nil)))
	})
	t.Run("TraverseRecord runs in parallel", func(t *testing.T) {
		slow := func(n int) Effect[int, int] { return F.Pipe1(Of[int](n), Delay[int, int](40*time.Millisecond)) }
		start := time.Now()
		assert.Equal(t, result.Of(map[string]int{"a": 1, "b": 2, "c": 3}), runOps(t, TraverseRecord[string](slow)(map[string]int{"a": 1, "b": 2, "c": 3})))
		assert.Less(t, time.Since(start), 100*time.Millisecond)
	})
}
