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

package iooption_test

// The derived operations of IOOption are fused into single closures for
// speed. These tests pin every fused implementation to the generic
// derivation from internal/optiont, internal/chain, internal/functor,
// internal/apply and internal/fromio on top of io, so that the two cannot
// drift apart: same results for Some and None inputs and the same order of
// effects. For the parallel operations only the set of effects is compared.

import (
	"sort"
	"strconv"
	"sync"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	OT "github.com/IBM/fp-go/v2/internal/optiont"
	"github.com/IBM/fp-go/v2/io"
	iooption "github.com/IBM/fp-go/v2/iooption"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type PIO[A any] = iooption.IOOption[A]

// tracer records the order in which traced effects run.
type tracer struct {
	mu  sync.Mutex
	log []string
}

func (t *tracer) add(name string) {
	t.mu.Lock()
	t.log = append(t.log, name)
	t.mu.Unlock()
}

// some returns a traced IOOption yielding Some(a).
func (t *tracer) some(name string, a int) PIO[int] {
	return func() O.Option[int] {
		t.add(name)
		return O.Some(a)
	}
}

// none returns a traced IOOption yielding None.
func (t *tracer) none(name string) PIO[int] {
	return func() O.Option[int] {
		t.add(name)
		return O.None[int]()
	}
}

// opt returns some or none depending on ok.
func (t *tracer) opt(ok bool, name string, a int) PIO[int] {
	if ok {
		return t.some(name, a)
	}
	return t.none(name)
}

// runBoth runs the fused and the generic version against fresh tracers and
// compares results and effect order.
func runBoth[A any](t *testing.T, build func(tr *tracer) PIO[A], generic func(tr *tracer) PIO[A]) {
	t.Helper()
	tf, tg := &tracer{}, &tracer{}
	assert.Equal(t, generic(tg)(), build(tf)())
	assert.Equal(t, tg.log, tf.log)
}

// runBothPar is runBoth for parallel operations: the effects are compared as a set.
func runBothPar[A any](t *testing.T, build func(tr *tracer) PIO[A], generic func(tr *tracer) PIO[A]) {
	t.Helper()
	tf, tg := &tracer{}, &tracer{}
	assert.Equal(t, generic(tg)(), build(tf)())
	sort.Strings(tf.log)
	sort.Strings(tg.log)
	assert.Equal(t, tg.log, tf.log)
}

var bools = []bool{true, false}

func TestFusedLaws_Constructors(t *testing.T) {
	assert.Equal(t, OT.Of(io.Of[O.Option[int]], 1)(), iooption.Of(1)())
	assert.Equal(t, OT.Of(io.Of[O.Option[int]], 1)(), iooption.Some(1)())
	assert.Equal(t, OT.None(io.Of[O.Option[int]])(), iooption.None[int]()())
}

func TestFusedLaws_Functor(t *testing.T) {
	inc := func(a int) int { return a + 1 }
	for _, ok := range bools {
		runBoth(t,
			func(tr *tracer) PIO[int] { return iooption.Map(inc)(tr.opt(ok, "fa", 1)) },
			func(tr *tracer) PIO[int] {
				return OT.Map(io.Map[O.Option[int], O.Option[int]], inc)(tr.opt(ok, "fa", 1))
			})
		runBoth(t,
			func(tr *tracer) PIO[int] { return iooption.MonadMap(tr.opt(ok, "fa", 1), inc) },
			func(tr *tracer) PIO[int] {
				return OT.MonadMap(io.MonadMap[O.Option[int], O.Option[int]], tr.opt(ok, "fa", 1), inc)
			})
	}
}

func TestFusedLaws_Chain(t *testing.T) {
	for _, okA := range bools {
		for _, okB := range bools {
			kInt := func(tr *tracer) iooption.Kleisli[int, int] {
				return func(a int) PIO[int] { return tr.opt(okB, "k", a+1) }
			}
			runBoth(t,
				func(tr *tracer) PIO[int] { return iooption.Chain(kInt(tr))(tr.opt(okA, "fa", 1)) },
				func(tr *tracer) PIO[int] {
					return OT.Chain(io.Chain[O.Option[int], O.Option[int]], io.Of[O.Option[int]], kInt(tr))(tr.opt(okA, "fa", 1))
				})
			runBoth(t,
				func(tr *tracer) PIO[int] { return iooption.MonadChain(tr.opt(okA, "fa", 1), kInt(tr)) },
				func(tr *tracer) PIO[int] {
					return OT.MonadChain(io.MonadChain[O.Option[int], O.Option[int]], io.MonadOf[O.Option[int]], tr.opt(okA, "fa", 1), kInt(tr))
				})
		}
	}
}

func TestFusedLaws_Apply(t *testing.T) {
	inc := func(a int) int { return a + 1 }
	for _, okF := range bools {
		for _, okA := range bools {
			fab := func(tr *tracer) PIO[func(int) int] {
				return iooption.Map(func(int) func(int) int { return inc })(tr.opt(okF, "fab", 0))
			}
			runBoth(t,
				func(tr *tracer) PIO[int] { return iooption.ApSeq[int](tr.opt(okA, "fa", 1))(fab(tr)) },
				func(tr *tracer) PIO[int] {
					return OT.Ap(io.ApSeq[O.Option[int], O.Option[int]], io.Map[O.Option[func(int) int], func(O.Option[int]) O.Option[int]], tr.opt(okA, "fa", 1))(fab(tr))
				})
			runBothPar(t,
				func(tr *tracer) PIO[int] { return iooption.Ap[int](tr.opt(okA, "fa", 1))(fab(tr)) },
				func(tr *tracer) PIO[int] {
					return OT.Ap(io.Ap[O.Option[int], O.Option[int]], io.Map[O.Option[func(int) int], func(O.Option[int]) O.Option[int]], tr.opt(okA, "fa", 1))(fab(tr))
				})
			runBothPar(t,
				func(tr *tracer) PIO[int] { return iooption.ApPar[int](tr.opt(okA, "fa", 1))(fab(tr)) },
				func(tr *tracer) PIO[int] {
					return OT.Ap(io.ApPar[O.Option[int], O.Option[int]], io.Map[O.Option[func(int) int], func(O.Option[int]) O.Option[int]], tr.opt(okA, "fa", 1))(fab(tr))
				})
			runBothPar(t,
				func(tr *tracer) PIO[int] { return iooption.MonadAp(fab(tr), tr.opt(okA, "fa", 1)) },
				func(tr *tracer) PIO[int] {
					return OT.MonadAp(io.MonadAp[O.Option[int], O.Option[int]], io.MonadMap[O.Option[func(int) int], func(O.Option[int]) O.Option[int]], fab(tr), tr.opt(okA, "fa", 1))
				})
		}
	}
}

func TestFusedLaws_Traverse(t *testing.T) {
	// generic derivation: io.TraverseArray then option.SequenceArray
	for _, input := range [][]int{nil, {}, {1, 2, 3}, {1, -2, 3, -4}} {
		k := func(tr *tracer) iooption.Kleisli[int, int] {
			return func(a int) PIO[int] { return tr.opt(a > 0, "k"+strconv.Itoa(a), a*2) }
		}
		runBothPar(t,
			func(tr *tracer) PIO[[]int] { return iooption.TraverseArray(k(tr))(input) },
			func(tr *tracer) PIO[[]int] {
				return F.Flow2(io.TraverseArray(k(tr)), io.Map(O.SequenceArray[int]))(input)
			})
		kIdx := func(tr *tracer) func(int, int) PIO[int] {
			return func(i, a int) PIO[int] { return tr.opt(a > 0, "k"+strconv.Itoa(i), a+i) }
		}
		runBothPar(t,
			func(tr *tracer) PIO[[]int] { return iooption.TraverseArrayWithIndex(kIdx(tr))(input) },
			func(tr *tracer) PIO[[]int] {
				return F.Flow2(io.TraverseArrayWithIndex(kIdx(tr)), io.Map(O.SequenceArray[int]))(input)
			})
		ios := func(tr *tracer) []PIO[int] {
			if input == nil {
				return nil
			}
			out := make([]PIO[int], len(input))
			for i, a := range input {
				out[i] = k(tr)(a)
			}
			return out
		}
		runBothPar(t,
			func(tr *tracer) PIO[[]int] { return iooption.SequenceArray(ios(tr)) },
			func(tr *tracer) PIO[[]int] {
				return F.Flow2(io.TraverseArray(F.Identity[PIO[int]]), io.Map(O.SequenceArray[int]))(ios(tr))
			})
	}
	t.Run("KleisliAppliedAtBuild", func(t *testing.T) {
		calls := 0
		m := iooption.TraverseArray(func(a int) PIO[int] { calls++; return iooption.Of(a) })([]int{1, 2})
		assert.Equal(t, 2, calls)
		m()
		m()
		assert.Equal(t, 2, calls)
	})
	t.Run("SequenceArraySnapshots", func(t *testing.T) {
		in := []PIO[int]{iooption.Of(1), iooption.Of(2)}
		m := iooption.SequenceArray(in)
		in[0] = iooption.None[int]()
		assert.Equal(t, O.Some([]int{1, 2}), m())
	})
}
