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

package readerio_test

// The operations of ReaderIO are fused into direct closures for speed. These
// tests pin every fused implementation to the generic derivation from the
// type classes in internal/ (readert instantiated with io), so that the two
// cannot drift apart: same results, and the same order of effects in each
// phase (building the computation, applying the environment, running the IO).

import (
	"slices"
	"strconv"
	"sync"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	INTB "github.com/IBM/fp-go/v2/internal/bracket"
	INTFR "github.com/IBM/fp-go/v2/internal/fromreader"
	"github.com/IBM/fp-go/v2/internal/readert"
	"github.com/IBM/fp-go/v2/io"
	readerio "github.com/IBM/fp-go/v2/readerio"
	G "github.com/IBM/fp-go/v2/readerio/generic"
	"github.com/IBM/fp-go/v2/tailrec"
	"github.com/stretchr/testify/assert"
)

type (
	rio[A any]   = readerio.ReaderIO[int, A]
	tramp[A any] = tailrec.Trampoline[A, A]
	pinFn        = func(int) int
)

// generic derivations, readert instantiated with io

func gOf[A any](a A) rio[A] { return readert.MonadOf[rio[A]](io.Of[A], a) }

func gMonadMap[A, B any](fa rio[A], f func(A) B) rio[B] {
	return readert.MonadMap[rio[A], rio[B]](io.MonadMap[A, B], fa, f)
}

func gMap[A, B any](f func(A) B) func(rio[A]) rio[B] {
	return readert.Map[rio[A], rio[B]](io.Map[A, B], f)
}

func gMonadChain[A, B any](ma rio[A], f func(A) rio[B]) rio[B] {
	return readert.MonadChain(io.MonadChain[A, B], ma, f)
}

func gMonadAp[A, B any](fab rio[func(A) B], fa rio[A]) rio[B] {
	return readert.MonadAp[rio[A], rio[B], rio[func(A) B], int, A](io.MonadAp[A, B], fab, fa)
}

func gAp[B, A any](fa rio[A]) func(rio[func(A) B]) rio[B] {
	return F.Bind2nd(gMonadAp[A, B], fa)
}

func gFromReader[A any](r func(int) A) rio[A] {
	return readert.MonadFromReader[func(int) A, rio[A]](io.Of[A], r)
}

// tracer records the order in which traced effects happen. It is guarded by
// a mutex because the parallel operations log from several goroutines.
type tracer struct {
	mu  sync.Mutex
	log []string
}

func (t *tracer) add(s string) {
	t.mu.Lock()
	t.log = append(t.log, s)
	t.mu.Unlock()
}

func (t *tracer) snapshot() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.log)
}

// rio returns a ReaderIO that logs when the environment is applied and when
// the IO runs; its value depends on the environment.
func (t *tracer) rio(name string, a int) rio[int] {
	return func(r int) io.IO[int] {
		t.add(name + "@r")
		return func() int {
			t.add(name)
			return a + r
		}
	}
}

const pinEnv = 100

type phases struct {
	build, reader, run []string
}

func trace[A any](tr *tracer, mk func(tr *tracer) rio[A]) (A, phases) {
	m := mk(tr)
	b := tr.snapshot()
	i := m(pinEnv)
	r := tr.snapshot()[len(b):]
	a := i()
	return a, phases{build: b, reader: r, run: tr.snapshot()[len(b)+len(r):]}
}

// runBoth compares result and effect order of the fused and the generic
// version. With parallel set the effects of the run phase happen
// concurrently, so only their multiset is compared.
func runBoth[A any](t *testing.T, parallel bool, fused, generic func(tr *tracer) rio[A]) {
	t.Helper()
	af, pf := trace(&tracer{}, fused)
	ag, pg := trace(&tracer{}, generic)
	assert.Equal(t, ag, af)
	assert.Equal(t, pg.build, pf.build, "build phase")
	assert.Equal(t, pg.reader, pf.reader, "reader phase")
	if parallel {
		slices.Sort(pf.run)
		slices.Sort(pg.run)
	}
	assert.Equal(t, pg.run, pf.run, "run phase")
}

