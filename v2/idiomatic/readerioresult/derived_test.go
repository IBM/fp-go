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
	"errors"
	"strconv"
	"sync"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerio"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

var errTest = errors.New("test error")

// run executes a computation with the environment 10 and returns its outcome as a Result.
func run[A any](m ReaderIOResult[int, A]) result.Result[A] {
	return result.TryCatchError(m(10)())
}

// logged returns a computation that appends name to log when executed and succeeds with a.
func logged[A any](log *[]string, name string, a A) ReaderIOResult[int, A] {
	return func(int) IOResult[A] {
		return func() (A, error) { recordEffect(log, name); return a, nil }
	}
}

// failing returns a computation that appends name to log when executed and fails with errTest.
func failing[A any](log *[]string, name string) ReaderIOResult[int, A] {
	return func(int) IOResult[A] {
		return func() (A, error) { recordEffect(log, name); var a A; return a, errTest }
	}
}

// add returns a Kleisli arrow that adds the environment to its input.
func add(a int) ReaderIOResult[int, int] {
	return Asks(N.Add(a))
}

func TestMapTo_Success(t *testing.T) {
	t.Run("MapTo replaces the value", func(t *testing.T) {
		assert.Equal(t, result.Of("x"), run(F.Pipe1(Of[int](1), MapTo[int, int]("x"))))
	})
	t.Run("MonadMapTo replaces the value", func(t *testing.T) {
		assert.Equal(t, result.Of("x"), run(MonadMapTo(Of[int](1), "x")))
	})
}

func TestMapTo_Failure(t *testing.T) {
	assert.Equal(t, result.Left[string](errTest), run(F.Pipe1(Left[int, int](errTest), MapTo[int, int]("x"))))
}

func TestFromIO_Success(t *testing.T) {
	assert.Equal(t, result.Of(3), run(FromIO[int, error](io.Of(3))))
}

func TestFromEither_Success(t *testing.T) {
	assert.Equal(t, result.Of(3), run(FromEither[int](either.Right[error](3))))
}

func TestFromEither_Failure(t *testing.T) {
	assert.Equal(t, result.Left[int](errTest), run(FromEither[int](either.Left[int](errTest))))
}

func TestLeftReader_Failure(t *testing.T) {
	assert.Equal(t, result.Left[int](errTest), run(LeftReader[int](reader.Of[int](errTest))))
}

func TestRightReader_Success(t *testing.T) {
	assert.Equal(t, result.Of(20), run(RightReader(N.Mul(2))))
	assert.Equal(t, result.Of(20), run(FromReader(N.Mul(2))))
}

func TestChainFirst_Success(t *testing.T) {
	t.Run("keeps the original value and uses the environment", func(t *testing.T) {
		var log []string
		k := func(a int) ReaderIOResult[int, string] { return logged(&log, strconv.Itoa(a), "ignored") }
		assert.Equal(t, result.Of(1), run(F.Pipe1(Of[int](1), ChainFirst(k))))
		assert.Equal(t, result.Of(1), run(F.Pipe1(Of[int](1), Tap(k))))
		assert.Equal(t, result.Of(1), run(MonadChainFirst(Of[int](1), k)))
		assert.Equal(t, result.Of(1), run(MonadTap(Of[int](1), k)))
		assert.Equal(t, []string{"1", "1", "1", "1"}, log)
	})
}

func TestChainFirst_Failure(t *testing.T) {
	t.Run("propagates the error of the second computation", func(t *testing.T) {
		var log []string
		k := func(int) ReaderIOResult[int, string] { return failing[string](&log, "k") }
		assert.Equal(t, result.Left[int](errTest), run(F.Pipe1(Of[int](1), ChainFirst(k))))
	})
	t.Run("short-circuits on a failed first computation", func(t *testing.T) {
		var log []string
		k := func(int) ReaderIOResult[int, string] { return logged(&log, "k", "") }
		assert.Equal(t, result.Left[int](errTest), run(F.Pipe1(Left[int, int](errTest), Tap(k))))
		assert.Empty(t, log)
	})
}

