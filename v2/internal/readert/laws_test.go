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

package readert_test

import (
	"strconv"
	"sync"
	"testing"

	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/identity"
	ML "github.com/IBM/fp-go/v2/internal/monad/testing"
	"github.com/IBM/fp-go/v2/internal/readert"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/IBM/fp-go/v2/readerioeither"
	"github.com/stretchr/testify/assert"
)

// Rd is ReaderT over the identity monad, i.e. the plain Reader monad
type Rd[A any] = func(int) A

// RIO is ReaderT over IO
type RIO[A any] = func(int) io.IO[A]

// ROpt is ReaderT over Option
type ROpt[A any] = func(int) option.Option[A]

func rdOf[A any](a A) Rd[A] { return readert.MonadOf[Rd[A]](identity.Of[A], a) }

func rdMap[A, B any](fa Rd[A], f func(A) B) Rd[B] {
	return readert.MonadMap[Rd[A], Rd[B]](identity.MonadMap[A, B], fa, f)
}

func rdMapC[A, B any](f func(A) B) func(Rd[A]) Rd[B] {
	return readert.Map[Rd[A], Rd[B]](identity.Map[A, B], f)
}

func rdChain[A, B any](fa Rd[A], f func(A) Rd[B]) Rd[B] {
	return readert.MonadChain[Rd[A], Rd[B]](identity.MonadChain[A, B], fa, f)
}

func rdChainC[A, B any](f func(A) Rd[B]) func(Rd[A]) Rd[B] {
	return readert.Chain[Rd[A], Rd[B]](identity.Chain[A, B], f)
}

func rdAp[A, B any](fab Rd[func(A) B], fa Rd[A]) Rd[B] {
	return readert.MonadAp[Rd[A], Rd[B], Rd[func(A) B], int, A](identity.MonadAp[B, A], fab, fa)
}

func rdApC[A, B any](fa Rd[A]) func(Rd[func(A) B]) Rd[B] {
	return readert.Ap[Rd[A], Rd[B], Rd[func(A) B], int, A](identity.Ap[B, A], fa)
}

func rdChainFirst[A, B any](fa Rd[A], f func(A) Rd[B]) Rd[A] {
	return readert.MonadChainFirst[Rd[A], Rd[B]](identity.MonadChainFirst[A, B], fa, f)
}

func rdChainFirstC[A, B any](f func(A) Rd[B]) func(Rd[A]) Rd[A] {
	return readert.ChainFirst[Rd[A], Rd[B]](identity.ChainFirst[A, B], f)
}

func rdEq[A comparable](r int) eq.Eq[Rd[A]] {
	return eq.FromEquals(func(x, y Rd[A]) bool { return x(r) == y(r) })
}

func rioOf[A any](a A) RIO[A] { return readert.MonadOf[RIO[A]](io.Of[A], a) }

func rioMap[A, B any](fa RIO[A], f func(A) B) RIO[B] {
	return readert.MonadMap[RIO[A], RIO[B]](io.MonadMap[A, B], fa, f)
}

func rioMapC[A, B any](f func(A) B) func(RIO[A]) RIO[B] {
	return readert.Map[RIO[A], RIO[B]](io.Map[A, B], f)
}

func rioChain[A, B any](fa RIO[A], f func(A) RIO[B]) RIO[B] {
	return readert.MonadChain[RIO[A], RIO[B]](io.MonadChain[A, B], fa, f)
}

func rioChainC[A, B any](f func(A) RIO[B]) func(RIO[A]) RIO[B] {
	return readert.Chain[RIO[A], RIO[B]](io.Chain[A, B], f)
}

// rioAp uses the sequential io.MonadApSeq, so effect order is deterministic in the tests
func rioAp[A, B any](fab RIO[func(A) B], fa RIO[A]) RIO[B] {
	return readert.MonadAp[RIO[A], RIO[B], RIO[func(A) B], int, A](io.MonadApSeq[A, B], fab, fa)
}

// rioApC uses the sequential io.ApSeq, so effect order is deterministic in the tests
func rioApC[A, B any](fa RIO[A]) func(RIO[func(A) B]) RIO[B] {
	return readert.Ap[RIO[A], RIO[B], RIO[func(A) B], int, A](io.ApSeq[B, A], fa)
}

