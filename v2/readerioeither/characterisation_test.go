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

package readerioeither

import (
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/internal/common"
	"github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	"github.com/IBM/fp-go/v2/lazy"
	N "github.com/IBM/fp-go/v2/number"
	R "github.com/IBM/fp-go/v2/reader"
	RE "github.com/IBM/fp-go/v2/readereither"
	RIO "github.com/IBM/fp-go/v2/readerio"
	RO "github.com/IBM/fp-go/v2/readeroption"
	"github.com/IBM/fp-go/v2/retry"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

// tracer records the order in which reader and IO stages are executed.
type tracer struct {
	mu     sync.Mutex
	events []string
}

func (t *tracer) add(e string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.events = append(t.events, e)
}

func (t *tracer) get() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.events)
}

// probe returns a ReaderIOEither that records "name:r" when the environment is supplied
// and "name:io" when the IO is executed, then yields e.
func probe[A any](tr *tracer, name string, e Either[string, A]) ReaderIOEither[int, string, A] {
	return func(r int) IOEither[string, A] {
		tr.add(name + ":r")
		return func() Either[string, A] {
			tr.add(name + ":io")
			return e
		}
	}
}

type point struct {
	X int
}

var pointX = L.MakeLens(
	func(p point) int { return p.X },
	func(p point, x int) point { p.X = x; return p },
)

func TestReduceArray_Success(t *testing.T) {
	as := []ReaderIOEither[int, string, int]{Of[int, string](1), Of[int, string](2), Ask[int, string]()}
	sum := func(b, a int) int { return b + a }

	assert.Equal(t, E.Right[string](13), MonadReduceArray(as, sum, 0)(10)())
	assert.Equal(t, E.Right[string](13), ReduceArray[int, string](sum, 0)(as)(10)())
	assert.Equal(t, E.Right[string](13), MonadReduceArrayM(as, N.MonoidSum[int]())(10)())
	assert.Equal(t, E.Right[string](13), ReduceArrayM[int, string](N.MonoidSum[int]())(as)(10)())

	trfrm := func(s string) ReaderIOEither[int, string, int] {
		return F.Pipe1(Ask[int, string](), Map[int, string](N.Add(len(s))))
	}
	strs := []string{"a", "bb"}
	assert.Equal(t, E.Right[string](23), MonadTraverseReduceArray(strs, trfrm, sum, 0)(10)())
	assert.Equal(t, E.Right[string](23), TraverseReduceArray(trfrm, sum, 0)(strs)(10)())
	assert.Equal(t, E.Right[string](23), MonadTraverseReduceArrayM(strs, trfrm, N.MonoidSum[int]())(10)())
	assert.Equal(t, E.Right[string](23), TraverseReduceArrayM(trfrm, N.MonoidSum[int]())(strs)(10)())
}

func TestReduceArray_Failure(t *testing.T) {
	tr := &tracer{}
	as := []ReaderIOEither[int, string, int]{
		probe(tr, "a", E.Right[string](1)),
		probe(tr, "b", E.Left[int]("boom")),
		probe(tr, "c", E.Right[string](3)),
	}
	assert.Equal(t, E.Left[int]("boom"), MonadReduceArray(as, func(b, a int) int { return b + a }, 0)(0)())
}

func TestReduceArray_EdgeCases(t *testing.T) {
	assert.Equal(t, E.Right[string](7), ReduceArray[int, string](func(b, a int) int { return b + a }, 7)(nil)(0)())
}

func TestLensDoNotation_Success(t *testing.T) {
	start := Of[int, string](point{X: 1})

	assert.Equal(t, E.Right[string](point{X: 5}), ApSL(pointX, Ask[int, string]())(start)(5)())
	assert.Equal(t, E.Right[string](point{X: 6}), BindL(pointX, func(x int) ReaderIOEither[int, string, int] {
		return Asks[string](N.Add(x))
	})(start)(5)())
	assert.Equal(t, E.Right[string](point{X: 2}), LetL[int, string](pointX, N.Mul(2))(start)(0)())
	assert.Equal(t, E.Right[string](point{X: 9}), LetToL[int, string](pointX, 9)(start)(0)())
}

