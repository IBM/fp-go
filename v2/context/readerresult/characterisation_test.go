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

package readerresult

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	A "github.com/IBM/fp-go/v2/array"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioresult"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/result"
	R "github.com/IBM/fp-go/v2/retry"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

type charState struct {
	X int
	Y string
}

var (
	errChar = errors.New("char error")

	charXLens = common.MakeLens(
		func(s charState) int { return s.X },
		func(s charState, x int) charState { s.X = x; return s },
	)
)

func cancelledCtx(t *testing.T) context.Context {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

// counting returns a ReaderResult that counts its executions
func counting[A any](n *int, a A) ReaderResult[A] {
	return func(context.Context) Result[A] {
		countEffect(n)
		return result.Of(a)
	}
}

func TestArray_Success(t *testing.T) {
	ctx := t.Context()
	assert.Equal(t, result.Of([]int{2, 4, 6}), TraverseArray(F.Flow2(N.Mul(2), Of[int]))([]int{1, 2, 3})(ctx))
	assert.Equal(t, result.Of([]string{"0a", "1b"}), TraverseArrayWithIndex(func(i int, s string) ReaderResult[string] {
		return Of(strconv.Itoa(i) + s)
	})([]string{"a", "b"})(ctx))
	assert.Equal(t, result.Of([]int{1, 2}), SequenceArray([]ReaderResult[int]{Of(1), Of(2)})(ctx))
	assert.Equal(t, result.Of([]int(nil)), SequenceArray([]ReaderResult[int]{})(ctx))
}

func TestArray_Failure(t *testing.T) {
	ctx := t.Context()
	n := 0
	res := TraverseArray(func(i int) ReaderResult[int] {
		n++
		if i == 2 {
			return Left[int](errChar)
		}
		return Of(i)
	})([]int{1, 2, 3})(ctx)
	assert.Equal(t, result.Left[[]int](errChar), res)
	assert.Equal(t, result.Left[[]int](errChar), SequenceArray([]ReaderResult[int]{Of(1), Left[int](errChar)})(ctx))
	assert.Equal(t, result.Left[[]string](errChar), TraverseArrayWithIndex(func(i int, s string) ReaderResult[string] {
		return Left[string](errChar)
	})([]string{"a"})(ctx))
}

func TestArray_EdgeCases(t *testing.T) {
	// TraverseArray checks the context for every element
	ctx := cancelledCtx(t)
	executed := 0
	res := TraverseArray(func(i int) ReaderResult[int] {
		return counting(&executed, i)
	})([]int{1, 2})(ctx)
	assert.True(t, result.IsLeft(res))
	assert.Equal(t, 0, executed)
	// TraverseArray of Of == Of
	assert.Equal(t, Of([]int{1, 2})(t.Context()), TraverseArray(Of[int])([]int{1, 2})(t.Context()))
	// Sequence == Traverse(Identity)
	rs := A.From(Of(1), Of(2))
	assert.Equal(t, SequenceArray(rs)(t.Context()), TraverseArray(F.Identity[ReaderResult[int]])(rs)(t.Context()))
}

func TestBind_Success(t *testing.T) {
	ctx := t.Context()
	setX := func(x int) func(charState) charState { return func(s charState) charState { s.X = x; return s } }
	setY := func(y string) func(charState) charState { return func(s charState) charState { s.Y = y; return s } }

	res := F.Pipe4(
		Of(1),
		BindTo(func(x int) charState { return charState{X: x} }),
		Let(setY, func(s charState) string { return strconv.Itoa(s.X) }),
		LetTo(setX, 5),
		Bind(setX, func(s charState) ReaderResult[int] { return Of(s.X * 2) }),
	)(ctx)
	assert.Equal(t, result.Of(charState{X: 10, Y: "1"}), res)

	// Bind/Let == manual chain/map
	manual := F.Pipe1(
		Of(charState{X: 3}),
		Chain(func(s charState) ReaderResult[charState] {
			return Map(func(x int) charState { return setX(x)(s) })(Of(s.X + 1))
		}),
	)(ctx)
	viaBind := F.Pipe1(
		Of(charState{X: 3}),
		Bind(setX, func(s charState) ReaderResult[int] { return Of(s.X + 1) }),
	)(ctx)
	assert.Equal(t, manual, viaBind)
	assert.Equal(t, result.Of(charState{X: 4}), F.Pipe1(Of(charState{X: 3}), Let(setX, func(s charState) int { return s.X + 1 }))(ctx))
}

func TestBind_Lens(t *testing.T) {
	ctx := t.Context()
	prism := common.MakePrism(
		func(s charState) option.Option[int] { return option.Some(s.X) },
		func(x int) charState { return charState{X: x} },
	)
	assert.Equal(t, result.Of(charState{X: 7}), BindToP(prism)(Of(7))(ctx))
	assert.Equal(t, result.Of(charState{X: 9, Y: "y"}), ApSL(charXLens, Of(9))(Of(charState{Y: "y"}))(ctx))
	assert.Equal(t, result.Of(charState{X: 4}), BindL(charXLens, F.Flow2(N.Add(2), Of[int]))(Of(charState{X: 2}))(ctx))
	assert.Equal(t, result.Of(charState{X: 6}), LetL(charXLens, N.Mul(3))(Of(charState{X: 2}))(ctx))
	assert.Equal(t, result.Of(charState{X: 1}), LetToL(charXLens, 1)(Of(charState{X: 2}))(ctx))
	assert.Equal(t, result.Left[charState](errChar), ApSL(charXLens, Left[int](errChar))(Of(charState{}))(ctx))
}

func TestBind_EdgeCases(t *testing.T) {
	// Bind and BindL check the context before running the Kleisli result
	ctx := cancelledCtx(t)
	n := 0
	setX := func(x int) func(charState) charState { return func(s charState) charState { s.X = x; return s } }
	k := func(s charState) ReaderResult[int] { return counting(&n, s.X) }
	start := func(context.Context) Result[charState] { return result.Of(charState{}) }
	assert.True(t, result.IsLeft(Bind(setX, k)(start)(ctx)))
	assert.True(t, result.IsLeft(BindL(charXLens, func(x int) ReaderResult[int] { return counting(&n, x) })(start)(ctx)))
	assert.Equal(t, 0, n)
}

func TestFilterOrElse_Success(t *testing.T) {
	ctx := t.Context()
	f := FilterOrElse(N.MoreThan(0), func(int) error { return errChar })
	assert.Equal(t, result.Of(1), f(Of(1))(ctx))
	assert.Equal(t, result.Left[int](errChar), f(Of(-1))(ctx))
	other := errors.New("other")
	assert.Equal(t, result.Left[int](other), f(Left[int](other))(ctx))
}

func TestFlip_Success(t *testing.T) {
	ctx := t.Context()
	rr := Of(reader.Of[string](5))
	assert.Equal(t, result.Of(5), SequenceReader(rr)("x")(ctx))
	assert.Equal(t, result.Left[int](errChar), SequenceReader(Left[reader.Reader[string, int]](errChar))("x")(ctx))
	trav := TraverseReader(func(a int) reader.Reader[string, string] {
		return func(s string) string { return s + strconv.Itoa(a) }
	})
	assert.Equal(t, result.Of("x3"), trav(Of(3))("x")(ctx))
	assert.Equal(t, result.Left[string](errChar), trav(Left[int](errChar))("x")(ctx))
}

func TestFrom_Success(t *testing.T) {
	ctx := t.Context()
	assert.Equal(t, result.Of(0), From0(func(context.Context) (int, error) { return 0, nil })()(ctx))
	assert.Equal(t, result.Of(1), From1(func(_ context.Context, a int) (int, error) { return a, nil })(1)(ctx))
	assert.Equal(t, result.Of(3), From2(func(_ context.Context, a, b int) (int, error) { return a + b, nil })(1, 2)(ctx))
	assert.Equal(t, result.Of(6), From3(func(_ context.Context, a, b, c int) (int, error) { return a + b + c, nil })(1, 2, 3)(ctx))
	assert.Equal(t, result.Left[int](errChar), From1(func(context.Context, int) (int, error) { return 0, errChar })(1)(ctx))
}

func TestFrom_EdgeCases(t *testing.T) {
	// From* is lazy: the function only runs when the reader is executed
	n := 0
	rr := From1(func(_ context.Context, a int) (int, error) { n++; return a, nil })(1)
	assert.Equal(t, 0, n)
	rr(t.Context())
	rr(t.Context())
	assert.Equal(t, 2, n)
}

func TestProfunctor_Success(t *testing.T) {
	type key struct{}
	toCtx := func(s string) pair.Pair[context.CancelFunc, context.Context] {
		return pair.MakePair[context.CancelFunc](func() {}, context.WithValue(t.Context(), key{}, s))
	}
	get := func(ctx context.Context) Result[string] { return result.Of(ctx.Value(key{}).(string)) }
	assert.Equal(t, result.Of(3), Promap(toCtx, func(s string) int { return len(s) })(get)("abc"))
	assert.Equal(t, ProMap(toCtx, func(s string) int { return len(s) })(get)("ab"), Promap(toCtx, func(s string) int { return len(s) })(get)("ab"))
}

func TestMonadMapLeft_Success(t *testing.T) {
	ctx := t.Context()
	wrap := func(e error) error { return errors.Join(errChar, e) }
	other := errors.New("other")
	res := MonadMapLeft(Left[int](other), wrap)(ctx)
	assert.True(t, result.IsLeft(res))
	_, err := result.Unwrap(res)
	assert.ErrorIs(t, err, errChar)
	assert.ErrorIs(t, err, other)
	assert.Equal(t, result.Of(1), MonadMapLeft(Of(1), wrap)(ctx))
	assert.Equal(t, MapLeft[int](wrap)(Left[int](other))(ctx), MonadMapLeft(Left[int](other), wrap)(ctx))
}

func TestTapSLog_Success(t *testing.T) {
	ctx := t.Context()
	assert.Equal(t, result.Of(1), TapSLog[int]("msg")(Of(1))(ctx))
	assert.Equal(t, result.Left[int](errChar), TapSLog[int]("msg")(Left[int](errChar))(ctx))
}

func TestRetrying_Success(t *testing.T) {
	policy := R.Monoid.Concat(R.LimitRetries(5), R.ConstantDelay(time.Millisecond))
	attempts := 0
	action := func(R.RetryStatus) ReaderResult[int] {
		return func(context.Context) Result[int] {
			attempts++
			if attempts < 3 {
				return result.Left[int](errChar)
			}
			return result.Of(attempts)
		}
	}
	assert.Equal(t, result.Of(3), Retrying(policy, action, result.IsLeft[int])(t.Context()))
	assert.Equal(t, 3, attempts)
}

func TestRetrying_Failure(t *testing.T) {
	policy := R.Monoid.Concat(R.LimitRetries(2), R.ConstantDelay(time.Millisecond))
	attempts := 0
	action := func(R.RetryStatus) ReaderResult[int] {
		return func(context.Context) Result[int] {
			attempts++
			return result.Left[int](errChar)
		}
	}
	assert.Equal(t, result.Left[int](errChar), Retrying(policy, action, result.IsLeft[int])(t.Context()))
	assert.Equal(t, 3, attempts)
}

func TestRetrying_EdgeCases(t *testing.T) {
	// a cancelled context prevents the action from running
	policy := R.Monoid.Concat(R.LimitRetries(2), R.ConstantDelay(time.Millisecond))
	attempts := 0
	action := func(R.RetryStatus) ReaderResult[int] { return counting(&attempts, 1) }
	res := Retrying(policy, action, result.IsLeft[int])(cancelledCtx(t))
	assert.True(t, result.IsLeft(res))
	assert.Equal(t, 0, attempts)
}

func TestReadIO_Success(t *testing.T) {
	rr := func(ctx context.Context) Result[bool] { return result.Of(ctx != nil) }
	assert.Equal(t, result.Of(true), ReadIO[bool](io.Of(t.Context()))(rr)())
	assert.Equal(t, result.Of(true), ReadIOEither[bool](ioresult.Of(t.Context()))(rr)())
	assert.Equal(t, result.Of(true), ReadIOResult[bool](ioresult.Of(t.Context()))(rr)())
	assert.Equal(t, result.Left[bool](errChar), ReadIOResult[bool](ioresult.Left[context.Context](errChar))(rr)())
}

func TestTailRec_EdgeCases(t *testing.T) {
	// the Kleisli is applied eagerly to the initial value, but no reader runs before execution
	calls := 0
	runs := 0
	step := func(n int) ReaderResult[Trampoline[int, int]] {
		countEffect(&calls)
		return func(context.Context) Result[Trampoline[int, int]] {
			countEffect(&runs)
			if n == 0 {
				return result.Of(tailrec.Land[int](n))
			}
			return result.Of(tailrec.Bounce[int](n - 1))
		}
	}
	rr := TailRec(step)(2)
	assert.Equal(t, 1, calls)
	assert.Equal(t, 0, runs)
	assert.Equal(t, result.Of(0), rr(t.Context()))
	assert.Equal(t, 3, calls)
	assert.Equal(t, 3, runs)
	// a cancelled context short-circuits before the first step runs
	assert.True(t, result.IsLeft(rr(cancelledCtx(t))))
	assert.Equal(t, 3, runs)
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