func rioChainFirst[A, B any](fa RIO[A], f func(A) RIO[B]) RIO[A] {
	return readert.MonadChainFirst[RIO[A], RIO[B]](io.MonadChainFirst[A, B], fa, f)
}

func rioChainFirstC[A, B any](f func(A) RIO[B]) func(RIO[A]) RIO[A] {
	return readert.ChainFirst[RIO[A], RIO[B]](io.ChainFirst[A, B], f)
}

func rioFromReader[A any](ma Rd[A]) RIO[A] {
	return readert.MonadFromReader[Rd[A], RIO[A]](io.Of[A], ma)
}

func rioFromReaderC[A any](ma Rd[A]) RIO[A] {
	return readert.FromReader[Rd[A], RIO[A]](io.Of[A])(ma)
}

func rioEq[A comparable](r int) eq.Eq[RIO[A]] {
	return eq.FromEquals(func(x, y RIO[A]) bool { return x(r)() == y(r)() })
}

func roOf[A any](a A) ROpt[A] { return readert.MonadOf[ROpt[A]](option.Of[A], a) }

func roMap[A, B any](fa ROpt[A], f func(A) B) ROpt[B] {
	return readert.MonadMap[ROpt[A], ROpt[B]](option.MonadMap[A, B], fa, f)
}

func roChain[A, B any](fa ROpt[A], f func(A) ROpt[B]) ROpt[B] {
	return readert.MonadChain[ROpt[A], ROpt[B]](option.MonadChain[A, B], fa, f)
}

func roAp[A, B any](fab ROpt[func(A) B], fa ROpt[A]) ROpt[B] {
	return readert.MonadAp[ROpt[A], ROpt[B], ROpt[func(A) B], int, A](option.MonadAp[B, A], fab, fa)
}

func roChainFirst[A, B any](fa ROpt[A], f func(A) ROpt[B]) ROpt[A] {
	return readert.MonadChainFirst[ROpt[A], ROpt[B]](option.MonadChainFirst[A, B], fa, f)
}

func roEq[A comparable](r int) eq.Eq[ROpt[A]] {
	return eq.FromEquals(func(x, y ROpt[A]) bool { return x(r) == y(r) })
}

var (
	ab = strconv.Itoa
	bc = func(s string) bool { return len(s)%2 == 0 }
)

func TestMonadLaws_Identity(t *testing.T) {
	for _, r := range []int{0, 1, 42} {
		laws := ML.AssertLaws(t,
			rdEq[int](r), rdEq[string](r), rdEq[bool](r),
			rdOf[int], rdOf[string], rdOf[bool],
			rdOf[func(int) int], rdOf[func(int) string], rdOf[func(string) bool], rdOf[func(func(int) string) string],
			rdMap[int, int], rdMap[int, string], rdMap[int, bool], rdMap[string, bool],
			rdMap[func(string) bool, func(func(int) string) func(int) bool],
			rdChain[int, int], rdChain[int, string], rdChain[int, bool], rdChain[string, bool],
			rdAp[int, int], rdAp[int, string], rdAp[string, bool], rdAp[int, bool],
			rdAp[func(int) string, string], rdAp[func(int) string, func(int) bool],
			ab, bc,
		)
		for _, a := range []int{0, 7, 123} {
			assert.True(t, laws(a))
		}
	}
}

func TestMonadLaws_IO(t *testing.T) {
	for _, r := range []int{0, 1, 42} {
		laws := ML.AssertLaws(t,
			rioEq[int](r), rioEq[string](r), rioEq[bool](r),
			rioOf[int], rioOf[string], rioOf[bool],
			rioOf[func(int) int], rioOf[func(int) string], rioOf[func(string) bool], rioOf[func(func(int) string) string],
			rioMap[int, int], rioMap[int, string], rioMap[int, bool], rioMap[string, bool],
			rioMap[func(string) bool, func(func(int) string) func(int) bool],
			rioChain[int, int], rioChain[int, string], rioChain[int, bool], rioChain[string, bool],
			rioAp[int, int], rioAp[int, string], rioAp[string, bool], rioAp[int, bool],
			rioAp[func(int) string, string], rioAp[func(int) string, func(int) bool],
			ab, bc,
		)
		for _, a := range []int{0, 7, 123} {
			assert.True(t, laws(a))
		}
	}
}