func TestBindVariants_Success(t *testing.T) {
	start := Of[int, string](1)
	set := F.Curry2(func(b, _ int) int { return b })

	assert.Equal(t, E.Right[string](2), BindIOEitherK[int](set, F.Flow2(N.Add(1), IOE.Of[string, int]))(start)(0)())
	assert.Equal(t, E.Right[string](3), BindIOK[int, string](set, F.Flow2(N.Add(2), io.Of[int]))(start)(0)())
	assert.Equal(t, E.Right[string](11), BindReaderK[string](set, func(s int) Reader[int, int] { return N.Add(s) })(start)(10)())
	assert.Equal(t, E.Right[string](12), BindReaderIOK[string](set, func(s int) ReaderIO[int, int] {
		return RIO.Asks(N.Add(s + 1))
	})(start)(10)())
	assert.Equal(t, E.Right[string](4), BindEitherK[int](set, F.Flow2(N.Add(3), E.Of[string, int]))(start)(0)())

	pstart := Of[int, string](point{X: 1})
	assert.Equal(t, E.Right[string](point{X: 2}), BindIOEitherKL[int](pointX, F.Flow2(N.Add(1), IOE.Of[string, int]))(pstart)(0)())
	assert.Equal(t, E.Right[string](point{X: 3}), BindIOKL[int, string](pointX, F.Flow2(N.Add(2), io.Of[int]))(pstart)(0)())
	assert.Equal(t, E.Right[string](point{X: 11}), BindReaderKL[string](pointX, func(s int) Reader[int, int] { return N.Add(s) })(pstart)(10)())
	assert.Equal(t, E.Right[string](point{X: 12}), BindReaderIOKL[string](pointX, func(s int) ReaderIO[int, int] {
		return RIO.Asks(N.Add(s + 1))
	})(pstart)(10)())
}

func TestBindVariants_Failure(t *testing.T) {
	set := F.Curry2(func(b, _ int) int { return b })
	called := false
	f := func(int) IOEither[string, int] { called = true; return IOE.Of[string](0) }

	assert.Equal(t, E.Left[int]("e"), BindIOEitherK[int](set, f)(Left[int, int]("e"))(0)())
	assert.False(t, called)
	assert.Equal(t, E.Left[int]("x"), BindEitherK[int](set, F.Constant1[int](E.Left[int]("x")))(Of[int, string](1))(0)())
}

func TestApVariants_Success(t *testing.T) {
	start := Of[int, string](1)
	set := F.Curry2(func(b, _ int) int { return b })

	assert.Equal(t, E.Right[string](2), ApIOEitherS[int](set, IOE.Of[string](2))(start)(0)())
	assert.Equal(t, E.Right[string](3), ApIOS[int, string](set, io.Of(3))(start)(0)())
	assert.Equal(t, E.Right[string](10), ApReaderS[int, string](set, R.Ask[int]())(start)(10)())
	assert.Equal(t, E.Right[string](10), ApReaderIOS[int, string](set, RIO.Ask[int]())(start)(10)())
	assert.Equal(t, E.Right[string](4), ApEitherS[int](set, E.Of[string](4))(start)(0)())

	pstart := Of[int, string](point{X: 1})
	assert.Equal(t, E.Right[string](point{X: 2}), ApIOEitherSL[int](pointX, IOE.Of[string](2))(pstart)(0)())
	assert.Equal(t, E.Right[string](point{X: 3}), ApIOSL[int, string](pointX, io.Of(3))(pstart)(0)())
	assert.Equal(t, E.Right[string](point{X: 10}), ApReaderSL[int, string](pointX, R.Ask[int]())(pstart)(10)())
	assert.Equal(t, E.Right[string](point{X: 10}), ApReaderIOSL[int, string](pointX, RIO.Ask[int]())(pstart)(10)())
	assert.Equal(t, E.Right[string](point{X: 4}), ApEitherSL[int](pointX, E.Of[string](4))(pstart)(0)())
}

