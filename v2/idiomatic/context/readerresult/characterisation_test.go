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

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

var errChar = errors.New("char error")

func cancelledCtx() context.Context {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errChar)
	return ctx
}

// counting returns a ReaderResult that counts its executions.
func counting[A any](n *int, a A, err error) ReaderResult[A] {
	return func(_ context.Context) (A, error) {
		countEffect(n)
		return a, err
	}
}

func TestReaderConstructors_Success(t *testing.T) {
	ctx := context.Background()
	v, err := RightReader(F.Constant1[context.Context](3))(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 3, v)

	_, err = LeftReader[int, any](F.Constant1[context.Context](errChar))(ctx)
	assert.Equal(t, errChar, err)
}

func TestFromPredicate_Success(t *testing.T) {
	ctx := context.Background()
	k := FromPredicate(N.MoreThan(0), func(int) error { return errChar })
	v, err := k(1)(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 1, v)
	_, err = k(-1)(ctx)
	assert.Equal(t, errChar, err)
	_, err = k(1)(cancelledCtx())
	assert.Equal(t, errChar, err)
}

func TestFilterOrElse_Success(t *testing.T) {
	ctx := context.Background()
	op := FilterOrElse(N.MoreThan(0), func(int) error { return errChar })
	v, err := op(Of(2))(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 2, v)
	_, err = op(Of(-2))(ctx)
	assert.Equal(t, errChar, err)
	other := errors.New("other")
	_, err = op(Left[int](other))(ctx)
	assert.Equal(t, other, err)
}

func TestFoldGetOrElse_Success(t *testing.T) {
	ctx := context.Background()
	fold := Fold(
		func(e error) Reader[context.Context, string] {
			return F.Constant1[context.Context]("left:" + e.Error())
		},
		func(a int) Reader[context.Context, string] { return F.Constant1[context.Context](strconv.Itoa(a)) },
	)
	assert.Equal(t, "1", fold(Of(1))(ctx))
	assert.Equal(t, "left:char error", fold(Left[int](errChar))(ctx))

	get := GetOrElse(func(error) Reader[context.Context, int] { return F.Constant1[context.Context](-1) })
	assert.Equal(t, 5, get(Of(5))(ctx))
	assert.Equal(t, -1, get(Left[int](errChar))(ctx))
}

func TestOrElseOrLeft_Success(t *testing.T) {
	ctx := context.Background()
	calls := 0
	rec := OrElse(func(error) ReaderResult[int] { return counting(&calls, 7, nil) })
	v, err := rec(Of(1))(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 1, v)
	assert.Equal(t, 0, calls)
	v, err = rec(Left[int](errors.New("x")))(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 7, v)
	assert.Equal(t, 1, calls)

	wrapped := errors.New("wrapped")
	ol := OrLeft[int](func(error) Reader[context.Context, error] { return F.Constant1[context.Context](wrapped) })
	_, err = ol(Left[int](errChar))(ctx)
	assert.Equal(t, wrapped, err)
	v, err = ol(Of(3))(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 3, v)
}

func TestOrElse_EdgeCases(t *testing.T) {
	// the handler does not run on a cancelled context
	calls := 0
	rec := OrElse(func(error) ReaderResult[int] { return counting(&calls, 7, nil) })
	_, err := rec(Left[int](errors.New("x")))(cancelledCtx())
	assert.Equal(t, errChar, err)
	assert.Equal(t, 0, calls)
}

func TestChainK_Success(t *testing.T) {
	ctx := context.Background()
	toStr := func(a int) E.Either[error, string] { return E.Right[error](strconv.Itoa(a)) }
	v, err := MonadChainEitherK(Of(4), toStr)(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "4", v)
	v, err = ChainEitherK(toStr)(Of(5))(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "5", v)
	_, err = ChainEitherK(toStr)(Left[int](errChar))(ctx)
	assert.Equal(t, errChar, err)

	parse := func(s string) (int, error) { return strconv.Atoi(s) }
	n, err := MonadChainReaderK(Of("12"), parse)(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 12, n)
	_, err = ChainReaderK(parse)(Of("x"))(ctx)
	assert.Error(t, err)
}

func TestBiMapMapLeft_Success(t *testing.T) {
	ctx := context.Background()
	wrapped := errors.New("wrapped")
	toWrapped := func(error) error { return wrapped }
	v, err := MonadBiMap(Of(2), toWrapped, strconv.Itoa)(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "2", v)
	_, err = BiMap(toWrapped, strconv.Itoa)(Left[int](errChar))(ctx)
	assert.Equal(t, wrapped, err)

	_, err = MonadMapLeft(Left[int](errChar), toWrapped)(ctx)
	assert.Equal(t, wrapped, err)
	n, err := MapLeft[int](toWrapped)(Of(9))(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 9, n)
}

func TestFlap_Success(t *testing.T) {
	ctx := context.Background()
	v, err := MonadFlap(Of(N.Mul(2)), 21)(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 42, v)
	v, err = Flap[int](4)(Of(N.Add(1)))(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 5, v)
	_, err = Flap[int](4)(Left[func(int) int](errChar))(ctx)
	assert.Equal(t, errChar, err)
}