func TestChainEitherK_Success(t *testing.T) {
	parse := result.Eitherize1(strconv.Atoi)
	assert.Equal(t, result.Of(42), run(F.Pipe1(Of[int]("42"), ChainEitherK[int](parse))))
	assert.Equal(t, result.Of(42), run(MonadChainEitherK(Of[int]("42"), parse)))
	assert.Equal(t, result.Of("42"), run(F.Pipe1(Of[int]("42"), ChainFirstEitherK[int](parse))))
	assert.Equal(t, result.Of("42"), run(F.Pipe1(Of[int]("42"), TapEitherK[int](parse))))
	assert.Equal(t, result.Of("42"), run(MonadChainFirstEitherK(Of[int]("42"), parse)))
	assert.Equal(t, result.Of("42"), run(MonadTapEitherK(Of[int]("42"), parse)))
}

func TestChainEitherK_Failure(t *testing.T) {
	fail := F.Constant1[string](either.Left[int](errTest))
	assert.Equal(t, result.Left[int](errTest), run(F.Pipe1(Of[int]("x"), ChainEitherK[int](fail))))
	assert.Equal(t, result.Left[string](errTest), run(F.Pipe1(Of[int]("x"), ChainFirstEitherK[int](fail))))
	assert.Equal(t, result.Left[string](errTest), run(MonadTapEitherK(Of[int]("x"), fail)))
}

func TestFilterOrElse_Success(t *testing.T) {
	onFalse := F.Constant1[int](errTest)
	assert.Equal(t, result.Of(5), run(F.Pipe1(Of[int](5), FilterOrElse[int](N.MoreThan(0), onFalse))))
}

func TestFilterOrElse_Failure(t *testing.T) {
	onFalse := F.Constant1[int](errTest)
	assert.Equal(t, result.Left[int](errTest), run(F.Pipe1(Of[int](-5), FilterOrElse[int](N.MoreThan(0), onFalse))))
	assert.Equal(t, result.Left[int](errors.New("x")), run(F.Pipe1(Left[int, int](errors.New("x")), FilterOrElse[int](N.MoreThan(0), onFalse))))
}

func TestChainReaderK_Success(t *testing.T) {
	k := func(a int) Reader[int, int] { return N.Add(a) }
	assert.Equal(t, result.Of(11), run(F.Pipe1(Of[int](1), ChainReaderK(k))))
	assert.Equal(t, result.Of(11), run(MonadChainReaderK(Of[int](1), k)))
	assert.Equal(t, result.Of(1), run(F.Pipe1(Of[int](1), ChainFirstReaderK(k))))
	assert.Equal(t, result.Of(1), run(F.Pipe1(Of[int](1), TapReaderK(k))))
	assert.Equal(t, result.Of(1), run(MonadChainFirstReaderK(Of[int](1), k)))
	assert.Equal(t, result.Of(1), run(MonadTapReaderK(Of[int](1), k)))
}

func TestChainReaderK_Failure(t *testing.T) {
	called := false
	k := func(a int) Reader[int, int] { called = true; return N.Add(a) }
	assert.Equal(t, result.Left[int](errTest), run(F.Pipe1(Left[int, int](errTest), ChainReaderK(k))))
	assert.Equal(t, result.Left[int](errTest), run(F.Pipe1(Left[int, int](errTest), TapReaderK(k))))
	assert.False(t, called)
}

func TestChainReaderIOK_Success(t *testing.T) {
	var log []string
	k := func(a int) ReaderIO[int, int] {
		return func(r int) IO[int] {
			return func() int { recordEffect(&log, strconv.Itoa(a+r)); return a + r }
		}
	}
	assert.Equal(t, result.Of(11), run(F.Pipe1(Of[int](1), ChainReaderIOK(k))))
	assert.Equal(t, result.Of(11), run(MonadChainReaderIOK(Of[int](1), k)))
	assert.Equal(t, result.Of(1), run(F.Pipe1(Of[int](1), ChainFirstReaderIOK(k))))
	assert.Equal(t, result.Of(1), run(F.Pipe1(Of[int](1), TapReaderIOK(k))))
	assert.Equal(t, result.Of(1), run(MonadChainFirstReaderIOK(Of[int](1), k)))
	assert.Equal(t, result.Of(1), run(MonadTapReaderIOK(Of[int](1), k)))
	assert.Equal(t, []string{"11", "11", "11", "11", "11", "11"}, log)
}

