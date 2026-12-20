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

package circuitbreaker

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/IBM/fp-go/v2/either"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/ioref"
	LT "github.com/IBM/fp-go/v2/optics/lens/testing"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/retry"
	"github.com/stretchr/testify/assert"
)

type (
	// ioe is the computation type protected by the breakers in this file
	ioe = ioeither.IOEither[error, int]

	// eventMetrics records the metrics in the order in which they are emitted
	eventMetrics struct {
		mu     sync.Mutex
		events []string
	}

	// harness drives a breaker over IOEither with a virtual clock
	harness struct {
		timer   *VirtualTimer
		metrics *eventMetrics
		ref     IORef[BreakerState]
		cb      State[Pair[IORef[BreakerState], ioe], ioe]
		runs    int
	}
)

var (
	errService = errors.New("service failure")
	errClient  = errors.New("client failure")

	// ignoreClientErrors counts every error except errClient
	ignoreClientErrors = option.FromPredicate(func(err error) bool { return !errors.Is(err, errClient) })
)

func (m *eventMetrics) record(name string) func(time.Time) IO[Void] {
	return func(time.Time) IO[Void] {
		return func() Void {
			m.mu.Lock()
			defer m.mu.Unlock()
			m.events = append(m.events, name)
			return F.VOID
		}
	}
}

func (m *eventMetrics) Accept(ct time.Time) IO[Void] { return m.record("accept")(ct) }
func (m *eventMetrics) Reject(ct time.Time) IO[Void] { return m.record("reject")(ct) }
func (m *eventMetrics) Open(ct time.Time) IO[Void]   { return m.record("open")(ct) }
func (m *eventMetrics) Close(ct time.Time) IO[Void]  { return m.record("close")(ct) }
func (m *eventMetrics) Canary(ct time.Time) IO[Void] { return m.record("canary")(ct) }

// take returns the events recorded so far and clears them
func (m *eventMetrics) take() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	events := m.events
	m.events = nil
	return events
}

// chainFirstLeftIOK is the IOEither flavour of the operation MakeCircuitBreaker expects
func chainFirstLeftIOK(f io.Kleisli[error, BreakerState]) func(ioe) ioe {
	return ioeither.ChainFirstLeft[int](F.Flow2(f, ioeither.FromIO[error, BreakerState]))
}

func makeIOEitherBreaker(
	timer *VirtualTimer,
	closedState ClosedState,
	checkError option.Kleisli[error, error],
	policy retry.RetryPolicy,
	metrics Metrics,
) State[Pair[IORef[BreakerState], ioe], ioe] {
	return MakeCircuitBreaker[error, int](
		ioeither.Left[int, error],
		ioeither.ChainFirstIOK[error, int, BreakerState],
		chainFirstLeftIOK,
		io.ChainFirst[Either[error, int], Void],
		ioeither.FromIO[error, func(ioe) ioe],
		ioeither.Flap[error, ioe, ioe],
		ioeither.Flatten[error, int],
		timer.Now,
		closedState,
		MakeCircuitBreakerError,
		checkError,
		policy,
		metrics,
	)
}

// newHarness creates a breaker that opens after two counted failures and backs off
// exponentially starting at one second
func newHarness(checkError option.Kleisli[error, error]) *harness {
	h := &harness{timer: NewVirtualTimer(testTime), metrics: &eventMetrics{}}
	closed := MakeClosedStateCounter(2)
	h.ref = io.Run(MakeClosedIORef(closed))
	h.cb = makeIOEitherBreaker(h.timer, closed, checkError, retry.ExponentialBackoff(time.Second), h.metrics)
	return h
}

// op is a protected computation that counts how often it runs
func (h *harness) op(res Either[error, int]) ioe {
	return func() Either[error, int] {
		h.runs++
		return res
	}
}

// call wraps op with the breaker and runs it
func (h *harness) call(res Either[error, int]) Either[error, int] {
	return io.Run(pair.Tail(h.cb(pair.MakePair(h.ref, h.op(res)))))
}