func TestFusedLaws_Functor(t *testing.T) {
	t.Run("Of", func(t *testing.T) {
		runBoth(t, false,
			func(*tracer) rio[int] { return readerio.Of[int](7) },
			func(*tracer) rio[int] { return gOf(7) })
	})
	t.Run("MonadMap", func(t *testing.T) {
		runBoth(t, false,
			func(tr *tracer) rio[string] { return readerio.MonadMap(tr.rio("fa", 1), strconv.Itoa) },
			func(tr *tracer) rio[string] { return gMonadMap(tr.rio("fa", 1), strconv.Itoa) })
	})
	t.Run("Map", func(t *testing.T) {
		runBoth(t, false,
			func(tr *tracer) rio[string] { return readerio.Map[int](strconv.Itoa)(tr.rio("fa", 1)) },
			func(tr *tracer) rio[string] { return gMap(strconv.Itoa)(tr.rio("fa", 1)) })
	})
}

func TestFusedLaws_Chain(t *testing.T) {
	t.Run("TailRec", func(t *testing.T) {
		step := func(tr *tracer) func(int) rio[tramp[int]] {
			return func(n int) rio[tramp[int]] {
				tr.add("step" + strconv.Itoa(n))
				return gMap(func(x int) tramp[int] {
					if n <= 0 {
						return tailrec.Land[int](x)
					}
					return tailrec.Bounce[int](n - 1)
				})(tr.rio("s"+strconv.Itoa(n), n))
			}
		}
		var rec func(f func(int) rio[tramp[int]]) func(int) rio[int]
		rec = func(f func(int) rio[tramp[int]]) func(int) rio[int] {
			return func(a int) rio[int] {
				return gMonadChain(f(a), func(t tramp[int]) rio[int] {
					if t.Landed {
						return gOf(t.Land)
					}
					return rec(f)(t.Bounce)
				})
			}
		}
		runBoth(t, false,
			func(tr *tracer) rio[int] { return readerio.TailRec(step(tr))(3) },
			func(tr *tracer) rio[int] { return rec(step(tr))(3) })
	})
}

func TestFusedLaws_Reader(t *testing.T) {
	t.Run("Ask", func(t *testing.T) {
		runBoth(t, false,
			func(*tracer) rio[int] { return readerio.Ask[int]() },
			func(*tracer) rio[int] { return INTFR.Ask(gFromReader[int])() })
	})
	t.Run("Asks", func(t *testing.T) {
		rd := func(tr *tracer) func(int) string {
			return func(r int) string {
				tr.add("asks")
				return strconv.Itoa(r)
			}
		}
		runBoth(t, false,
			func(tr *tracer) rio[string] { return readerio.Asks(rd(tr)) },
			func(tr *tracer) rio[string] { return INTFR.Asks(gFromReader[string])(rd(tr)) })
		runBoth(t, false,
			func(tr *tracer) rio[string] { return readerio.FromReader(rd(tr)) },
			func(tr *tracer) rio[string] { return gFromReader(rd(tr)) })
	})
	t.Run("Memoize", func(t *testing.T) {
		mk := func(memo func(rio[int]) rio[int]) func(tr *tracer) rio[[]int] {
			return func(tr *tracer) rio[[]int] {
				m := memo(tr.rio("fa", 1))
				// two applications, the second IO runs first: its environment wins
				return func(r int) io.IO[[]int] {
					i1, i2 := m(r), m(r+1)
					return func() []int { return []int{i2(), i1(), m(r + 2)()} }
				}
			}
		}
		runBoth(t, false, mk(readerio.Memoize[int, int]), mk(G.Memoize[rio[int]]))
	})
}

func TestFusedLaws_Apply(t *testing.T) {
	add := F.Curry2(func(a, b int) int { return a*1000 + b })
	fab := func(tr *tracer) rio[pinFn] { return gMap(add)(tr.rio("fab", 1)) }
	t.Run("MonadApSeq", func(t *testing.T) {
		runBoth(t, false,
			func(tr *tracer) rio[int] { return readerio.MonadApSeq(fab(tr), tr.rio("fa", 2)) },
			func(tr *tracer) rio[int] {
				return readert.MonadAp[rio[int], rio[int], rio[pinFn], int, int](io.MonadApSeq[int, int], fab(tr), tr.rio("fa", 2))
			})
	})
	t.Run("MonadApPar", func(t *testing.T) {
		runBoth(t, true,
			func(tr *tracer) rio[int] { return readerio.MonadApPar(fab(tr), tr.rio("fa", 2)) },
			func(tr *tracer) rio[int] {
				return readert.MonadAp[rio[int], rio[int], rio[pinFn], int, int](io.MonadApPar[int, int], fab(tr), tr.rio("fa", 2))
			})
	})
	t.Run("MonadAp", func(t *testing.T) {
		runBoth(t, true,
			func(tr *tracer) rio[int] { return readerio.MonadAp(fab(tr), tr.rio("fa", 2)) },
			func(tr *tracer) rio[int] { return gMonadAp(fab(tr), tr.rio("fa", 2)) })
	})
	t.Run("Ap", func(t *testing.T) {
		runBoth(t, true,
			func(tr *tracer) rio[int] { return readerio.Ap[int](tr.rio("fa", 2))(fab(tr)) },
			func(tr *tracer) rio[int] { return gAp[int](tr.rio("fa", 2))(fab(tr)) })
	})
}