func TestAlt_Success(t *testing.T) {
	ctx := context.Background()
	calls := 0
	second := func() ReaderResult[int] { return counting(&calls, 2, nil) }
	v, err := MonadAlt(Of(1), second)(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 1, v)
	assert.Equal(t, 0, calls)
	v, err = Alt(second)(Left[int](errChar))(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 2, v)
	assert.Equal(t, 1, calls)
}

func TestSequenceTraverseReader_Success(t *testing.T) {
	ctx := context.Background()
	v, err := SequenceReader(Of(strconv.Itoa))(3)(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "3", v)
	_, err = SequenceReader(Left[Reader[int, string]](errChar))(3)(ctx)
	assert.Equal(t, errChar, err)
	_, err = SequenceReader(Of(strconv.Itoa))(3)(cancelledCtx())
	assert.Equal(t, errChar, err)

	tr := TraverseReader(func(a int) Reader[string, string] {
		return func(s string) string { return s + strconv.Itoa(a) }
	})
	s, err := tr(Of(1))("x")(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "x1", s)
}

func TestPromapCurry3_Success(t *testing.T) {
	ctx := context.Background()
	v, err := Promap(func(c context.Context) (context.Context, context.CancelFunc) {
		return context.WithCancel(c)
	}, strconv.Itoa)(Of(8))(ctx)
	assert.NoError(t, err)
	assert.Equal(t, "8", v)

	sum := Curry3(func(_ context.Context, a, b, c int) (int, error) { return a + b + c, nil })
	n, err := sum(1)(2)(3)(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 6, n)
}

func TestWithValue_Success(t *testing.T) {
	type key struct{}
	v, err := WithValue[string](key{}, "val")(F.Pipe1(
		AskValue[string](key{}),
		Map(O.GetOrElse(F.Constant("none"))),
	))(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, "val", v)
}

func TestLocal_EdgeCases(t *testing.T) {
	// the context transformation does not run on a cancelled context
	calls, cancels, runs := 0, 0, 0
	local := Local[int](func(c context.Context) (context.Context, context.CancelFunc) {
		countEffect(&calls)
		return c, func() { cancels++ }
	})
	rr := local(counting(&runs, 1, nil))
	assert.Equal(t, 0, calls)
	_, err := rr(cancelledCtx())
	assert.Equal(t, errChar, err)
	assert.Equal(t, 0, calls)
	assert.Equal(t, 0, runs)

	v, err := rr(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 1, v)
	assert.Equal(t, 1, calls)
	assert.Equal(t, 1, cancels)
	assert.Equal(t, 1, runs)
}

func TestMonadAp_EdgeCases(t *testing.T) {
	// nothing runs on a cancelled context, each side runs exactly once otherwise
	fabRuns, faRuns := 0, 0
	ap := MonadAp(counting(&fabRuns, N.Add(1), nil), counting(&faRuns, 1, nil))
	assert.Equal(t, 0, fabRuns+faRuns)
	_, err := ap(cancelledCtx())
	assert.Equal(t, errChar, err)
	assert.Equal(t, 0, fabRuns+faRuns)
	v, err := ap(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 2, v)
	assert.Equal(t, 1, fabRuns)
	assert.Equal(t, 1, faRuns)

	// the function error wins when both fail
	other := errors.New("other")
	_, err = MonadAp(Left[func(int) int](errChar), Left[int](other))(context.Background())
	assert.Equal(t, errChar, err)
}

func TestTailRec_EdgeCases(t *testing.T) {
	// the first step is constructed eagerly, but nothing runs before execution
	steps := 0
	countdown := TailRec(func(n int) ReaderResult[Trampoline[int, int]] {
		return func(_ context.Context) (Trampoline[int, int], error) {
			steps++
			if n <= 0 {
				return tailrec.Land[int](steps), nil
			}
			return tailrec.Bounce[int](n - 1), nil
		}
	})
	rr := countdown(3)
	assert.Equal(t, 0, steps)
	v, err := rr(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 4, v)

	steps = 0
	_, err = rr(cancelledCtx())
	assert.Equal(t, errChar, err)
	assert.Equal(t, 0, steps)
}

func TestChainFirstAndMapChain_Integration(t *testing.T) {
	ctx := context.Background()
	// Map == Chain ∘ Of
	for i := range 3 {
		m, err1 := Map(strconv.Itoa)(Of(i))(ctx)
		c, err2 := Chain(F.Flow2(strconv.Itoa, Of[string]))(Of(i))(ctx)
		assert.Equal(t, m, c)
		assert.Equal(t, err1, err2)
	}
	// Chain short-circuits on error
	calls := 0
	_, err := Chain(func(int) ReaderResult[int] { return counting(&calls, 1, nil) })(Left[int](errChar))(ctx)
	assert.Equal(t, errChar, err)
	assert.Equal(t, 0, calls)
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