func TestChainReaderIOK_Failure(t *testing.T) {
	called := false
	k := func(a int) ReaderIO[int, int] { called = true; return readerio.Of[int](a) }
	assert.Equal(t, result.Left[int](errTest), run(F.Pipe1(Left[int, int](errTest), ChainReaderIOK(k))))
	assert.Equal(t, result.Left[int](errTest), run(F.Pipe1(Left[int, int](errTest), TapReaderIOK(k))))
	assert.False(t, called)
}

func TestChainIOK_Success(t *testing.T) {
	var log []string
	k := func(a int) IO[string] {
		return func() string { recordEffect(&log, strconv.Itoa(a)); return strconv.Itoa(a) }
	}
	assert.Equal(t, result.Of("1"), run(F.Pipe1(Of[int](1), ChainIOK[int](k))))
	assert.Equal(t, result.Of("1"), run(MonadChainIOK(Of[int](1), k)))
	assert.Equal(t, result.Of(1), run(F.Pipe1(Of[int](1), ChainFirstIOK[int](k))))
	assert.Equal(t, result.Of(1), run(F.Pipe1(Of[int](1), TapIOK[int](k))))
	assert.Equal(t, result.Of(1), run(MonadChainFirstIOK(Of[int](1), k)))
	assert.Equal(t, result.Of(1), run(MonadTapIOK(Of[int](1), k)))
	assert.Equal(t, []string{"1", "1", "1", "1", "1", "1"}, log)
}

func TestChainIOK_Failure(t *testing.T) {
	called := false
	k := func(a int) IO[int] { called = true; return io.Of(a) }
	assert.Equal(t, result.Left[int](errTest), run(F.Pipe1(Left[int, int](errTest), ChainIOK[int](k))))
	assert.Equal(t, result.Left[int](errTest), run(F.Pipe1(Left[int, int](errTest), TapIOK[int](k))))
	assert.False(t, called)
}

func TestAp_Success(t *testing.T) {
	fab := Asks(func(r int) func(int) int { return N.Add(r) })
	assert.Equal(t, result.Of(11), run(F.Pipe1(fab, Ap[int](Of[int](1)))))
	assert.Equal(t, result.Of(11), run(MonadAp(fab, Of[int](1))))
	assert.Equal(t, result.Of(11), run(MonadApSeq(fab, Of[int](1))))
	assert.Equal(t, result.Of(11), run(MonadApPar(fab, Of[int](1))))
}

func TestAp_Failure(t *testing.T) {
	fab := Of[int](N.Add(1))
	assert.Equal(t, result.Left[int](errTest), run(MonadApSeq(fab, Left[int, int](errTest))))
	assert.Equal(t, result.Left[int](errTest), run(MonadApPar(fab, Left[int, int](errTest))))
	assert.Equal(t, result.Left[int](errTest), run(MonadApSeq(Left[int, func(int) int](errTest), Of[int](1))))
	assert.Equal(t, result.Left[int](errTest), run(MonadApPar(Left[int, func(int) int](errTest), Of[int](1))))
}

func TestApSeq_EdgeCases(t *testing.T) {
	t.Run("runs the function effect before the value effect", func(t *testing.T) {
		var log []string
		fab := logged(&log, "fab", N.Add(1))
		fa := logged(&log, "fa", 1)
		assert.Equal(t, result.Of(2), run(MonadApSeq(fab, fa)))
		assert.Equal(t, []string{"fab", "fa"}, log)
	})
	t.Run("short-circuits on a failed function effect", func(t *testing.T) {
		var log []string
		fab := failing[func(int) int](&log, "fab")
		fa := logged(&log, "fa", 1)
		assert.Equal(t, result.Left[int](errTest), run(MonadApSeq(fab, fa)))
		assert.Equal(t, []string{"fab"}, log)
	})
	t.Run("reads the environment of the function before the value", func(t *testing.T) {
		var log []string
		fab := func(r int) IOResult[func(int) int] { recordEffect(&log, "rfab"); return Of[int](N.Add(r))(r) }
		fa := func(r int) IOResult[int] { recordEffect(&log, "rfa"); return Of[int](r)(r) }
		assert.Equal(t, result.Of(20), run(MonadAp(fab, fa)))
		assert.Equal(t, result.Of(20), run(F.Pipe1(fab, Ap[int](fa))))
		assert.Equal(t, []string{"rfab", "rfa", "rfab", "rfa"}, log)
	})
}