func (h *harness) state() BreakerState {
	return io.Run(ioref.Read(h.ref))
}

// rejection extracts the CircuitBreakerError of a rejected request
func rejection(t *testing.T, res Either[error, int]) *CircuitBreakerError {
	t.Helper()
	err := F.Pipe1(res, either.Fold(
		F.Identity[error],
		func(int) error { t.Fatal("expected a rejection"); return nil },
	))
	var cbErr *CircuitBreakerError
	assert.ErrorAs(t, err, &cbErr)
	return cbErr
}

func TestMakeCircuitBreaker_Success(t *testing.T) {
	t.Run("closed circuit passes every result through", func(t *testing.T) {
		h := newHarness(AnyError)
		for i := range 5 {
			assert.Equal(t, either.Right[error](i), h.call(either.Right[error](i)))
		}
		assert.Equal(t, 5, h.runs)
		assert.Equal(t, []string{"accept", "accept", "accept", "accept", "accept"}, h.metrics.take())
		assert.True(t, IsClosed(h.state()))
	})

	t.Run("construction does not run the computation nor touch the state", func(t *testing.T) {
		h := newHarness(AnyError)
		protected := pair.Tail(h.cb(pair.MakePair(h.ref, h.op(either.Left[int](errService)))))
		assert.Equal(t, 0, h.runs)
		assert.Empty(t, h.metrics.take())
		io.Run(protected)
		io.Run(protected)
		assert.Equal(t, 2, h.runs)
		assert.True(t, IsOpen(h.state()))
	})

	t.Run("cb keeps its environment", func(t *testing.T) {
		h := newHarness(AnyError)
		env := pair.MakePair(h.ref, h.op(either.Right[error](1)))
		assert.Equal(t, h.ref, pair.Head(pair.Head(h.cb(env))))
	})
}

func TestMakeCircuitBreaker_Failure(t *testing.T) {
	t.Run("errors are passed through unchanged while closed", func(t *testing.T) {
		h := newHarness(AnyError)
		assert.Equal(t, either.Left[int](errService), h.call(either.Left[int](errService)))
		assert.True(t, IsClosed(h.state()))
		assert.Equal(t, []string{"accept"}, h.metrics.take())
	})

	t.Run("open circuit rejects without running the computation", func(t *testing.T) {
		h := newHarness(AnyError)
		h.call(either.Left[int](errService))
		h.call(either.Left[int](errService))
		assert.Equal(t, []string{"accept", "accept", "open"}, h.metrics.take())

		for range 3 {
			cbErr := rejection(t, h.call(either.Right[error](1)))
			assert.Equal(t, testTime.Add(time.Second), cbErr.ResetAt)
		}
		assert.Equal(t, 2, h.runs)
		assert.Equal(t, []string{"reject", "reject", "reject"}, h.metrics.take())
	})
}

