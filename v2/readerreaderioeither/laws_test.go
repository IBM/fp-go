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

package readerreaderioeither

import (
	"strconv"
	"sync"
	"testing"

	ET "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	N "github.com/IBM/fp-go/v2/number"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	RIOE "github.com/IBM/fp-go/v2/readerioeither"
	"github.com/IBM/fp-go/v2/retry"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

type lawOuter struct {
	factor int
}

type lawInner struct {
	offset int
}

var (
	sampleOuter = lawOuter{factor: 3}
	sampleInner = lawInner{offset: 10}
)

type RR[A any] = ReaderReaderIOEither[lawOuter, lawInner, string, A]

func runRR[A any](ma RR[A]) Either[string, A] {
	return ma(sampleOuter)(sampleInner)()
}

// countingRR returns a computation that increments the counter every time its IO is run.
func countingRR[A any](counter *int, result Either[string, A]) RR[A] {
	return func(lawOuter) ReaderIOEither[lawInner, string, A] {
		return func(lawInner) IOEither[string, A] {
			return func() Either[string, A] {
				countEffect(counter)
				return result
			}
		}
	}
}

// loggingRR returns a computation that records the evaluation of each of its layers.
func loggingRR[A any](log *[]string, name string, result Either[string, A]) RR[A] {
	return func(lawOuter) ReaderIOEither[lawInner, string, A] {
		recordEffect(log, name+":outer")
		return func(lawInner) IOEither[string, A] {
			recordEffect(log, name+":inner")
			return func() Either[string, A] {
				recordEffect(log, name+":io")
				return result
			}
		}
	}
}

func countingIO[A any](counter *int, a A) IO[A] {
	return func() A {
		countEffect(counter)
		return a
	}
}

func TestLaziness_Success(t *testing.T) {
	t.Run("combinators do not run effects at construction time", func(t *testing.T) {
		counter := 0
		ma := countingRR(&counter, ET.Right[string](1))
		kleisli := F.Constant1[int](countingRR(&counter, ET.Right[string](2)))

		chained := F.Pipe14(
			ma,
			Map[lawOuter, lawInner, string](N.Add(1)),
			Chain(kleisli),
			ChainFirst(kleisli),
			Alt(F.Constant(countingRR(&counter, ET.Right[string](3)))),
			ChainEitherK[lawOuter, lawInner](ET.Right[string, int]),
			ChainFirstEitherK[lawOuter, lawInner](ET.Right[string, int]),
			ChainIOK[lawOuter, lawInner, string](func(n int) IO[int] { return countingIO(&counter, n) }),
			ChainFirstIOK[lawOuter, lawInner, string](func(n int) IO[int] { return countingIO(&counter, n) }),
			ChainIOEitherK[lawOuter, lawInner](IOE.Right[string, int]),
			ChainFirstIOEitherK[lawOuter, lawInner](IOE.Right[string, int]),
			ChainReaderK[lawInner, string](func(n int) Reader[lawOuter, int] {
				return func(o lawOuter) int { return n * o.factor }
			}),
			ChainReaderIOK[lawInner, string](func(n int) ReaderIO[lawOuter, int] {
				return func(o lawOuter) IO[int] { return countingIO(&counter, n+o.factor) }
			}),
			Bind(F.Constant1[int](F.Identity[int]), kleisli),
			Tap(kleisli),
		)
		assert.Equal(t, 0, counter)

		assert.Equal(t, ET.Right[string](9), runRR(chained))
		assert.Equal(t, 8, counter)

		assert.Equal(t, ET.Right[string](9), runRR(chained))
		assert.Equal(t, 16, counter)
	})

	t.Run("applicative combinators do not run effects at construction time", func(t *testing.T) {
		counter := 0
		fab := countingRR(&counter, ET.Right[string](N.Add(1)))
		fa := countingRR(&counter, ET.Right[string](1))
		applied := A(
			Ap[int](fa)(fab),
			MonadAp(fab, fa),
			MonadApSeq(fab, fa),
			MonadApPar(fab, fa),
			MonadFlap(fab, 1),
			Flap[lawOuter, lawInner, string, int](1)(fab),
		)
		assert.Equal(t, 0, counter)
		for _, ma := range applied {
			assert.Equal(t, ET.Right[string](2), runRR(ma))
		}
		assert.Equal(t, 10, counter)
	})

	t.Run("left combinators do not run effects at construction time", func(t *testing.T) {
		counter := 0
		ma := countingRR(&counter, ET.Left[int]("e"))
		handler := func(e string) RR[int] { return countingRR(&counter, ET.Left[int](e+"!")) }
		result := F.Pipe5(
			ma,
			ChainFirstLeft[int](handler),
			ChainLeft(handler),
			ChainFirstLeftIOK[int, lawOuter, lawInner](func(e string) IO[string] { return countingIO(&counter, e) }),
			TapLeftIOK[int, lawOuter, lawInner](func(e string) IO[string] { return countingIO(&counter, e) }),
			MapLeft[lawOuter, lawInner, int](S.Append("?")),
		)
		assert.Equal(t, 0, counter)
		assert.Equal(t, ET.Left[int]("e!?"), runRR(result))
		assert.Equal(t, 5, counter)
	})

	t.Run("TailRec evaluates no layer before the IO is run", func(t *testing.T) {
		var log []string
		step := func(n int) RR[Trampoline[int, int]] {
			if n <= 0 {
				return loggingRR(&log, "land", ET.Right[string](tailrec.Land[int](n)))
			}
			return loggingRR(&log, "bounce", ET.Right[string](tailrec.Bounce[int](n-1)))
		}
		io := TailRec(step)(2)(sampleOuter)(sampleInner)
		assert.Empty(t, log)
		assert.Equal(t, ET.Right[string](0), io())
		expected := []string{"bounce:outer", "bounce:inner", "bounce:io", "bounce:outer", "bounce:inner", "bounce:io", "land:outer", "land:inner", "land:io"}
		assert.Equal(t, expected, log)
		assert.Equal(t, ET.Right[string](0), io())
		assert.Equal(t, append(expected, expected...), log)
	})

	t.Run("Defer evaluates the generator on every run", func(t *testing.T) {
		counter := 0
		gen := func() RR[int] {
			countEffect(&counter)
			return Of[lawOuter, lawInner, string](counter)
		}
		io := Defer(gen)(sampleOuter)(sampleInner)
		assert.Equal(t, 0, counter)
		assert.Equal(t, ET.Right[string](1), io())
		assert.Equal(t, ET.Right[string](2), io())
	})

	t.Run("Retrying does not run the action at construction time", func(t *testing.T) {
		counter := 0
		action := func(status retry.RetryStatus) RR[int] {
			return func(o lawOuter) ReaderIOEither[lawInner, string, int] {
				return func(i lawInner) IOEither[string, int] {
					return func() Either[string, int] {
						countEffect(&counter)
						if status.IterNumber < 2 {
							return ET.Left[int]("retry")
						}
						return ET.Right[string](o.factor + i.offset + int(status.IterNumber))
					}
				}
			}
		}
		check := ET.IsLeft[string, int]
		io := Retrying(retry.LimitRetries(5), action, check)(sampleOuter)(sampleInner)
		assert.Equal(t, 0, counter)
		assert.Equal(t, ET.Right[string](15), io())
		assert.Equal(t, 3, counter)
	})
}

// A collects computations into a slice.
func A[T any](as ...T) []T {
	return as
}

func TestEffectOrder_Success(t *testing.T) {
	t.Run("MonadApSeq runs the function before the value", func(t *testing.T) {
		var log []string
		fab := loggingRR(&log, "fab", ET.Right[string](N.Add(1)))
		fa := loggingRR(&log, "fa", ET.Right[string](1))
		io := MonadApSeq(fab, fa)(sampleOuter)(sampleInner)
		log = nil
		assert.Equal(t, ET.Right[string](2), io())
		assert.Equal(t, []string{"fab:io", "fa:io"}, log)
	})

	t.Run("ChainFirst runs both effects in order and keeps the first value", func(t *testing.T) {
		var log []string
		result := MonadChainFirst(
			loggingRR(&log, "first", ET.Right[string](1)),
			F.Constant1[int](loggingRR(&log, "second", ET.Right[string]("x"))),
		)
		assert.Equal(t, ET.Right[string](1), runRR(result))
		assert.Equal(t, []string{"first:outer", "first:inner", "first:io", "second:outer", "second:inner", "second:io"}, log)
	})

	t.Run("LocalIOK runs the environment IO once and before the computation", func(t *testing.T) {
		var log []string
		envIO := func(n int) IO[lawOuter] {
			return func() lawOuter {
				recordEffect(&log, "env")
				return lawOuter{factor: n}
			}
		}
		comp := Asks[lawInner, string](func(o lawOuter) int { recordEffect(&log, "comp"); return o.factor })
		io := LocalIOK[lawInner, string, int](envIO)(comp)(7)(sampleInner)
		assert.Empty(t, log)
		assert.Equal(t, ET.Right[string](7), io())
		assert.Equal(t, []string{"env", "comp"}, log)
		assert.Equal(t, ET.Right[string](7), io())
		assert.Equal(t, []string{"env", "comp", "env", "comp"}, log)
	})

	t.Run("LocalIOEitherK runs the environment IO before the computation", func(t *testing.T) {
		var log []string
		envIO := func(n int) IOEither[string, lawOuter] {
			return func() Either[string, lawOuter] {
				recordEffect(&log, "env")
				return ET.Right[string](lawOuter{factor: n})
			}
		}
		io := LocalIOEitherK[lawInner, int](envIO)(loggingRR(&log, "comp", ET.Right[string](1)))(7)(sampleInner)
		assert.Empty(t, log)
		assert.Equal(t, ET.Right[string](1), io())
		assert.Equal(t, []string{"env", "comp:outer", "comp:inner", "comp:io"}, log)
	})

	t.Run("SequenceReaderIO runs the inner IO", func(t *testing.T) {
		counter := 0
		ma := Of[lawOuter, lawInner, string](func(n int) IO[int] { return countingIO(&counter, n*2) })
		io := SequenceReaderIO(ma)(4)(sampleOuter)(sampleInner)
		assert.Equal(t, 0, counter)
		assert.Equal(t, ET.Right[string](8), io())
		assert.Equal(t, ET.Right[string](8), io())
		assert.Equal(t, 2, counter)
	})
}

func TestShortCircuit_Failure(t *testing.T) {
	t.Run("right combinators skip Left", func(t *testing.T) {
		counter := 0
		kleisli := func(n int) RR[int] { countEffect(&counter); return Of[lawOuter, lawInner, string](n) }
		result := F.Pipe8(
			Left[lawOuter, lawInner, int]("boom"),
			Map[lawOuter, lawInner, string](func(n int) int { countEffect(&counter); return n }),
			Chain(kleisli),
			ChainFirst(kleisli),
			ChainIOK[lawOuter, lawInner, string](func(n int) IO[int] { return countingIO(&counter, n) }),
			ChainFirstIOK[lawOuter, lawInner, string](func(n int) IO[int] { return countingIO(&counter, n) }),
			ChainReaderK[lawInner, string](func(n int) Reader[lawOuter, int] { countEffect(&counter); return reader.Of[lawOuter](n) }),
			ChainEitherK[lawOuter, lawInner](func(n int) Either[string, int] { countEffect(&counter); return ET.Right[string](n) }),
			Bind(F.Constant1[int](F.Identity[int]), kleisli),
		)
		assert.Equal(t, ET.Left[int]("boom"), runRR(result))
		assert.Equal(t, 0, counter)
	})

	t.Run("left combinators skip Right", func(t *testing.T) {
		counter := 0
		handler := func(e string) RR[int] { countEffect(&counter); return Left[lawOuter, lawInner, int](e) }
		result := F.Pipe4(
			Right[lawOuter, lawInner, string](1),
			ChainFirstLeft[int](handler),
			ChainLeft(handler),
			ChainFirstLeftIOK[int, lawOuter, lawInner](func(e string) IO[string] { return countingIO(&counter, e) }),
			Alt(func() RR[int] { countEffect(&counter); return Right[lawOuter, lawInner, string](2) }),
		)
		assert.Equal(t, ET.Right[string](1), runRR(result))
		assert.Equal(t, 0, counter)
	})

	t.Run("ChainFirstLeft keeps the original error", func(t *testing.T) {
		recovered := func(e string) RR[string] { return Right[lawOuter, lawInner, string](e + "handled") }
		failed := func(string) RR[int] { return Left[lawOuter, lawInner, int]("other") }
		assert.Equal(t, ET.Left[int]("boom"), runRR(ChainFirstLeft[int](recovered)(Left[lawOuter, lawInner, int]("boom"))))
		assert.Equal(t, ET.Left[int]("boom"), runRR(MonadTapLeft(Left[lawOuter, lawInner, int]("boom"), failed)))
	})

	t.Run("Ap with a Left function yields Left", func(t *testing.T) {
		result := Ap[int](Right[lawOuter, lawInner, string](1))(Left[lawOuter, lawInner, func(int) int]("boom"))
		assert.Equal(t, ET.Left[int]("boom"), runRR(result))
		assert.Equal(t, ET.Left[int]("boom"), runRR(MonadApSeq(Left[lawOuter, lawInner, func(int) int]("boom"), Right[lawOuter, lawInner, string](1))))
	})

	t.Run("Local variants short-circuit on a failed environment", func(t *testing.T) {
		counter := 0
		comp := countingRR(&counter, ET.Right[string](1))
		failIOE := func(int) IOEither[string, lawOuter] { return IOE.Left[lawOuter]("no env") }
		failE := func(int) Either[string, lawOuter] { return ET.Left[lawOuter]("no env") }
		failRIOE := func(int) ReaderIOEither[lawInner, string, lawOuter] { return RIOE.Left[lawInner, lawOuter]("no env") }
		failRR := func(int) ReaderReaderIOEither[int, lawInner, string, lawOuter] {
			return Left[int, lawInner, lawOuter]("no env")
		}
		for _, ma := range A(
			LocalIOEitherK[lawInner, int](failIOE)(comp),
			LocalEitherK[lawInner, int](failE)(comp),
			LocalReaderIOEitherK[int](failRIOE)(comp),
			LocalReaderReaderIOEitherK[int](failRR)(comp),
		) {
			assert.Equal(t, ET.Left[int]("no env"), ma(7)(sampleInner)())
		}
		assert.Equal(t, 0, counter)
	})

	t.Run("TailRec stops on Left", func(t *testing.T) {
		counter := 0
		step := func(n int) RR[Trampoline[int, int]] {
			if n == 2 {
				return Left[lawOuter, lawInner, Trampoline[int, int]]("stop")
			}
			return countingRR(&counter, ET.Right[string](tailrec.Bounce[int](n+1)))
		}
		assert.Equal(t, ET.Left[int]("stop"), runRR(TailRec(step)(0)))
		assert.Equal(t, 2, counter)
	})
}

func TestLocal_Success(t *testing.T) {
	comp := func(o lawOuter) ReaderIOEither[lawInner, string, int] {
		return RIOE.Asks[string](func(i lawInner) int { return o.factor*100 + i.offset })
	}
	toOuter := func(n int) lawOuter { return lawOuter{factor: n} }

	t.Run("all Local variants provide the derived outer environment", func(t *testing.T) {
		for _, ma := range A(
			Local[lawInner, string, int](toOuter)(comp),
			LocalIOK[lawInner, string, int](F.Flow2(toOuter, io.Of[lawOuter]))(comp),
			LocalIOEitherK[lawInner, int](F.Flow2(toOuter, IOE.Right[string, lawOuter]))(comp),
			LocalEitherK[lawInner, int](F.Flow2(toOuter, ET.Right[string, lawOuter]))(comp),
			LocalReaderIOEitherK[int](F.Flow2(toOuter, RIOE.Right[lawInner, string, lawOuter]))(comp),
			LocalReaderK[string, int](func(n int) Reader[lawInner, lawOuter] {
				return func(i lawInner) lawOuter { return lawOuter{factor: n + i.offset} }
			})(comp),
			LocalReaderReaderIOEitherK[int](func(n int) ReaderReaderIOEither[int, lawInner, string, lawOuter] {
				return Asks[lawInner, string](func(m int) lawOuter { return lawOuter{factor: n * m} })
			})(comp),
		) {
			result := ma(2)(sampleInner)()
			assert.True(t, ET.IsRight(result))
		}
		assert.Equal(t, ET.Right[string](210), LocalIOK[lawInner, string, int](F.Flow2(toOuter, io.Of[lawOuter]))(comp)(2)(sampleInner)())
		assert.Equal(t, ET.Right[string](1210), LocalReaderK[string, int](func(n int) Reader[lawInner, lawOuter] {
			return func(i lawInner) lawOuter { return lawOuter{factor: n + i.offset} }
		})(comp)(2)(sampleInner)())
		assert.Equal(t, ET.Right[string](410), LocalReaderReaderIOEitherK[int](func(n int) ReaderReaderIOEither[int, lawInner, string, lawOuter] {
			return Asks[lawInner, string](func(m int) lawOuter { return lawOuter{factor: n * m} })
		})(comp)(2)(sampleInner)())
	})
}

func TestMonadMorphisms_Success(t *testing.T) {
	g := func(n int) Either[string, string] { return ET.Right[string](strconv.Itoa(n)) }

	t.Run("FromEither preserves Of and Chain", func(t *testing.T) {
		assert.Equal(t, runRR(Of[lawOuter, lawInner, string](1)), runRR(FromEither[lawOuter, lawInner](ET.Of[string](1))))
		for _, ma := range A(ET.Right[string](2), ET.Left[int]("e")) {
			left := FromEither[lawOuter, lawInner](ET.MonadChain(ma, g))
			right := MonadChain(FromEither[lawOuter, lawInner](ma), F.Flow2(g, FromEither[lawOuter, lawInner, string, string]))
			assert.Equal(t, runRR(left), runRR(right))
		}
	})

	t.Run("FromReader preserves Of and Chain", func(t *testing.T) {
		f := func(n int) Reader[lawOuter, string] {
			return func(o lawOuter) string { return strconv.Itoa(n * o.factor) }
		}
		ma := reader.Asks(func(o lawOuter) int { return o.factor })
		assert.Equal(t, runRR(Of[lawOuter, lawInner, string](1)), runRR(FromReader[lawInner, string](reader.Of[lawOuter](1))))
		left := FromReader[lawInner, string](reader.MonadChain(ma, f))
		right := MonadChain(FromReader[lawInner, string](ma), F.Flow2(f, FromReader[lawInner, string, lawOuter, string]))
		assert.Equal(t, runRR(left), runRR(right))
	})

	t.Run("FromIO and FromIOEither preserve Of and Chain", func(t *testing.T) {
		f := F.Flow2(strconv.Itoa, io.Of[string])
		assert.Equal(t, runRR(Of[lawOuter, lawInner, string](1)), runRR(FromIO[lawOuter, lawInner, string](io.Of(1))))
		assert.Equal(t,
			runRR(FromIO[lawOuter, lawInner, string](io.MonadChain(io.Of(2), f))),
			runRR(MonadChain(FromIO[lawOuter, lawInner, string](io.Of(2)), F.Flow2(f, FromIO[lawOuter, lawInner, string, string]))),
		)
		h := F.Flow2(g, IOE.FromEither[string, string])
		for _, ma := range A(IOE.Right[string](2), IOE.Left[int]("e")) {
			assert.Equal(t,
				runRR(FromIOEither[lawOuter, lawInner](IOE.MonadChain(ma, h))),
				runRR(MonadChain(FromIOEither[lawOuter, lawInner](ma), F.Flow2(h, FromIOEither[lawOuter, lawInner, string, string]))),
			)
		}
	})

	t.Run("FromReaderIOEither preserves Of and Chain", func(t *testing.T) {
		h := func(n int) ReaderIOEither[lawOuter, string, string] {
			return RIOE.Asks[string](func(o lawOuter) string { return strconv.Itoa(n * o.factor) })
		}
		ma := RIOE.Asks[string](func(o lawOuter) int { return o.factor })
		assert.Equal(t, runRR(Of[lawOuter, lawInner, string](1)), runRR(FromReaderIOEither[lawInner](RIOE.Of[lawOuter, string](1))))
		assert.Equal(t,
			runRR(FromReaderIOEither[lawInner](RIOE.MonadChain(ma, h))),
			runRR(MonadChain(FromReaderIOEither[lawInner](ma), F.Flow2(h, FromReaderIOEither[lawInner, string, lawOuter, string]))),
		)
	})

	t.Run("lifts place values on the expected side", func(t *testing.T) {
		factor := reader.Asks(func(o lawOuter) int { return o.factor })
		assert.Equal(t, ET.Right[string](3), runRR(RightReader[lawInner, string](factor)))
		assert.Equal(t, ET.Left[int](3), runRR2(LeftReader[lawInner, int](factor)))
		assert.Equal(t, ET.Right[string](3), runRR(RightReaderIO[lawInner, string](reader.Map[lawOuter](io.Of[int])(factor))))
		assert.Equal(t, ET.Left[int](3), runRR2(LeftReaderIO[lawInner, int](reader.Map[lawOuter](io.Of[int])(factor))))
		assert.Equal(t, ET.Right[string](1), runRR(RightIO[lawOuter, lawInner, string](io.Of(1))))
		assert.Equal(t, ET.Left[int]("e"), runRR(LeftIO[lawOuter, lawInner, int](io.Of("e"))))
		assert.Equal(t, ET.Right[string](sampleOuter), runRR(Ask[lawOuter, lawInner, string]()))
		onNone := F.Constant("none")
		assert.Equal(t, ET.Right[string](1), runRR(FromOption[lawOuter, lawInner, int](onNone)(O.Some(1))))
		assert.Equal(t, ET.Left[int]("none"), runRR(FromOption[lawOuter, lawInner, int](onNone)(O.None[int]())))
		assert.Equal(t, ET.Left[int]("none"), runRR(FromReaderOption[lawOuter, lawInner, int](onNone)(reader.Of[lawOuter](O.None[int]()))))
	})
}

func TestDerivedOps_Success(t *testing.T) {
	type state struct {
		a int
		b string
	}
	setA := func(a int) func(state) state { return func(s state) state { s.a = a; return s } }
	setB := func(b string) func(state) state { return func(s state) state { s.b = b; return s } }

	t.Run("Map equals Chain composed with Of", func(t *testing.T) {
		for _, ma := range A(Of[lawOuter, lawInner, string](2), Left[lawOuter, lawInner, int]("e")) {
			assert.Equal(t,
				runRR(MonadMap(ma, strconv.Itoa)),
				runRR(MonadChain(ma, F.Flow2(strconv.Itoa, Of[lawOuter, lawInner, string, string]))),
			)
		}
	})

	t.Run("Ap is consistent with Chain", func(t *testing.T) {
		fab := Of[lawOuter, lawInner, string](N.Add(1))
		fa := Asks[lawInner, string](func(o lawOuter) int { return o.factor })
		viaChain := MonadChain(fab, func(f func(int) int) RR[int] { return MonadMap(fa, f) })
		assert.Equal(t, runRR(viaChain), runRR(MonadAp(fab, fa)))
		assert.Equal(t, runRR(viaChain), runRR(MonadApSeq(fab, fa)))
		assert.Equal(t, runRR(viaChain), runRR(MonadApPar(fab, fa)))
		assert.Equal(t, runRR(viaChain), runRR(Ap[int](fa)(fab)))
	})

	t.Run("Bind matches manual Chain/Map", func(t *testing.T) {
		f := func(s state) RR[int] {
			return Asks[lawInner, string](func(o lawOuter) int { return o.factor + s.a })
		}
		start := Of[lawOuter, lawInner, string](state{a: 1})
		bound := Bind(setA, f)(start)
		manual := MonadChain(start, func(s state) RR[state] {
			return MonadMap(f(s), func(a int) state { return setA(a)(s) })
		})
		assert.Equal(t, runRR(manual), runRR(bound))
		assert.Equal(t, ET.Right[string](state{a: 4}), runRR(bound))
	})

	t.Run("Let matches manual Map", func(t *testing.T) {
		f := func(s state) string { return strconv.Itoa(s.a) }
		start := Of[lawOuter, lawInner, string](state{a: 5})
		assert.Equal(t,
			runRR(MonadMap(start, func(s state) state { return setB(f(s))(s) })),
			runRR(Let[lawOuter, lawInner, string](setB, f)(start)),
		)
	})

	t.Run("ChainFirst variants keep the original value", func(t *testing.T) {
		one := Of[lawOuter, lawInner, string](1)
		assert.Equal(t, ET.Right[string](1), runRR(MonadChainFirst(one, F.Constant1[int](Of[lawOuter, lawInner, string]("x")))))
		assert.Equal(t, ET.Left[int]("e"), runRR(MonadChainFirst(one, F.Constant1[int](Left[lawOuter, lawInner, string]("e")))))
		assert.Equal(t, ET.Right[string](1), runRR(MonadChainFirstEitherK(one, F.Constant1[int](ET.Right[string]("x")))))
		assert.Equal(t, ET.Left[int]("e"), runRR(MonadChainFirstIOEitherK(one, F.Constant1[int](IOE.Left[string]("e")))))
		assert.Equal(t, ET.Right[string](1), runRR(MonadChainFirstIOK(one, F.Constant1[int](io.Of("x")))))
		assert.Equal(t, ET.Right[string](1), runRR(MonadChainFirstReaderK[lawInner, string](one, F.Constant1[int](reader.Of[lawOuter]("x")))))
		assert.Equal(t, ET.Right[string](1), MonadChainFirstLeftIOK(one, F.Constant1[string](io.Of("x")))(sampleOuter)(sampleInner)())
	})

	t.Run("Alt is associative and picks the first success", func(t *testing.T) {
		a := Left[lawOuter, lawInner, int]("a")
		b := Left[lawOuter, lawInner, int]("b")
		c := Right[lawOuter, lawInner, string](2)
		left := MonadAlt(MonadAlt(a, F.Constant(b)), F.Constant(c))
		right := MonadAlt(a, func() RR[int] { return MonadAlt(b, F.Constant(c)) })
		assert.Equal(t, runRR(left), runRR(right))
		assert.Equal(t, ET.Left[int]("b"), runRR(MonadAlt(a, F.Constant(b))))
		assert.Equal(t, ET.Right[string](2), runRR(Alt(F.Constant(b))(c)))
	})

	t.Run("Monad and curried variants agree", func(t *testing.T) {
		ma := Asks[lawInner, string](func(o lawOuter) int { return o.factor })
		k := func(n int) RR[string] { return Of[lawOuter, lawInner, string](strconv.Itoa(n)) }
		assert.Equal(t, runRR(Map[lawOuter, lawInner, string](strconv.Itoa)(ma)), runRR(MonadMap(ma, strconv.Itoa)))
		assert.Equal(t, runRR(MapTo[lawOuter, lawInner, string, int]("x")(ma)), runRR(MonadMapTo(ma, "x")))
		assert.Equal(t, runRR(Chain(k)(ma)), runRR(MonadChain(ma, k)))
		assert.Equal(t, runRR(ChainFirst(k)(ma)), runRR(MonadTap(ma, k)))
		assert.Equal(t, ET.Left[int](1), runRR2(MonadMapLeft(Left[lawOuter, lawInner, int]("e"), S.Size)))
		recover := func(e string) ReaderReaderIOEither[lawOuter, lawInner, int, int] {
			return Right[lawOuter, lawInner, int](S.Size(e))
		}
		assert.Equal(t, ET.Right[int](3), runRR2(MonadChainLeft(Left[lawOuter, lawInner, int]("abc"), recover)))
		assert.Equal(t, ET.Right[int](3), runRR2(ChainLeft(recover)(Left[lawOuter, lawInner, int]("abc"))))
		assert.Equal(t, ET.Left[int]("e"), runRR(MonadChainFirstLeft(Left[lawOuter, lawInner, int]("e"), recover)))
	})
}

func runRR2[A any](ma ReaderReaderIOEither[lawOuter, lawInner, int, A]) Either[int, A] {
	return ma(sampleOuter)(sampleInner)()
}

func TestMonoidLaws_Success(t *testing.T) {
	sum := N.MonoidSum[int]()
	values := A(
		Of[lawOuter, lawInner, string](1),
		Asks[lawInner, string](func(o lawOuter) int { return o.factor }),
		Left[lawOuter, lawInner, int]("e"),
	)
	monoids := map[string]Monoid[lawOuter, lawInner, string, int]{
		"ApplicativeMonoid":    ApplicativeMonoid[lawOuter, lawInner, string](sum),
		"ApplicativeMonoidSeq": ApplicativeMonoidSeq[lawOuter, lawInner, string](sum),
		"ApplicativeMonoidPar": ApplicativeMonoidPar[lawOuter, lawInner, string](sum),
		"AlternativeMonoid":    AlternativeMonoid[lawOuter, lawInner, string](sum),
		"AltMonoid":            AltMonoid(F.Constant(Left[lawOuter, lawInner, int]("zero"))),
	}
	for name, m := range monoids {
		t.Run(name+" is associative and has an identity", func(t *testing.T) {
			// identity is checked on successful values, Alt based monoids keep the last error
			for _, a := range values[:2] {
				assert.Equal(t, runRR(a), runRR(m.Concat(m.Empty(), a)))
				assert.Equal(t, runRR(a), runRR(m.Concat(a, m.Empty())))
			}
			for _, a := range values {
				for _, b := range values {
					for _, c := range values {
						assert.Equal(t,
							runRR(m.Concat(m.Concat(a, b), c)),
							runRR(m.Concat(a, m.Concat(b, c))),
						)
					}
				}
			}
		})
	}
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