func TestFlap_Success(t *testing.T) {
	fab := Of[int](N.Mul(3))
	assert.Equal(t, result.Of(6), run(F.Pipe1(fab, Flap[int, int](2))))
	assert.Equal(t, result.Of(6), run(MonadFlap(fab, 2)))
}

func TestFlap_Failure(t *testing.T) {
	assert.Equal(t, result.Left[int](errTest), run(MonadFlap(Left[int, func(int) int](errTest), 2)))
}

func TestPromap_Success(t *testing.T) {
	m := Asks(N.Mul(2))
	assert.Equal(t, result.Of("40"), run(Promap(N.Mul(2), strconv.Itoa)(m)))
}

func TestLaziness_EdgeCases(t *testing.T) {
	t.Run("construction does not run effects", func(t *testing.T) {
		var log []string
		m := logged(&log, "m", 1)
		k := func(a int) ReaderIOResult[int, int] { return logged(&log, "k", a) }
		_ = F.Pipe5(
			m,
			Chain(k),
			ChainFirst(k),
			Map[int](N.Add(1)),
			ChainIOK[int](io.Of[int]),
			ChainLeft(F.Constant1[error](m)),
		)
		_ = MonadAp(Of[int](N.Add(1)), m)
		_ = ReadIO[int](func() int { recordEffect(&log, "env"); return 1 })(m)
		_ = ReadIOResult[int](func() (int, error) { recordEffect(&log, "env"); return 1, nil })(m)
		assert.Empty(t, log)
	})
	t.Run("applying the environment does not run effects", func(t *testing.T) {
		var log []string
		m := logged(&log, "m", 1)
		k := func(a int) ReaderIOResult[int, int] { return logged(&log, "k", a) }
		_ = F.Pipe2(m, Chain(k), ChainFirst(k))(10)
		_ = MonadApSeq(Of[int](N.Add(1)), m)(10)
		assert.Empty(t, log)
	})
	t.Run("effects run exactly once per execution in order", func(t *testing.T) {
		var log []string
		m := logged(&log, "m", 1)
		k1 := func(a int) ReaderIOResult[int, int] { return logged(&log, "k1", a+1) }
		k2 := func(a int) ReaderIOResult[int, int] { return logged(&log, "k2", a+1) }
		assert.Equal(t, result.Of(2), run(F.Pipe2(m, Chain(k1), ChainFirst(k2))))
		assert.Equal(t, []string{"m", "k1", "k2"}, log)
	})
	t.Run("chain short-circuits on error", func(t *testing.T) {
		var log []string
		k := func(a int) ReaderIOResult[int, int] { return logged(&log, "k", a) }
		assert.Equal(t, result.Left[int](errTest), run(F.Pipe2(failing[int](&log, "m"), Chain(k), Map[int](N.Add(1)))))
		assert.Equal(t, []string{"m"}, log)
	})
	t.Run("ReadIO runs the environment effect once at execution time", func(t *testing.T) {
		n := 0
		env := func() int { n++; return 10 }
		io := ReadIO[int](env)(Asks(N.Mul(2)))
		assert.Equal(t, 0, n)
		v, err := io()
		assert.NoError(t, err)
		assert.Equal(t, 20, v)
		assert.Equal(t, 1, n)
	})
	t.Run("ReadIOResult does not run the computation on a failed environment", func(t *testing.T) {
		var log []string
		_, err := ReadIOResult[int](func() (int, error) { return 0, errTest })(logged(&log, "m", 1))()
		assert.Equal(t, errTest, err)
		assert.Empty(t, log)
	})
}

func TestChain_Integration(t *testing.T) {
	t.Run("all steps see the same environment", func(t *testing.T) {
		assert.Equal(t, result.Of(31), run(F.Pipe3(Of[int](1), Chain(add), Chain(add), Chain(add))))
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