func TestMakeCircuitBreaker_StateMachine(t *testing.T) {
	h := newHarness(AnyError)

	// closed -> open after the threshold is reached
	h.call(either.Left[int](errService))
	assert.True(t, IsClosed(h.state()))
	h.call(either.Left[int](errService))
	open := openStateOf(t, h.state())
	assert.Equal(t, testTime, open.openedAt)
	assert.Equal(t, testTime.Add(time.Second), open.resetAt)
	assert.False(t, open.canaryRequest)
	assert.Equal(t, []string{"accept", "accept", "open"}, h.metrics.take())

	// the reset time itself does not admit a canary, only a later point in time does
	h.timer.Advance(time.Second)
	rejection(t, h.call(either.Right[error](1)))
	assert.Equal(t, []string{"reject"}, h.metrics.take())

	// open -> half-open -> open: a failing canary extends the open period
	h.timer.Advance(time.Millisecond)
	t1 := h.timer.Now()
	assert.Equal(t, either.Left[int](errService), h.call(either.Left[int](errService)))
	assert.Equal(t, 3, h.runs)
	open = openStateOf(t, h.state())
	assert.Equal(t, t1.Add(2*time.Second), open.resetAt)
	assert.False(t, open.canaryRequest)
	assert.Equal(t, uint(2), open.retryStatus.IterNumber)
	assert.Equal(t, []string{"canary", "open"}, h.metrics.take())

	cbErr := rejection(t, h.call(either.Right[error](1)))
	assert.Equal(t, t1.Add(2*time.Second), cbErr.ResetAt)
	assert.Equal(t, []string{"reject"}, h.metrics.take())

	// open -> half-open -> closed: a successful canary closes the circuit
	h.timer.Advance(2*time.Second + time.Millisecond)
	assert.Equal(t, either.Right[error](7), h.call(either.Right[error](7)))
	assert.True(t, IsClosed(h.state()))
	assert.Equal(t, []string{"canary", "close"}, h.metrics.take())

	// the failure tracking was reset: a single failure keeps the circuit closed
	h.call(either.Left[int](errService))
	assert.True(t, IsClosed(h.state()))
	assert.Equal(t, []string{"accept"}, h.metrics.take())

	// and the backoff starts from scratch when it opens again
	h.call(either.Left[int](errService))
	open = openStateOf(t, h.state())
	assert.Equal(t, h.timer.Now().Add(time.Second), open.resetAt)
	assert.Equal(t, []string{"accept", "open"}, h.metrics.take())
}

func TestMakeCircuitBreaker_EdgeCases(t *testing.T) {
	t.Run("ignored errors count like a success while closed", func(t *testing.T) {
		h := newHarness(ignoreClientErrors)
		for range 5 {
			assert.Equal(t, either.Left[int](errClient), h.call(either.Left[int](errClient)))
		}
		assert.True(t, IsClosed(h.state()))
		// a success in between resets the consecutive failure count
		h.call(either.Left[int](errService))
		h.call(either.Left[int](errClient))
		h.call(either.Left[int](errService))
		assert.True(t, IsClosed(h.state()))
		h.call(either.Left[int](errService))
		assert.True(t, IsOpen(h.state()))
	})

	t.Run("an ignored error of the canary closes the circuit", func(t *testing.T) {
		h := newHarness(ignoreClientErrors)
		h.call(either.Left[int](errService))
		h.call(either.Left[int](errService))
		h.metrics.take()
		h.timer.Advance(2 * time.Second)
		assert.Equal(t, either.Left[int](errClient), h.call(either.Left[int](errClient)))
		assert.True(t, IsClosed(h.state()))
		assert.Equal(t, []string{"canary", "close"}, h.metrics.take())
	})

	t.Run("exactly one canary is in flight", func(t *testing.T) {
		h := newHarness(AnyError)
		h.call(either.Left[int](errService))
		h.call(either.Left[int](errService))
		h.metrics.take()
		h.timer.Advance(2 * time.Second)

		var nested Either[error, int]
		canary := func() Either[error, int] {
			// a request that arrives while the canary is running is rejected
			nested = h.call(either.Right[error](0))
			assert.True(t, openStateOf(t, h.state()).canaryRequest)
			return either.Right[error](1)
		}
		res := io.Run(pair.Tail(h.cb(pair.MakePair(h.ref, ioe(canary)))))
		assert.Equal(t, either.Right[error](1), res)
		rejection(t, nested)
		assert.Equal(t, []string{"canary", "reject", "close"}, h.metrics.take())
	})

	t.Run("a canary that never reports back is replaced after its deadline", func(t *testing.T) {
		h := newHarness(AnyError)
		h.call(either.Left[int](errService))
		h.call(either.Left[int](errService))
		h.metrics.take()
		h.timer.Advance(2 * time.Second)
		t1 := h.timer.Now()

		panicking := ioe(func() Either[error, int] { panic("boom") })
		assert.Panics(t, func() { io.Run(pair.Tail(h.cb(pair.MakePair(h.ref, panicking)))) })
		open := openStateOf(t, h.state())
		assert.True(t, open.canaryRequest)
		assert.Equal(t, t1.Add(time.Second), open.resetAt)

		rejection(t, h.call(either.Right[error](1)))
		h.timer.Advance(time.Second + time.Millisecond)
		assert.Equal(t, either.Right[error](1), h.call(either.Right[error](1)))
		assert.True(t, IsClosed(h.state()))
		assert.Equal(t, []string{"canary", "reject", "canary", "close"}, h.metrics.take())
	})

	t.Run("an exhausted policy lets the next request be a canary immediately", func(t *testing.T) {
		h := newHarness(AnyError)
		h.ref = io.Run(MakeClosedIORef(MakeClosedStateCounter(1)))
		h.cb = makeIOEitherBreaker(h.timer, MakeClosedStateCounter(1), AnyError, retry.LimitRetries(0), h.metrics)
		h.call(either.Left[int](errService))
		open := openStateOf(t, h.state())
		assert.Equal(t, testTime, open.resetAt)
		h.timer.Advance(time.Nanosecond)
		h.call(either.Right[error](1))
		assert.True(t, IsClosed(h.state()))
		assert.Equal(t, []string{"accept", "open", "canary", "close"}, h.metrics.take())
	})

	t.Run("the initial state of the ref is used as is", func(t *testing.T) {
		h := newHarness(AnyError)
		h.ref = io.Run(MakeClosedIORef(MakeClosedStateCounter(2).AddError(testTime)))
		h.call(either.Left[int](errService))
		assert.True(t, IsOpen(h.state()))
	})
}

