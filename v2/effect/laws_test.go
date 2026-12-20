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

package effect_test

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"testing"

	RIOR "github.com/IBM/fp-go/v2/context/readerioresult"
	E "github.com/IBM/fp-go/v2/effect"
	ET "github.com/IBM/fp-go/v2/effect/testing"
	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioresult"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerio"
	"github.com/IBM/fp-go/v2/readerresult"
	"github.com/IBM/fp-go/v2/result"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

type lawDeps struct {
	Factor int
}

var errLaw = errors.New("law failure")

func lawEq[A comparable](t *testing.T) EQ.Eq[E.Effect[lawDeps, A]] {
	return ET.Eq(EQ.FromStrictEquals[A](), lawDeps{Factor: 3}, t.Context())
}

func lawScale(a int) E.Effect[lawDeps, int] {
	return E.Asks(func(d lawDeps) int { return a * d.Factor })
}

func lawFailOnNegative(a int) E.Effect[lawDeps, int] {
	return F.Ternary(N.MoreThan(-1), E.Of[lawDeps, int], F.Constant1[int](E.Fail[lawDeps, int](errLaw)))(a)
}

func TestMonadLaws_Success(t *testing.T) {
	t.Run("functor, applicative and monad laws hold", func(t *testing.T) {
		laws := ET.AssertLaws(t,
			EQ.FromStrictEquals[int](),
			EQ.FromStrictEquals[string](),
			EQ.FromStrictEquals[int](),
			strconv.Itoa,
			S.Size,
			lawDeps{Factor: 2},
			t.Context(),
		)
		for i := range 10 {
			assert.True(t, laws(i*11-20))
		}
	})
}

func TestMonadLaws_Integration(t *testing.T) {
	eq := lawEq[int](t)
	samples := []E.Effect[lawDeps, int]{
		E.Of[lawDeps](4),
		E.Fail[lawDeps, int](errLaw),
		lawScale(5),
		E.Asks(func(d lawDeps) int { return d.Factor }),
	}

	t.Run("Map equals Chain composed with Of", func(t *testing.T) {
		for _, m := range samples {
			assert.True(t, eq.Equals(
				E.Map[lawDeps](N.Add(1))(m),
				E.Chain(F.Flow2(N.Add(1), E.Of[lawDeps, int]))(m),
			))
		}
	})

	t.Run("Ap, ApSeq and ApPar are consistent with Chain", func(t *testing.T) {
		fabs := []E.Effect[lawDeps, func(int) int]{
			E.Of[lawDeps](N.Mul(2)),
			E.Fail[lawDeps, func(int) int](errLaw),
		}
		for _, fab := range fabs {
			for _, fa := range samples {
				viaChain := E.Chain(func(f func(int) int) E.Effect[lawDeps, int] {
					return E.Map[lawDeps](f)(fa)
				})(fab)
				assert.True(t, eq.Equals(viaChain, E.Ap[int](fa)(fab)))
				assert.True(t, eq.Equals(viaChain, E.ApSeq[int](fa)(fab)))
				assert.True(t, eq.Equals(viaChain, E.ApPar[int](fa)(fab)))
			}
		}
	})

	t.Run("Chain is associative with failing arrows", func(t *testing.T) {
		for _, m := range samples {
			assert.True(t, eq.Equals(
				F.Pipe2(m, E.Chain(lawFailOnNegative), E.Chain(lawScale)),
				E.Chain(F.Flow2(lawFailOnNegative, E.Chain(lawScale)))(m),
			))
		}
	})

	t.Run("Flatten equals Chain of Identity", func(t *testing.T) {
		for _, m := range samples {
			mm := E.Map[lawDeps](lawScale)(m)
			assert.True(t, eq.Equals(E.Flatten(mm), E.Chain(F.Identity[E.Effect[lawDeps, int]])(mm)))
		}
	})
}