func TestApVariants_Failure(t *testing.T) {
	set := F.Curry2(func(b, _ int) int { return b })
	assert.Equal(t, E.Left[int]("e"), ApIOEitherS[int](set, IOE.Left[int]("e"))(Of[int, string](1))(0)())
	assert.Equal(t, E.Left[int]("s"), ApIOEitherS[int](set, IOE.Left[int]("e"))(Left[int, int]("s"))(0)())
	assert.Equal(t, E.Left[point]("e"), ApEitherSL[int](pointX, E.Left[int]("e"))(Of[int, string](point{}))(0)())
}

func TestConsumer_Success(t *testing.T) {
	var seen []int
	c := func(a int) { recordEffect(&seen, a) }

	assert.Equal(t, E.Right[string](F.VOID), ChainConsumer[int, string](c)(Of[int, string](1))(0)())
	assert.Equal(t, E.Right[string](2), ChainFirstConsumer[int, string](c)(Of[int, string](2))(0)())
	assert.Equal(t, E.Left[int]("e"), ChainFirstConsumer[int, string](c)(Left[int, int]("e"))(0)())
	assert.Equal(t, []int{1, 2}, seen)
}

func TestPromap_Success(t *testing.T) {
	g := Promap[int, string](S.Size, strconv.Itoa)(Ask[int, string]())
	assert.Equal(t, E.Right[string]("3"), g("abc")())
}

func TestFromReaderOption_Success(t *testing.T) {
	f := FromReaderOption[int, int](lazy.Of("none"))
	assert.Equal(t, E.Right[string](3), f(RO.Asks(F.Identity[int]))(3)())
	assert.Equal(t, E.Left[int]("none"), f(RO.None[int, int]())(3)())
}

func TestFromReaderIO_Success(t *testing.T) {
	assert.Equal(t, E.Right[string](3), FromReaderIO[string](RIO.Ask[int]())(3)())
}

func TestTapAliases_Success(t *testing.T) {
	var seen []string
	rec := func(s string) func(int) ReaderIOEither[int, string, string] {
		return func(a int) ReaderIOEither[int, string, string] {
			recordEffect(&seen, s)
			return Of[int, string](s)
		}
	}
	start := Of[int, string](1)

	assert.Equal(t, E.Right[string](1), MonadTap(start, rec("t1"))(0)())
	assert.Equal(t, E.Right[string](1), Tap(rec("t2"))(start)(0)())
	assert.Equal(t, E.Right[string](1), MonadTapEitherK(start, F.Constant1[int](E.Of[string]("x")))(0)())
	assert.Equal(t, E.Right[string](1), TapEitherK[int](F.Constant1[int](E.Of[string]("x")))(start)(0)())
	assert.Equal(t, E.Left[int]("y"), TapEitherK[int](F.Constant1[int](E.Left[string]("y")))(start)(0)())
	assert.Equal(t, E.Right[string](1), MonadTapIOK(start, F.Constant1[int](io.Of("x")))(0)())
	assert.Equal(t, E.Right[string](1), TapIOK[int, string](F.Constant1[int](io.Of("x")))(start)(0)())
	assert.Equal(t, []string{"t1", "t2"}, seen)
}