func TestMakeSingletonBreaker_Integration(t *testing.T) {
	t.Run("state persists across invocations and starts from an empty closed state", func(t *testing.T) {
		h := newHarness(AnyError)
		closed := MakeClosedStateCounter(2).AddError(testTime)
		breaker := MakeSingletonBreaker(
			makeIOEitherBreaker(h.timer, closed, AnyError, retry.ExponentialBackoff(time.Second), h.metrics),
			closed,
		)
		fail := h.op(either.Left[int](errService))

		// Empty resets the pre-recorded error, so the first failure keeps the circuit closed
		assert.Equal(t, either.Left[int](errService), io.Run(breaker(fail)))
		assert.Equal(t, []string{"accept"}, h.metrics.take())
		assert.Equal(t, either.Left[int](errService), io.Run(breaker(fail)))
		assert.Equal(t, []string{"accept", "open"}, h.metrics.take())
		rejection(t, io.Run(breaker(fail)))
		assert.Equal(t, 2, h.runs)
	})

	t.Run("independent singletons do not share state", func(t *testing.T) {
		h := newHarness(AnyError)
		closed := MakeClosedStateCounter(1)
		cb := makeIOEitherBreaker(h.timer, closed, AnyError, retry.ExponentialBackoff(time.Second), h.metrics)
		b1 := MakeSingletonBreaker(cb, closed)
		b2 := MakeSingletonBreaker(cb, closed)
		io.Run(b1(h.op(either.Left[int](errService))))
		rejection(t, io.Run(b1(h.op(either.Right[error](1)))))
		assert.Equal(t, either.Right[error](1), io.Run(b2(h.op(either.Right[error](1)))))
	})
}

func TestOpenStateLenses_Laws(t *testing.T) {
	eqOpen := EQ.FromStrictEquals[openState]()
	eqTime := EQ.FromEquals(time.Time.Equal)
	s := openState{openedAt: testTime, resetAt: testTime.Add(time.Second), retryStatus: retry.DefaultRetryStatus}
	LT.AssertLaws[openState](t, EQ.FromStrictEquals[bool](), eqOpen)(canaryRequestLens)(s, true)
	LT.AssertLaws[openState](t, EQ.FromStrictEquals[retry.RetryStatus](), eqOpen)(retryStatusLens)(s, retry.ApplyPolicy(retry.ConstantDelay(time.Second), s.retryStatus))
	LT.AssertLaws[openState](t, eqTime, eqOpen)(resetAtLens)(s, testTime.Add(time.Hour))
	LT.AssertLaws[openState](t, eqTime, eqOpen)(openedAtLens)(s, testTime.Add(time.Minute))
}