func TestAltLaws_Success(t *testing.T) {
	eq := lawEq[int](t)
	samples := []E.Effect[lawDeps, int]{
		E.Of[lawDeps](1),
		E.Fail[lawDeps, int](errLaw),
		lawScale(7),
	}

	t.Run("Alt is associative", func(t *testing.T) {
		for _, a := range samples {
			for _, b := range samples {
				for _, c := range samples {
					assert.True(t, eq.Equals(
						E.MonadAlt(E.MonadAlt(a, F.Constant(b)), F.Constant(c)),
						E.MonadAlt(a, F.Constant(E.MonadAlt(b, F.Constant(c)))),
					))
				}
			}
		}
	})

	t.Run("monoids satisfy identity and associativity", func(t *testing.T) {
		monoids := []E.Monoid[E.Effect[lawDeps, int]]{
			E.ApplicativeMonoid[lawDeps](N.MonoidSum[int]()),
			E.AlternativeMonoid[lawDeps](N.MonoidSum[int]()),
			E.AltMonoid(F.Constant(E.Fail[lawDeps, int](errLaw))),
		}
		for _, m := range monoids {
			for _, a := range samples {
				for _, b := range samples {
					for _, c := range samples {
						assert.True(t, eq.Equals(m.Concat(m.Concat(a, b), c), m.Concat(a, m.Concat(b, c))))
					}
				}
			}
		}
		// identity holds for every sample in the applicative and alt monoids
		for _, m := range []E.Monoid[E.Effect[lawDeps, int]]{monoids[0], monoids[2]} {
			for _, a := range samples {
				assert.True(t, eq.Equals(a, m.Concat(a, m.Empty())))
				assert.True(t, eq.Equals(a, m.Concat(m.Empty(), a)))
			}
		}
	})

	t.Run("alternative monoid has identity for successes and recovers failures", func(t *testing.T) {
		m := E.AlternativeMonoid[lawDeps](N.MonoidSum[int]())
		for _, a := range []E.Effect[lawDeps, int]{samples[0], samples[2]} {
			assert.True(t, eq.Equals(a, m.Concat(a, m.Empty())))
			assert.True(t, eq.Equals(a, m.Concat(m.Empty(), a)))
		}
		assert.True(t, eq.Equals(m.Empty(), m.Concat(samples[1], m.Empty())))
		assert.True(t, eq.Equals(m.Empty(), m.Concat(m.Empty(), samples[1])))
	})
}

func TestTraverseLaws_Success(t *testing.T) {
	eq := lawEq[string](t)
	eqArr := ET.Eq(EQ.FromEquals(func(l, r []int) bool { return assert.ObjectsAreEqual(l, r) }), lawDeps{Factor: 3}, t.Context())
	input := []int{1, 2, 3}

	t.Run("traverse with Of equals Of", func(t *testing.T) {
		for _, trav := range []func(E.Kleisli[lawDeps, int, int]) E.Kleisli[lawDeps, []int, []int]{
			E.TraverseArray[lawDeps, int, int],
			E.TraverseArraySeq[lawDeps, int, int],
			E.TraverseArrayPar[lawDeps, int, int],
			F.Bind1st(E.TraverseArrayParN[lawDeps, int, int], 2),
		} {
			assert.True(t, eqArr.Equals(E.Of[lawDeps](input), trav(E.Of[lawDeps, int])(input)))
			assert.True(t, eqArr.Equals(E.Of[lawDeps]([]int{3, 6, 9}), trav(lawScale)(input)))
			assert.True(t, eqArr.Equals(E.Fail[lawDeps, []int](errLaw), trav(lawFailOnNegative)([]int{1, -1, 2})))
		}
	})

	t.Run("traversal results compose with Map", func(t *testing.T) {
		assert.True(t, eq.Equals(
			F.Pipe2(input, E.TraverseArraySeq(lawScale), E.Map[lawDeps](F.Flow2(func(as []int) int { return len(as) }, strconv.Itoa))),
			E.Of[lawDeps]("3"),
		))
	})
}