func TestFusedLaws_Bracket(t *testing.T) {
	use := func(tr *tracer) func(int) rio[int] {
		return func(a int) rio[int] { return tr.rio("use", a) }
	}
	release := func(tr *tracer) func(int, int) rio[int] {
		return func(a, b int) rio[int] { return tr.rio("release"+strconv.Itoa(a)+"/"+strconv.Itoa(b), 0) }
	}
	generic := func(tr *tracer) rio[int] {
		return INTB.MonadBracket[rio[int], rio[int], rio[int], int, int, int](
			gOf[int], gMonadChain[int, int], gMonadChain[int, int], gMonadChain[int, int],
			tr.rio("acquire", 1), use(tr), release(tr))
	}
	t.Run("Bracket", func(t *testing.T) {
		runBoth(t, false,
			func(tr *tracer) rio[int] { return readerio.Bracket(tr.rio("acquire", 1), use(tr), release(tr)) },
			generic)
	})
	t.Run("WithResource", func(t *testing.T) {
		onRelease := func(tr *tracer) func(int) rio[int] {
			return func(a int) rio[int] { return tr.rio("release"+strconv.Itoa(a), 0) }
		}
		runBoth(t, false,
			func(tr *tracer) rio[int] {
				return readerio.WithResource[int, int, int](tr.rio("acquire", 1), onRelease(tr))(use(tr))
			},
			func(tr *tracer) rio[int] {
				return INTB.MonadBracket[rio[int], rio[int], rio[int], int, int, int](
					gOf[int], gMonadChain[int, int], gMonadChain[int, int], gMonadChain[int, int],
					tr.rio("acquire", 1), use(tr), func(a, _ int) rio[int] { return onRelease(tr)(a) })
			})
	})
}

func TestFusedLaws_Traverse(t *testing.T) {
	k := func(tr *tracer) func(int) rio[int] {
		return func(a int) rio[int] {
			tr.add("f" + strconv.Itoa(a))
			return tr.rio("e"+strconv.Itoa(a), a)
		}
	}
	kI := func(tr *tracer) func(int, int) rio[int] {
		return func(i, a int) rio[int] {
			tr.add("f" + strconv.Itoa(i))
			return tr.rio("e"+strconv.Itoa(i), i*a)
		}
	}
	for _, in := range [][]int{nil, {}, {1}, {1, 2, 3, 4, 5}} {
		t.Run("TraverseArray", func(t *testing.T) {
			runBoth(t, true,
				func(tr *tracer) rio[[]int] { return readerio.TraverseArray(k(tr))(in) },
				func(tr *tracer) rio[[]int] {
					return INTAR.Traverse[[]int](gOf[[]int], gMap[[]int, func(int) []int], gAp[[]int, int], k(tr))(in)
				})
		})
		t.Run("TraverseArrayWithIndex", func(t *testing.T) {
			runBoth(t, true,
				func(tr *tracer) rio[[]int] { return readerio.TraverseArrayWithIndex(kI(tr))(in) },
				func(tr *tracer) rio[[]int] {
					return INTAR.TraverseWithIndex[[]int](gOf[[]int], gMap[[]int, func(int) []int], gAp[[]int, int], kI(tr))(in)
				})
		})
		t.Run("SequenceArray", func(t *testing.T) {
			elems := func(tr *tracer) []rio[int] {
				if in == nil {
					return nil
				}
				out := make([]rio[int], len(in))
				for i, a := range in {
					out[i] = tr.rio("e"+strconv.Itoa(i), a)
				}
				return out
			}
			runBoth(t, true,
				func(tr *tracer) rio[[]int] { return readerio.SequenceArray(elems(tr)) },
				func(tr *tracer) rio[[]int] {
					return INTAR.MonadTraverse(gOf[[]int], gMap[[]int, func(int) []int], gAp[[]int, int], elems(tr), F.Identity[rio[int]])
				})
		})
	}
}