func TestMonadLaws_Option(t *testing.T) {
	for _, r := range []int{0, 1, 42} {
		laws := ML.AssertLaws(t,
			roEq[int](r), roEq[string](r), roEq[bool](r),
			roOf[int], roOf[string], roOf[bool],
			roOf[func(int) int], roOf[func(int) string], roOf[func(string) bool], roOf[func(func(int) string) string],
			roMap[int, int], roMap[int, string], roMap[int, bool], roMap[string, bool],
			roMap[func(string) bool, func(func(int) string) func(int) bool],
			roChain[int, int], roChain[int, string], roChain[int, bool], roChain[string, bool],
			roAp[int, int], roAp[int, string], roAp[string, bool], roAp[int, bool],
			roAp[func(int) string, string], roAp[func(int) string, func(int) bool],
			ab, bc,
		)
		for _, a := range []int{0, 7, 123} {
			assert.True(t, laws(a))
		}
	}
}

// addEnv is a Kleisli arrow that adds the environment to its input
func addEnv(a int) Rd[int] { return func(r int) int { return a + r } }

// mulEnv is a Kleisli arrow that multiplies its input with the environment
func mulEnv(a int) Rd[int] { return func(r int) int { return a * r } }

func TestEnvironmentMonadLaws_Identity(t *testing.T) {
	m := func(r int) int { return r + 1 }
	for _, r := range []int{0, 3, 10} {
		t.Run("left identity", func(t *testing.T) {
			assert.Equal(t, addEnv(5)(r), rdChain(rdOf(5), addEnv)(r))
		})
		t.Run("right identity", func(t *testing.T) {
			assert.Equal(t, m(r), rdChain(m, rdOf[int])(r))
		})
		t.Run("associativity", func(t *testing.T) {
			assert.Equal(t,
				rdChain(rdChain(m, addEnv), mulEnv)(r),
				rdChain(m, func(a int) Rd[int] { return rdChain(addEnv(a), mulEnv) })(r),
			)
		})
		t.Run("map is chain of of", func(t *testing.T) {
			assert.Equal(t,
				rdMap(m, ab)(r),
				rdChain(m, func(a int) Rd[string] { return rdOf(ab(a)) })(r),
			)
		})
		t.Run("ap is consistent with chain", func(t *testing.T) {
			fab := rdMap(m, func(x int) func(int) int { return func(y int) int { return x*100 + y } })
			assert.Equal(t,
				rdChain(fab, func(h func(int) int) Rd[int] { return rdMap(mulEnv(2), h) })(r),
				rdAp(fab, mulEnv(2))(r),
			)
		})
		t.Run("curried variants match monadic variants", func(t *testing.T) {
			fab := rdMap(m, func(x int) func(int) int { return func(y int) int { return x - y } })
			assert.Equal(t, rdMap(m, ab)(r), rdMapC(ab)(m)(r))
			assert.Equal(t, rdChain(m, addEnv)(r), rdChainC(addEnv)(m)(r))
			assert.Equal(t, rdAp(fab, mulEnv(3))(r), rdApC[int, int](mulEnv(3))(fab)(r))
			assert.Equal(t, rdChainFirst(m, addEnv)(r), rdChainFirstC(addEnv)(m)(r))
		})
	}
}

func TestChainFirst_Success(t *testing.T) {
	t.Run("keeps the original value", func(t *testing.T) {
		assert.Equal(t, 4, rdChainFirst(addEnv(1), mulEnv)(3))
		assert.Equal(t, 4, rdChainFirstC(mulEnv)(addEnv(1))(3))
	})

	t.Run("runs the effect of the second computation with the same environment", func(t *testing.T) {
		var seen []int
		f := func(a int) RIO[string] {
			return func(r int) io.IO[string] {
				return func() string { recordEffect(&seen, a, r); return "ignored" }
			}
		}
		assert.Equal(t, 5, rioChainFirst(rioOf(5), f)(7)())
		assert.Equal(t, 5, rioChainFirstC(f)(rioOf(5))(8)())
		assert.Equal(t, []int{5, 7, 5, 8}, seen)
	})
}