// TestLiftMorphisms_Success checks that the lifting functions preserve Of and Chain.
func TestLiftMorphisms_Success(t *testing.T) {
	eq := lawEq[int](t)
	f := N.Add(10)

	t.Run("FromResult preserves Of and Chain", func(t *testing.T) {
		k := F.Flow2(f, result.Of[int])
		for _, m := range []result.Result[int]{result.Of(1), result.Left[int](errLaw)} {
			assert.True(t, eq.Equals(
				E.FromResult[lawDeps](result.Chain(k)(m)),
				E.Chain(F.Flow2(k, E.FromResult[lawDeps, int]))(E.FromResult[lawDeps](m)),
			))
		}
		assert.True(t, eq.Equals(E.FromResult[lawDeps](result.Of(5)), E.Of[lawDeps](5)))
	})

	t.Run("FromIO preserves Of and Chain", func(t *testing.T) {
		k := F.Flow2(f, io.Of[int])
		assert.True(t, eq.Equals(E.FromIO[lawDeps](io.Of(5)), E.Of[lawDeps](5)))
		assert.True(t, eq.Equals(
			E.FromIO[lawDeps](io.Chain(k)(io.Of(1))),
			E.Chain(F.Flow2(k, E.FromIO[lawDeps, int]))(E.FromIO[lawDeps](io.Of(1))),
		))
	})

	t.Run("FromIOResult preserves Of and Chain", func(t *testing.T) {
		k := F.Flow2(f, ioresult.Of[int])
		for _, m := range []ioresult.IOResult[int]{ioresult.Of(1), ioresult.Left[int](errLaw)} {
			assert.True(t, eq.Equals(
				E.FromIOResult[lawDeps](ioresult.Chain(k)(m)),
				E.Chain(F.Flow2(k, E.FromIOResult[lawDeps, int]))(E.FromIOResult[lawDeps](m)),
			))
		}
		assert.True(t, eq.Equals(E.FromIOResult[lawDeps](ioresult.Of(5)), E.Of[lawDeps](5)))
	})

	t.Run("FromThunk preserves Of and Chain", func(t *testing.T) {
		k := F.Flow2(f, RIOR.Of[int])
		for _, m := range []E.Thunk[int]{RIOR.Of(1), RIOR.Left[int](errLaw)} {
			assert.True(t, eq.Equals(
				E.FromThunk[lawDeps](RIOR.Chain(k)(m)),
				E.Chain(F.Flow2(k, E.FromThunk[lawDeps, int]))(E.FromThunk[lawDeps](m)),
			))
		}
		assert.True(t, eq.Equals(E.FromThunk[lawDeps](RIOR.Of(5)), E.Of[lawDeps](5)))
	})

	t.Run("FromReader preserves Of and Chain", func(t *testing.T) {
		m := func(d lawDeps) int { return d.Factor }
		k := func(a int) reader.Reader[lawDeps, int] { return func(d lawDeps) int { return a * d.Factor } }
		assert.True(t, eq.Equals(E.FromReader(reader.Of[lawDeps](5)), E.Of[lawDeps](5)))
		assert.True(t, eq.Equals(
			E.FromReader(reader.Chain(k)(m)),
			E.Chain(F.Flow2(k, E.FromReader[lawDeps, int]))(E.FromReader(m)),
		))
	})

	t.Run("FromReaderResult preserves Of and Chain", func(t *testing.T) {
		k := F.Flow2(lawFailOnNegativeRR, readerresult.Map[lawDeps](f))
		for _, m := range []readerresult.ReaderResult[lawDeps, int]{readerresult.Of[lawDeps](1), readerresult.Of[lawDeps](-1)} {
			assert.True(t, eq.Equals(
				E.FromReaderResult(readerresult.Chain(k)(m)),
				E.Chain(F.Flow2(k, E.FromReaderResult[lawDeps, int]))(E.FromReaderResult(m)),
			))
		}
		assert.True(t, eq.Equals(E.FromReaderResult(readerresult.Of[lawDeps](5)), E.Of[lawDeps](5)))
	})

	t.Run("FromReaderIO preserves Of and Chain", func(t *testing.T) {
		k := F.Flow2(f, readerio.Of[lawDeps, int])
		m := readerio.Asks(func(d lawDeps) int { return d.Factor })
		assert.True(t, eq.Equals(E.FromReaderIO(readerio.Of[lawDeps](5)), E.Of[lawDeps](5)))
		assert.True(t, eq.Equals(
			E.FromReaderIO(readerio.Chain(k)(m)),
			E.Chain(F.Flow2(k, E.FromReaderIO[lawDeps, int]))(E.FromReaderIO(m)),
		))
	})
}

func lawFailOnNegativeRR(a int) readerresult.ReaderResult[lawDeps, int] {
	return F.Ternary(N.MoreThan(-1), readerresult.Of[lawDeps, int], F.Constant1[int](readerresult.Left[lawDeps, int](errLaw)))(a)
}

func TestDerivedOps_Success(t *testing.T) {
	eq := lawEq[int](t)

	t.Run("ChainFirst and Tap keep the original value", func(t *testing.T) {
		assert.True(t, eq.Equals(E.Of[lawDeps](4), E.ChainFirst(lawScale)(E.Of[lawDeps](4))))
		assert.True(t, eq.Equals(E.Of[lawDeps](4), E.Tap(lawScale)(E.Of[lawDeps](4))))
		assert.True(t, eq.Equals(E.Fail[lawDeps, int](errLaw), E.ChainFirst(lawFailOnNegative)(E.Of[lawDeps](-4))))
	})

	t.Run("Bind and Let match their manual equivalents", func(t *testing.T) {
		setter := func(v int) func(int) int { return N.Add(v) }
		assert.True(t, eq.Equals(
			E.Bind(setter, lawScale)(E.Of[lawDeps](2)),
			E.Chain(func(s int) E.Effect[lawDeps, int] { return E.Map[lawDeps](F.Flip(setter)(s))(lawScale(s)) })(E.Of[lawDeps](2)),
		))
		assert.True(t, eq.Equals(
			E.Let[lawDeps](setter, N.Mul(5))(E.Of[lawDeps](2)),
			E.Of[lawDeps](12),
		))
		assert.True(t, eq.Equals(
			E.ApS(setter, lawScale(4))(E.Of[lawDeps](2)),
			E.Of[lawDeps](14),
		))
	})

	t.Run("ChainLeft and Alt hit the failure branch only", func(t *testing.T) {
		recover := F.Constant1[error](E.Of[lawDeps](0))
		assert.True(t, eq.Equals(E.Of[lawDeps](0), E.ChainLeft(recover)(E.Fail[lawDeps, int](errLaw))))
		assert.True(t, eq.Equals(E.Of[lawDeps](1), E.ChainLeft(recover)(E.Of[lawDeps](1))))
	})
}