func TestReaderK_Success(t *testing.T) {
	start := Of[int, string](1)
	rk := func(a int) Reader[int, int] { return N.Add(a) }
	rio := func(a int) ReaderIO[int, int] { return RIO.Asks(N.Add(a + 1)) }
	rek := func(a int) ReaderEither[int, string, int] { return RE.Asks[string](N.Add(a + 2)) }
	rel := func(a int) ReaderEither[int, string, int] { return RE.Left[int, int]("re") }

	assert.Equal(t, E.Right[string](1), MonadChainFirstReaderK(start, rk)(10)())
	assert.Equal(t, E.Right[string](1), MonadTapReaderK(start, rk)(10)())
	assert.Equal(t, E.Right[string](1), ChainFirstReaderK[string](rk)(start)(10)())
	assert.Equal(t, E.Right[string](1), TapReaderK[string](rk)(start)(10)())

	assert.Equal(t, E.Right[string](12), MonadChainReaderIOK(start, rio)(10)())
	assert.Equal(t, E.Right[string](12), ChainReaderIOK[string](rio)(start)(10)())
	assert.Equal(t, E.Right[string](1), MonadChainFirstReaderIOK(start, rio)(10)())
	assert.Equal(t, E.Right[string](1), MonadTapReaderIOK(start, rio)(10)())
	assert.Equal(t, E.Right[string](1), ChainFirstReaderIOK[string](rio)(start)(10)())
	assert.Equal(t, E.Right[string](1), TapReaderIOK[string](rio)(start)(10)())

	assert.Equal(t, E.Right[string](13), MonadChainReaderEitherK(start, rek)(10)())
	assert.Equal(t, E.Right[string](13), ChainReaderEitherK(rek)(start)(10)())
	assert.Equal(t, E.Left[int]("re"), ChainReaderEitherK(rel)(start)(10)())
	assert.Equal(t, E.Right[string](1), MonadChainFirstReaderEitherK(start, rek)(10)())
	assert.Equal(t, E.Right[string](1), MonadTapReaderEitherK(start, rek)(10)())
	assert.Equal(t, E.Right[string](1), ChainFirstReaderEitherK(rek)(start)(10)())
	assert.Equal(t, E.Left[int]("re"), ChainFirstReaderEitherK(rel)(start)(10)())
	assert.Equal(t, E.Right[string](1), TapReaderEitherK(rek)(start)(10)())
}

func TestReaderOptionK_Success(t *testing.T) {
	start := Of[int, string](1)
	some := func(a int) ReaderOption[int, int] { return RO.Asks(N.Add(a)) }
	none := func(a int) ReaderOption[int, int] { return RO.None[int, int]() }
	onNone := lazy.Of("none")

	assert.Equal(t, E.Right[string](11), ChainReaderOptionK[int, int, int](onNone)(some)(start)(10)())
	assert.Equal(t, E.Left[int]("none"), ChainReaderOptionK[int, int, int](onNone)(none)(start)(10)())
	assert.Equal(t, E.Right[string](1), ChainFirstReaderOptionK[int, int, int](onNone)(some)(start)(10)())
	assert.Equal(t, E.Left[int]("none"), ChainFirstReaderOptionK[int, int, int](onNone)(none)(start)(10)())
	assert.Equal(t, E.Right[string](1), TapReaderOptionK[int, int, int](onNone)(some)(start)(10)())
	assert.Equal(t, E.Left[int]("e"), ChainReaderOptionK[int, int, int](onNone)(some)(Left[int, int]("e"))(10)())
}

func TestMonadFold_Success(t *testing.T) {
	onLeft := func(e string) ReaderIO[int, string] { return RIO.Of[int]("left:" + e) }
	onRight := func(a int) ReaderIO[int, string] { return RIO.Of[int]("right:" + strconv.Itoa(a)) }

	assert.Equal(t, "right:1", MonadFold(Of[int, string](1), onLeft, onRight)(0)())
	assert.Equal(t, "left:e", MonadFold(Left[int, int]("e"), onLeft, onRight)(0)())
}