func TestChainFirst_Failure(t *testing.T) {
	t.Run("fails if the second computation fails", func(t *testing.T) {
		none := func(int) ROpt[string] { return func(int) option.Option[string] { return option.None[string]() } }
		assert.Equal(t, option.None[int](), roChainFirst(roOf(1), none)(0))
	})

	t.Run("does not call f if the first computation fails", func(t *testing.T) {
		called := false
		first := func(int) option.Option[int] { return option.None[int]() }
		res := roChainFirst(first, func(int) ROpt[int] { called = true; return roOf(1) })(0)
		assert.Equal(t, option.None[int](), res)
		assert.False(t, called)
	})
}

// logRd creates a reader that records the evaluation of the reader function itself
func logRd(log *[]string, name string) Rd[int] {
	return func(r int) int {
		recordEffect(log, name)
		return r
	}
}

func TestAp_EvaluationOrder(t *testing.T) {
	t.Run("MonadAp evaluates the function reader first", func(t *testing.T) {
		var log []string
		fab := rdMap(logRd(&log, "fab"), func(a int) func(int) int { return func(b int) int { return a + b } })
		assert.Equal(t, 4, rdAp(fab, logRd(&log, "fa"))(2))
		assert.Equal(t, []string{"fab", "fa"}, log)
	})

	t.Run("Ap evaluates the value reader first", func(t *testing.T) {
		var log []string
		fab := rdMap(logRd(&log, "fab"), func(a int) func(int) int { return func(b int) int { return a + b } })
		assert.Equal(t, 4, rdApC[int, int](logRd(&log, "fa"))(fab)(2))
		assert.Equal(t, []string{"fa", "fab"}, log)
	})

	t.Run("IO effects of Ap run function first", func(t *testing.T) {
		var log []string
		eff := func(name string, v int) RIO[int] {
			return func(r int) io.IO[int] { return func() int { recordEffect(&log, name); return v + r } }
		}
		fab := rioMap(eff("fab", 1), func(a int) func(int) int { return func(b int) int { return a*10 + b } })
		assert.Equal(t, 23, rioAp(fab, eff("fa", 2))(1)())
		assert.Equal(t, 23, rioApC[int, int](eff("fa", 2))(fab)(1)())
		assert.Equal(t, []string{"fab", "fa", "fab", "fa"}, log)
	})
}

func TestLaziness(t *testing.T) {
	t.Run("reader is not run at construction", func(t *testing.T) {
		count := 0
		m := func(r int) int { countEffect(&count); return r }
		k := func(a int) Rd[int] { return func(r int) int { countEffect(&count); return a + r } }

		comps := []Rd[int]{
			rdMap(m, N2),
			rdMapC(N2)(m),
			rdChain(m, k),
			rdChainC(k)(m),
			rdChainFirst(m, k),
			rdChainFirstC(k)(m),
			rdAp(rdOf(N2), m),
			rdApC[int, int](m)(rdOf(N2)),
		}
		assert.Equal(t, 0, count)
		for _, c := range comps {
			c(1)
		}
		assert.Equal(t, 12, count)
	})

	t.Run("IO is not run before execution", func(t *testing.T) {
		count := 0
		m := func(r int) io.IO[int] { return func() int { countEffect(&count); return r } }
		comps := []RIO[int]{
			rioMap(m, N2),
			rioMapC(N2)(m),
			rioChain(m, rioOf[int]),
			rioChainC(rioOf[int])(m),
			rioChainFirst(m, rioOf[int]),
			rioChainFirstC(rioOf[int])(m),
			rioAp(rioOf(N2), m),
			rioApC[int, int](m)(rioOf(N2)),
		}
		ios := make([]io.IO[int], len(comps))
		for i, c := range comps {
			ios[i] = c(1)
		}
		assert.Equal(t, 0, count)
		for _, i := range ios {
			i()
		}
		assert.Equal(t, len(comps), count)
	})

	t.Run("FromReader does not run the reader at construction", func(t *testing.T) {
		count := 0
		r := func(e int) int { countEffect(&count); return e }
		lifted := rioFromReader(r)
		liftedC := rioFromReaderC(r)
		assert.Equal(t, 0, count)
		assert.Equal(t, 3, lifted(3)())
		assert.Equal(t, 4, liftedC(4)())
		assert.Equal(t, 2, count)
	})
}

// N2 doubles an int
func N2(a int) int { return a * 2 }