type effectLog struct {
	steps []string
}

func (l *effectLog) io(name string, v int) io.IO[int] {
	return func() int {
		l.steps = append(l.steps, name)
		return v
	}
}

func (l *effectLog) eff(name string, v int) E.Effect[lawDeps, int] {
	return E.FromIO[lawDeps](l.io(name, v))
}

func (l *effectLog) fail(name string) E.Effect[lawDeps, int] {
	return E.Chain(F.Constant1[int](E.Fail[lawDeps, int](errLaw)))(l.eff(name, 0))
}

func lawRun[A any](ctx context.Context, eff E.Effect[lawDeps, A]) result.Result[A] {
	return E.Provide[A](lawDeps{Factor: 3})(eff)(ctx)()
}

func TestLaziness_Success(t *testing.T) {
	t.Run("construction runs no effects and each run executes them once in order", func(t *testing.T) {
		log := &effectLog{}
		eff := F.Pipe3(
			log.eff("a", 1),
			E.Chain(func(a int) E.Effect[lawDeps, int] { return log.eff("b", a+1) }),
			E.ChainFirstIOK[lawDeps](func(int) io.IO[int] { return log.io("c", 0) }),
			E.ChainThunkK[lawDeps](func(a int) E.Thunk[int] { return RIOR.FromIO(log.io("d", a*10)) }),
		)
		assert.Empty(t, log.steps)
		assert.Equal(t, result.Of(20), lawRun(t.Context(), eff))
		assert.Equal(t, []string{"a", "b", "c", "d"}, log.steps)
		assert.Equal(t, result.Of(20), lawRun(t.Context(), eff))
		assert.Equal(t, []string{"a", "b", "c", "d", "a", "b", "c", "d"}, log.steps)
	})

	t.Run("MonadChainThunkIK runs the thunk once after the effect", func(t *testing.T) {
		log := &effectLog{}
		calls := 0
		eff := E.MonadChainThunkIK(log.eff("a", 2), func(a int) func(context.Context) func() (int, error) {
			countEffect(&calls)
			return func(context.Context) func() (int, error) {
				return func() (int, error) {
					log.steps = append(log.steps, "thunk")
					return a * 2, nil
				}
			}
		})
		assert.Empty(t, log.steps)
		assert.Equal(t, 0, calls)
		assert.Equal(t, result.Of(4), lawRun(t.Context(), eff))
		assert.Equal(t, []string{"a", "thunk"}, log.steps)
		assert.Equal(t, 1, calls)
	})

	t.Run("MonadChainThunkIK passes the runtime context", func(t *testing.T) {
		type key struct{}
		ctx := context.WithValue(t.Context(), key{}, 9)
		eff := E.MonadChainThunkIK(E.Of[lawDeps](1), func(a int) func(context.Context) func() (int, error) {
			return func(c context.Context) func() (int, error) {
				return func() (int, error) { return a + c.Value(key{}).(int), nil }
			}
		})
		assert.Equal(t, result.Of(10), lawRun(ctx, eff))
	})

	t.Run("TraverseArraySeq runs elements in order", func(t *testing.T) {
		log := &effectLog{}
		eff := E.TraverseArraySeq(func(a int) E.Effect[lawDeps, int] { return log.eff(strconv.Itoa(a), a) })([]int{1, 2, 3})
		assert.Empty(t, log.steps)
		assert.Equal(t, result.Of([]int{1, 2, 3}), lawRun(t.Context(), eff))
		assert.Equal(t, []string{"1", "2", "3"}, log.steps)
	})

	t.Run("TraverseArray variants pass the dependencies to every element", func(t *testing.T) {
		for _, trav := range []func(E.Kleisli[lawDeps, int, int]) E.Kleisli[lawDeps, []int, []int]{
			E.TraverseArraySeq[lawDeps, int, int],
			E.TraverseArrayPar[lawDeps, int, int],
			F.Bind1st(E.TraverseArrayParN[lawDeps, int, int], 2),
		} {
			assert.Equal(t, result.Of([]int{3, 6}), lawRun(t.Context(), trav(lawScale)([]int{1, 2})))
		}
	})

	t.Run("WithResource acquires and releases once per run", func(t *testing.T) {
		log := &effectLog{}
		released := []int{}
		withRes := E.WithResource[int](log.eff("acquire", 7), func(r int) E.Effect[lawDeps, int] {
			released = append(released, r)
			return log.eff("release", 0)
		})
		eff := withRes(func(r int) E.Effect[lawDeps, int] { return log.eff("use", r*2) })
		assert.Empty(t, log.steps)
		assert.Equal(t, result.Of(14), lawRun(t.Context(), eff))
		assert.Equal(t, []string{"acquire", "use", "release"}, log.steps)
		assert.Equal(t, []int{7}, released)
		assert.Equal(t, result.Of(14), lawRun(t.Context(), eff))
		assert.Equal(t, []int{7, 7}, released)
	})
}