func TestLeftOps_Success(t *testing.T) {
	recover := func(e string) ReaderIOEither[int, int, int] { return Of[int, int](len(e)) }
	assert.Equal(t, E.Right[int](3), MonadChainLeft(Left[int, int]("abc"), recover)(0)())
	assert.Equal(t, E.Right[int](7), MonadChainLeft(Of[int, string](7), recover)(0)())

	var seen []string
	tap := func(e string) ReaderIOEither[int, int, int] { recordEffect(&seen, e); return Left[int, int](1) }
	assert.Equal(t, E.Left[int]("e1"), MonadTapLeft(Left[int, int]("e1"), tap)(0)())
	assert.Equal(t, E.Right[string](2), MonadTapLeft(Of[int, string](2), tap)(0)())

	ioTap := func(e string) IO[int] { return func() int { recordEffect(&seen, "io:"+e); return 0 } }
	assert.Equal(t, E.Left[int]("e2"), ChainFirstLeftIOK[int, int](ioTap)(Left[int, int]("e2"))(0)())
	assert.Equal(t, E.Left[int]("e3"), TapLeftIOK[int, int](ioTap)(Left[int, int]("e3"))(0)())
	assert.Equal(t, E.Right[string](4), TapLeftIOK[int, int](ioTap)(Of[int, string](4))(0)())
	assert.Equal(t, []string{"e1", "io:e2", "io:e3"}, seen)
}

func TestDelayAfter_Success(t *testing.T) {
	start := time.Now()
	assert.Equal(t, E.Right[string](1), Delay[int, string, int](5*time.Millisecond)(Of[int, string](1))(0)())
	assert.GreaterOrEqual(t, time.Since(start), 5*time.Millisecond)

	start = time.Now()
	assert.Equal(t, E.Right[string](2), After[int, string, int](start.Add(5*time.Millisecond))(Of[int, string](2))(0)())
	assert.GreaterOrEqual(t, time.Since(start), 5*time.Millisecond)
}

func TestRetrying_Success(t *testing.T) {
	count := 0
	action := func(s retry.RetryStatus) ReaderIOEither[int, string, int] {
		return func(r int) IOEither[string, int] {
			return func() Either[string, int] {
				countEffect(&count)
				if count < 3 {
					return E.Left[int]("retry")
				}
				return E.Right[string](r + count)
			}
		}
	}
	res := Retrying(retry.LimitRetries(5), action, E.IsLeft[string, int])(10)()
	assert.Equal(t, E.Right[string](13), res)
	assert.Equal(t, 3, count)
}

func TestTraverseIter_Success(t *testing.T) {
	f := func(a int) ReaderIOEither[int, string, int] { return Asks[string](N.Add(a)) }
	collect := func(r Either[string, Seq[int]]) []int {
		return F.Pipe1(r, E.Fold(func(e string) []int { t.Fatal(e); return nil }, slices.Collect[int]))
	}
	assert.Equal(t, []int{11, 12, 13}, collect(TraverseIter(f)(slices.Values([]int{1, 2, 3}))(10)()))
	assert.Equal(t, []int{11, 12}, collect(TraversableIter[int, string, int, int]()(f)(slices.Values([]int{1, 2}))(10)()))
	assert.Equal(t, E.Right[string]([]int{11}), TraversableArray[int, string, int, int]()(f)([]int{1})(10)())
	assert.Equal(t, E.Right[string](map[string]int{"a": 11}), TraversableRecord[string, int, string, int, int]()(f)(map[string]int{"a": 1})(10)())
}

func TestTraverseIter_Failure(t *testing.T) {
	f := func(a int) ReaderIOEither[int, string, int] {
		return F.Ternary(N.MoreThan(1), F.Constant1[int](Left[int, int]("big")), Of[int, string, int])(a)
	}
	res := TraverseIter(f)(slices.Values([]int{1, 2, 3}))(0)()
	assert.True(t, E.IsLeft(res))
}