func TestFromReader_MonadMorphism(t *testing.T) {
	for _, r := range []int{0, 5} {
		t.Run("preserves of", func(t *testing.T) {
			assert.True(t, rioEq[int](r).Equals(rioOf(3), rioFromReader(reader.Of[int](3))))
			assert.True(t, rioEq[int](r).Equals(rioOf(3), rioFromReaderC(reader.Of[int](3))))
		})
		t.Run("preserves chain", func(t *testing.T) {
			m := func(e int) int { return e + 1 }
			assert.True(t, rioEq[int](r).Equals(
				rioFromReader(reader.MonadChain(m, addEnv)),
				rioChain(rioFromReader(m), F.Flow2(addEnv, rioFromReader[int])),
			))
		})
	}
}

func TestSequence_Success(t *testing.T) {
	t.Run("Sequence flips the reader layers", func(t *testing.T) {
		ma := func(r2 string) io.IO[func(int) io.IO[string]] {
			return io.Of(func(r1 int) io.IO[string] { return io.Of(r2 + strconv.Itoa(r1)) })
		}
		flipped := readert.Sequence(io.Chain[func(int) io.IO[string], string], ma)
		assert.Equal(t, "a1", flipped(1)("a")())
		assert.Equal(t, ma("b")()(2)(), flipped(2)("b")())
	})

	t.Run("SequenceReader flips plain readers", func(t *testing.T) {
		ma := func(r2 string) func(int) string {
			return func(r1 int) string { return r2 + strconv.Itoa(r1) }
		}
		flipped := readert.SequenceReader(identity.Map[func(int) string, string], ma)
		assert.Equal(t, "x9", flipped(9)("x"))
	})

	t.Run("SequenceReader over option", func(t *testing.T) {
		ma := func(r2 string) option.Option[func(int) string] {
			if r2 == "" {
				return option.None[func(int) string]()
			}
			return option.Some(func(r1 int) string { return r2 + strconv.Itoa(r1) })
		}
		flipped := readert.SequenceReader(option.Map[func(int) string, string], ma)
		assert.Equal(t, option.Some("y3"), flipped(3)("y"))
		assert.Equal(t, option.None[string](), flipped(3)(""))
	})
}

func TestTraverse_Success(t *testing.T) {
	t.Run("Traverse applies f and flips the layers", func(t *testing.T) {
		ma := func(r2 string) io.IO[int] { return io.Of(len(r2)) }
		f := func(a int) func(int) io.IO[string] {
			return func(r1 int) io.IO[string] { return io.Of(strconv.Itoa(a*100 + r1)) }
		}
		trav := readert.Traverse[func(string) io.IO[int]](
			io.Map[int, func(int) io.IO[string]],
			io.Chain[func(int) io.IO[string], string],
			f,
		)
		assert.Equal(t, "307", trav(ma)(7)("abc")())
	})

	t.Run("TraverseReader applies a plain reader", func(t *testing.T) {
		ma := func(r2 string) int { return len(r2) }
		f := func(a int) func(int) string {
			return func(r1 int) string { return strconv.Itoa(a*100 + r1) }
		}
		trav := readert.TraverseReader[func(string) int](
			identity.Map[int, func(int) string],
			identity.Map[func(int) string, string],
			f,
		)
		assert.Equal(t, "205", trav(ma)(5)("ab"))
	})

	t.Run("Traverse with identity equals Sequence", func(t *testing.T) {
		ma := func(r2 string) io.IO[func(int) io.IO[string]] {
			return io.Of(func(r1 int) io.IO[string] { return io.Of(r2 + strconv.Itoa(r1)) })
		}
		trav := readert.Traverse[func(string) io.IO[func(int) io.IO[string]]](
			io.Map[func(int) io.IO[string], func(int) io.IO[string]],
			io.Chain[func(int) io.IO[string], string],
			F.Identity[func(int) io.IO[string]],
		)
		seq := readert.Sequence(io.Chain[func(int) io.IO[string], string], ma)
		for _, r1 := range []int{0, 4} {
			for _, r2 := range []string{"", "q"} {
				assert.Equal(t, seq(r1)(r2)(), trav(ma)(r1)(r2)())
			}
		}
	})
}