func TestShortCircuit_Failure(t *testing.T) {
	t.Run("Chain, ChainFirst and ChainThunkIK skip the continuation after a failure", func(t *testing.T) {
		log := &effectLog{}
		eff := F.Pipe3(
			log.fail("a"),
			E.Chain(func(a int) E.Effect[lawDeps, int] { return log.eff("b", a) }),
			E.ChainFirst(func(a int) E.Effect[lawDeps, int] { return log.eff("c", a) }),
			E.ChainThunkK[lawDeps](func(a int) E.Thunk[int] { return RIOR.FromIO(log.io("d", a)) }),
		)
		assert.Equal(t, result.Left[int](errLaw), lawRun(t.Context(), eff))
		assert.Equal(t, []string{"a"}, log.steps)
	})

	t.Run("MonadChainThunkIK does not call f after a failure", func(t *testing.T) {
		log := &effectLog{}
		calls := 0
		eff := E.MonadChainThunkIK(log.fail("a"), func(a int) func(context.Context) func() (int, error) {
			countEffect(&calls)
			return func(context.Context) func() (int, error) {
				return func() (int, error) { return a, nil }
			}
		})
		assert.Equal(t, result.Left[int](errLaw), lawRun(t.Context(), eff))
		assert.Equal(t, 0, calls)
	})

	t.Run("MonadChainThunkIK propagates the error of the thunk", func(t *testing.T) {
		eff := E.MonadChainThunkIK(E.Of[lawDeps](1), func(int) func(context.Context) func() (int, error) {
			return func(context.Context) func() (int, error) {
				return func() (int, error) { return 0, errLaw }
			}
		})
		assert.Equal(t, result.Left[int](errLaw), lawRun(t.Context(), eff))
	})

	t.Run("TraverseArraySeq runs every effect in order and fails", func(t *testing.T) {
		log := &effectLog{}
		eff := E.TraverseArraySeq(func(a int) E.Effect[lawDeps, int] {
			if a > 1 {
				return log.fail(strconv.Itoa(a))
			}
			return log.eff(strconv.Itoa(a), a)
		})([]int{1, 2, 3})
		assert.Equal(t, result.Left[[]int](errLaw), lawRun(t.Context(), eff))
		assert.Equal(t, []string{"1", "2", "3"}, log.steps)
	})

	t.Run("WithResource is not used nor released when acquisition fails", func(t *testing.T) {
		log := &effectLog{}
		withRes := E.WithResource[int](log.fail("acquire"), func(int) E.Effect[lawDeps, int] { return log.eff("release", 0) })
		eff := withRes(func(r int) E.Effect[lawDeps, int] { return log.eff("use", r) })
		assert.Equal(t, result.Left[int](errLaw), lawRun(t.Context(), eff))
		assert.Equal(t, []string{"acquire"}, log.steps)
	})

	t.Run("WithResource releases when use fails", func(t *testing.T) {
		log := &effectLog{}
		withRes := E.WithResource[int](log.eff("acquire", 1), func(int) E.Effect[lawDeps, int] { return log.eff("release", 0) })
		eff := withRes(func(int) E.Effect[lawDeps, int] { return log.fail("use") })
		assert.Equal(t, result.Left[int](errLaw), lawRun(t.Context(), eff))
		assert.Equal(t, []string{"acquire", "use", "release"}, log.steps)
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