func TestTailRec_Success(t *testing.T) {
	sumTo := TailRec(func(p [2]int) ReaderIOEither[int, string, tailrec.Trampoline[[2]int, int]] {
		return func(r int) IOEither[string, tailrec.Trampoline[[2]int, int]] {
			return IOE.Of[string](F.Ternary(
				func(p [2]int) bool { return p[0] > r },
				F.Flow2(func(p [2]int) int { return p[1] }, tailrec.Land[[2]int, int]),
				func(p [2]int) tailrec.Trampoline[[2]int, int] {
					return tailrec.Bounce[int]([2]int{p[0] + 1, p[1] + p[0]})
				},
			)(p))
		}
	})
	assert.Equal(t, E.Right[string](5050), sumTo([2]int{1, 0})(100)())
	assert.Equal(t, E.Right[string](500000500000), sumTo([2]int{1, 0})(1000000)())
}

func TestTailRec_Failure(t *testing.T) {
	count := 0
	f := TailRec(func(n int) ReaderIOEither[int, string, tailrec.Trampoline[int, int]] {
		countEffect(&count)
		return F.Ternary(N.MoreThan(3), F.Constant1[int](Left[int, tailrec.Trampoline[int, int]]("stop")), F.Flow2(N.Add(1), F.Flow2(tailrec.Bounce[int, int], Of[int, string, tailrec.Trampoline[int, int]])))(n)
	})
	assert.Equal(t, E.Left[int]("stop"), f(0)(0)())
	assert.Equal(t, 5, count)
}

func TestTailRec_EdgeCases(t *testing.T) {
	t.Run("f is applied to the initial value at construction, effects only on execution", func(t *testing.T) {
		tr := &tracer{}
		calls := 0
		f := TailRec(func(n int) ReaderIOEither[int, string, tailrec.Trampoline[int, int]] {
			countEffect(&calls)
			return probe(tr, strconv.Itoa(n), E.Right[string](F.Ternary(N.MoreThan(0), tailrec.Land[int, int], F.Flow2(N.Add(1), tailrec.Bounce[int, int]))(n)))
		})
		rd := f(0)
		assert.Equal(t, 1, calls)
		assert.Empty(t, tr.get())
		ioe := rd(0)
		assert.Equal(t, []string{"0:r"}, tr.get())
		assert.Equal(t, E.Right[string](1), ioe())
		assert.Equal(t, []string{"0:r", "0:io", "1:r", "1:io"}, tr.get())
	})
}

func TestSequenceReaderIOEither_Success(t *testing.T) {
	outer := Of[int, string](RIO.Asks(S.Format[int]("v%d")))
	assert.Equal(t, E.Right[string]("v5"), SequenceReaderIO(outer)(5)(0)())

	outerE := Of[int, string](RE.Asks[string](S.Format[int]("e%d")))
	assert.Equal(t, E.Right[string]("e6"), SequenceReaderEither(outerE)(6)(0)())

	outerL := Of[int, string](RE.Left[int, string]("inner"))
	assert.Equal(t, E.Left[string]("inner"), SequenceReaderEither(outerL)(6)(0)())
	assert.Equal(t, E.Left[string]("outer"), SequenceReaderEither(Left[int, ReaderEither[int, string, string]]("outer"))(6)(0)())
	assert.Equal(t, E.Left[string]("outer"), SequenceReaderIO(Left[int, ReaderIO[int, string]]("outer"))(6)(0)())
}