func TestSequence_Laziness(t *testing.T) {
	count := 0
	ma := func(r2 string) func(int) string {
		countEffect(&count)
		return func(r1 int) string { return r2 + strconv.Itoa(r1) }
	}
	flipped := readert.SequenceReader(identity.Map[func(int) string, string], ma)
	partial := flipped(1)
	assert.Equal(t, 0, count)
	assert.Equal(t, "z1", partial("z"))
	assert.Equal(t, "w1", partial("w"))
	assert.Equal(t, 2, count)

	trav := readert.TraverseReader[func(string) func(int) string](
		identity.Map[func(int) string, func(int) string],
		identity.Map[func(int) string, string],
		F.Identity[func(int) string],
	)
	tpartial := trav(ma)(2)
	assert.Equal(t, 2, count)
	assert.Equal(t, "v2", tpartial("v"))
	assert.Equal(t, 3, count)
}

func roAlt[A any](first ROpt[A], second func() ROpt[A]) ROpt[A] {
	return readert.MonadAlt(option.MonadAlt[A], first, second)
}

func roAltC[A any](second func() ROpt[A]) func(ROpt[A]) ROpt[A] {
	return readert.Alt(option.MonadAlt[A], second)
}

// someIf returns a reader that succeeds with the environment plus d if the environment is positive
func someIf(count *int, d int) ROpt[int] {
	return func(r int) option.Option[int] {
		countEffect(count)
		if r > 0 {
			return option.Some(r + d)
		}
		return option.None[int]()
	}
}

func TestAlt_Success(t *testing.T) {
	t.Run("keeps a successful first computation without creating the second", func(t *testing.T) {
		count, created := 0, 0
		second := func() ROpt[int] { created++; return roOf(100) }
		assert.Equal(t, option.Some(6), roAlt(someIf(&count, 1), second)(5))
		assert.Equal(t, option.Some(6), roAltC(second)(someIf(&count, 1))(5))
		assert.Equal(t, 2, count)
		assert.Equal(t, 0, created)
	})

	t.Run("works with a ReaderIOEither as lower monad", func(t *testing.T) {
		type RRIOE = func(int) readerioeither.ReaderIOEither[string, string, int]
		first := func(r int) readerioeither.ReaderIOEither[string, string, int] {
			return readerioeither.Left[string, int](strconv.Itoa(r))
		}
		second := func() RRIOE {
			return func(r int) readerioeither.ReaderIOEither[string, string, int] {
				return readerioeither.Asks[string](func(c string) int { return r + len(c) })
			}
		}
		res := readert.MonadAlt(readerioeither.MonadAlt[string, string, int], first, second)
		assert.Equal(t, either.Right[string](5), res(2)("abc")())
	})
}

func TestAlt_Failure(t *testing.T) {
	t.Run("falls back to the second computation with the same environment", func(t *testing.T) {
		count, created := 0, 0
		second := func() ROpt[int] { created++; return func(r int) option.Option[int] { return option.Some(r - 1) } }
		assert.Equal(t, option.Some(-1), roAlt(someIf(&count, 1), second)(0))
		assert.Equal(t, option.Some(-1), roAltC(second)(someIf(&count, 1))(0))
		assert.Equal(t, 2, count)
		assert.Equal(t, 2, created)
	})

	t.Run("fails if both computations fail", func(t *testing.T) {
		count := 0
		assert.Equal(t, option.None[int](), roAlt(someIf(&count, 1), func() ROpt[int] { return someIf(&count, 2) })(-3))
		assert.Equal(t, 2, count)
	})
}

func TestAlt_EdgeCases(t *testing.T) {
	t.Run("nothing runs at construction", func(t *testing.T) {
		count, created := 0, 0
		second := func() ROpt[int] { created++; return someIf(&count, 2) }
		_ = roAlt(someIf(&count, 1), second)
		_ = roAltC(second)(someIf(&count, 1))
		assert.Equal(t, 0, count)
		assert.Equal(t, 0, created)
	})

	t.Run("associativity", func(t *testing.T) {
		count := 0
		a := someIf(&count, 1)
		b := func() ROpt[int] { return roMap(someIf(&count, 2), N2) }
		c := func() ROpt[int] { return roOf(7) }
		for _, r := range []int{-1, 0, 4} {
			assert.Equal(t,
				roAlt(roAlt(a, b), c)(r),
				roAlt(a, func() ROpt[int] { return roAlt(b(), c) })(r),
			)
		}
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