func TestSequenceReaderIOEither_EdgeCases(t *testing.T) {
	t.Run("outer reader and inner ReaderIO run when the IO runs, on every run", func(t *testing.T) {
		var events []string
		inner := func(r1 int) IO[int] {
			recordEffect(&events, "inner:r")
			return func() int { recordEffect(&events, "inner:io"); return r1 }
		}
		outer := func(r2 int) IOEither[string, ReaderIO[int, int]] {
			recordEffect(&events, "outer:r")
			return func() Either[string, ReaderIO[int, int]] {
				recordEffect(&events, "outer:io")
				return E.Right[string](ReaderIO[int, int](inner))
			}
		}
		k := SequenceReaderIO(outer)
		ioe := k(1)(2)
		assert.Empty(t, events, "nothing runs before the IO runs")
		assert.Equal(t, E.Right[string](1), ioe())
		assert.Equal(t, []string{"outer:r", "outer:io", "inner:r", "inner:io"}, events)
		assert.Equal(t, E.Right[string](1), ioe())
		assert.Equal(t, []string{"outer:r", "outer:io", "inner:r", "inner:io", "outer:r", "outer:io", "inner:r", "inner:io"}, events)
	})

	t.Run("outer reader and inner ReaderEither run when the IO runs, inner not after an outer Left", func(t *testing.T) {
		var events []string
		inner := func(r1 int) Either[string, int] {
			recordEffect(&events, "inner")
			return E.Right[string](r1)
		}
		outer := func(r2 int) IOEither[string, ReaderEither[int, string, int]] {
			recordEffect(&events, "outer:r")
			return func() Either[string, ReaderEither[int, string, int]] {
				recordEffect(&events, "outer:io")
				if r2 < 0 {
					return E.Left[ReaderEither[int, string, int]]("outer")
				}
				return E.Right[string](ReaderEither[int, string, int](inner))
			}
		}
		k := SequenceReaderEither(outer)
		ioe := k(1)(2)
		assert.Empty(t, events, "nothing runs before the IO runs")
		assert.Equal(t, E.Right[string](1), ioe())
		assert.Equal(t, []string{"outer:r", "outer:io", "inner"}, events)

		events = nil
		assert.Equal(t, E.Left[int]("outer"), k(1)(-1)())
		assert.Equal(t, []string{"outer:r", "outer:io"}, events)
	})
}

func TestWithResource_EdgeCases(t *testing.T) {
	t.Run("release runs after use with the same environment, use error wins", func(t *testing.T) {
		var events []string
		create := func(r int) IOEither[string, int] {
			return func() Either[string, int] {
				recordEffect(&events, "create:"+strconv.Itoa(r))
				return E.Right[string](r * 10)
			}
		}
		release := func(res int) ReaderIOEither[int, string, int] {
			return func(r int) IOEither[string, int] {
				return func() Either[string, int] {
					recordEffect(&events, "release:"+strconv.Itoa(res)+":"+strconv.Itoa(r))
					return E.Left[int]("release-failed")
				}
			}
		}
		use := func(res int) ReaderIOEither[int, string, string] {
			return func(r int) IOEither[string, string] {
				return func() Either[string, string] {
					recordEffect(&events, "use:"+strconv.Itoa(res)+":"+strconv.Itoa(r))
					return E.Left[string]("use-failed")
				}
			}
		}
		rd := WithResource[string](create, release)(use)
		assert.Empty(t, events)
		assert.Equal(t, E.Left[string]("use-failed"), rd(2)())
		assert.Equal(t, []string{"create:2", "use:20:2", "release:20:2"}, events)
	})
}

func TestLocalIOEitherK_EdgeCases(t *testing.T) {
	t.Run("environment computation runs once on execution and short-circuits", func(t *testing.T) {
		calls := 0
		f := func(s string) IOEither[string, int] {
			return func() Either[string, int] {
				countEffect(&calls)
				return F.Ternary(S.IsEmpty, F.Constant1[string](E.Left[int]("empty")), F.Flow2(S.Size, E.Of[string, int]))(s)
			}
		}
		rd := LocalIOEitherK[int](f)(Asks[string](N.Mul(2)))
		ioe := rd("abc")
		assert.Equal(t, 0, calls)
		assert.Equal(t, E.Right[string](6), ioe())
		assert.Equal(t, 1, calls)
		assert.Equal(t, E.Left[int]("empty"), rd("")())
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
