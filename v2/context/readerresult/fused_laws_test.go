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

package readerresult_test

// Chain, ChainFirst, OrElse, Bind and TraverseArray fuse the WithContextK
// cancellation check into a single closure, and Do/Let/LetTo/BindTo/ApS
// delegate to the fused readereither stack. These tests pin every one of them
// to the derivation it replaced (readereither + WithContextK, or the generic
// readereither/generic helpers), for Right and Left inputs and for a live
// context, a context cancelled up front and contexts cancelled in the middle
// of the run: same results (including context.Cause) and the same order in
// which Kleisli arrows are applied and readers are run.

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"testing"

	RR "github.com/IBM/fp-go/v2/context/readerresult"
	F "github.com/IBM/fp-go/v2/function"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	RE "github.com/IBM/fp-go/v2/readereither"
	G "github.com/IBM/fp-go/v2/readereither/generic"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

var errPinCause = errors.New("pin cause")

// pinTracer records the order in which Kleisli arrows are applied and readers
// are run, and cancels its context after a given number of recorded events.
type pinTracer struct {
	log         []string
	cancelAfter int
	cancel      context.CancelCauseFunc
}

func (t *pinTracer) record(name string) {
	t.log = append(t.log, name)
	if len(t.log) == t.cancelAfter {
		t.cancel(errPinCause)
	}
}

// rr is a traced ReaderResult that yields Left(name) when a is negative.
func (t *pinTracer) rr(name string, a int) RR.ReaderResult[int] {
	return func(ctx context.Context) result.Result[int] {
		t.record(name)
		if a < 0 {
			return result.Left[int](errors.New(name))
		}
		return result.Of(a + 1)
	}
}

// k is a traced Kleisli arrow: applying it is recorded as well.
func (t *pinTracer) k(name string, sign int) RR.Kleisli[int, int] {
	return func(a int) RR.ReaderResult[int] {
		t.record("apply " + name)
		return t.rr(name, sign*a)
	}
}

type pinEnv struct {
	cancelled   bool
	cancelAfter int
}

// pinEnvs are a live context, a context cancelled before the run and
// contexts that get cancelled after the n-th recorded event.
var pinEnvs = []pinEnv{{false, 0}, {true, 0}, {false, 1}, {false, 2}, {false, 3}, {false, 4}}

// pinInputs are a Right and a Left value for the traced readers.
var pinInputs = []int{1, -1}

// runBothCtx runs the fused and the reference version against fresh tracers
// and fresh contexts and compares results and event order.
func runBothCtx[A any](t *testing.T, fused func(tr *pinTracer) RR.ReaderResult[A], ref func(tr *pinTracer) RR.ReaderResult[A]) {
	t.Helper()
	run := func(env pinEnv, build func(tr *pinTracer) RR.ReaderResult[A]) (result.Result[A], []string) {
		ctx, cancel := context.WithCancelCause(context.Background())
		defer cancel(nil)
		if env.cancelled {
			cancel(errPinCause)
		}
		tr := &pinTracer{cancelAfter: env.cancelAfter, cancel: cancel}
		return build(tr)(ctx), tr.log
	}
	for _, env := range pinEnvs {
		gotR, gotLog := run(env, fused)
		wantR, wantLog := run(env, ref)
		assert.Equal(t, wantR, gotR, "env %+v", env)
		assert.Equal(t, wantLog, gotLog, "env %+v", env)
	}
}

type pinState struct {
	X int
	Y int
}

func pinSetX(x int) func(pinState) pinState {
	return func(s pinState) pinState { s.X = x; return s }
}

func TestFusedLaws_Chain(t *testing.T) {
	for _, in := range pinInputs {
		for _, sign := range pinInputs {
			name := fmt.Sprintf("in=%d,sign=%d", in, sign)
			t.Run("MonadChain/"+name, func(t *testing.T) {
				runBothCtx(t,
					func(tr *pinTracer) RR.ReaderResult[int] { return RR.MonadChain(tr.rr("ma", in), tr.k("f", sign)) },
					func(tr *pinTracer) RR.ReaderResult[int] {
						return RE.MonadChain(tr.rr("ma", in), RR.WithContextK(tr.k("f", sign)))
					})
			})
			t.Run("Chain/"+name, func(t *testing.T) {
				runBothCtx(t,
					func(tr *pinTracer) RR.ReaderResult[int] {
						return F.Pipe2(tr.rr("ma", in), RR.Chain(tr.k("f", sign)), RR.Chain(tr.k("g", 1)))
					},
					func(tr *pinTracer) RR.ReaderResult[int] {
						return F.Pipe2(tr.rr("ma", in), RE.Chain(RR.WithContextK(tr.k("f", sign))), RE.Chain(RR.WithContextK(tr.k("g", 1))))
					})
			})
			t.Run("MonadChainFirst/"+name, func(t *testing.T) {
				oldMonadChain := func(ma RR.ReaderResult[int], f RR.Kleisli[int, int]) RR.ReaderResult[int] {
					return RE.MonadChain(ma, RR.WithContextK(f))
				}
				runBothCtx(t,
					func(tr *pinTracer) RR.ReaderResult[int] {
						return RR.MonadChainFirst(tr.rr("ma", in), tr.k("f", sign))
					},
					func(tr *pinTracer) RR.ReaderResult[int] {
						return INTC.MonadChainFirst(oldMonadChain, RR.MonadMap[int, int], tr.rr("ma", in), F.Flow2(tr.k("f", sign), RR.WithContext[int]))
					})
			})
			t.Run("ChainFirst/"+name, func(t *testing.T) {
				runBothCtx(t,
					func(tr *pinTracer) RR.ReaderResult[int] {
						return F.Pipe2(tr.rr("ma", in), RR.ChainFirst(tr.k("f", sign)), RR.ChainFirst(tr.k("g", 1)))
					},
					func(tr *pinTracer) RR.ReaderResult[int] {
						return F.Pipe2(tr.rr("ma", in), RE.ChainFirst(RR.WithContextK(tr.k("f", sign))), RE.ChainFirst(RR.WithContextK(tr.k("g", 1))))
					})
			})
			t.Run("OrElse/"+name, func(t *testing.T) {
				onLeft := func(tr *pinTracer) RR.Kleisli[error, int] {
					return func(err error) RR.ReaderResult[int] {
						tr.record("apply onLeft " + err.Error())
						return tr.rr("onLeft", sign)
					}
				}
				runBothCtx(t,
					func(tr *pinTracer) RR.ReaderResult[int] {
						return F.Pipe2(tr.rr("ma", in), RR.OrElse(onLeft(tr)), RR.Chain(tr.k("g", 1)))
					},
					func(tr *pinTracer) RR.ReaderResult[int] {
						return F.Pipe2(tr.rr("ma", in), RE.OrElse(RR.WithContextK(onLeft(tr))), RE.Chain(RR.WithContextK(tr.k("g", 1))))
					})
			})
		}
	}
}

func TestFusedLaws_Bind(t *testing.T) {
	for _, in := range pinInputs {
		start := func(tr *pinTracer) RR.ReaderResult[pinState] {
			return RR.Map(func(y int) pinState { return pinState{Y: y} })(tr.rr("fs", in))
		}
		for _, sign := range pinInputs {
			name := fmt.Sprintf("in=%d,sign=%d", in, sign)
			k := func(tr *pinTracer) func(pinState) RR.ReaderResult[int] {
				return func(s pinState) RR.ReaderResult[int] { return tr.k("k", sign)(s.Y + 5) }
			}
			t.Run("Bind/"+name, func(t *testing.T) {
				runBothCtx(t,
					func(tr *pinTracer) RR.ReaderResult[pinState] { return RR.Bind(pinSetX, k(tr))(start(tr)) },
					func(tr *pinTracer) RR.ReaderResult[pinState] {
						return G.Bind[RR.ReaderResult[pinState], RR.ReaderResult[pinState]](pinSetX, RR.WithContextK(k(tr)))(start(tr))
					})
			})
			t.Run("ApS/"+name, func(t *testing.T) {
				runBothCtx(t,
					func(tr *pinTracer) RR.ReaderResult[pinState] { return RR.ApS(pinSetX, tr.rr("fa", sign))(start(tr)) },
					func(tr *pinTracer) RR.ReaderResult[pinState] {
						return G.ApS[RR.ReaderResult[pinState], RR.ReaderResult[pinState]](pinSetX, tr.rr("fa", sign))(start(tr))
					})
			})
		}
		t.Run(fmt.Sprintf("Let/in=%d", in), func(t *testing.T) {
			f := func(s pinState) int { return s.Y * 3 }
			runBothCtx(t,
				func(tr *pinTracer) RR.ReaderResult[pinState] { return RR.Let(pinSetX, f)(start(tr)) },
				func(tr *pinTracer) RR.ReaderResult[pinState] {
					return G.Let[RR.ReaderResult[pinState], RR.ReaderResult[pinState]](pinSetX, f)(start(tr))
				})
		})
		t.Run(fmt.Sprintf("LetTo/in=%d", in), func(t *testing.T) {
			runBothCtx(t,
				func(tr *pinTracer) RR.ReaderResult[pinState] { return RR.LetTo(pinSetX, 9)(start(tr)) },
				func(tr *pinTracer) RR.ReaderResult[pinState] {
					return G.LetTo[RR.ReaderResult[pinState], RR.ReaderResult[pinState]](pinSetX, 9)(start(tr))
				})
		})
		t.Run(fmt.Sprintf("BindTo/in=%d", in), func(t *testing.T) {
			toState := func(y int) pinState { return pinState{Y: y} }
			runBothCtx(t,
				func(tr *pinTracer) RR.ReaderResult[pinState] { return RR.BindTo(toState)(tr.rr("fa", in)) },
				func(tr *pinTracer) RR.ReaderResult[pinState] {
					return G.BindTo[RR.ReaderResult[pinState], RR.ReaderResult[int]](toState)(tr.rr("fa", in))
				})
		})
	}
	t.Run("Do", func(t *testing.T) {
		runBothCtx(t,
			func(*pinTracer) RR.ReaderResult[pinState] { return RR.Do(pinState{X: 1}) },
			func(*pinTracer) RR.ReaderResult[pinState] { return G.Do[RR.ReaderResult[pinState]](pinState{X: 1}) })
	})
}

func TestFusedLaws_Traverse(t *testing.T) {
	// a negative element yields Left: every element reader is still applied,
	// in order, each after its own cancellation check, and the leftmost Left wins
	for _, in := range [][]int{nil, {}, {1}, {1, 2, 3, 4, 5}, {1, -2, 3}, {-1, 2, -3}} {
		f := func(tr *pinTracer) RR.Kleisli[int, string] {
			return func(a int) RR.ReaderResult[string] {
				return RR.Map(strconv.Itoa)(tr.k(fmt.Sprint("e", a), 1)(a * 2))
			}
		}
		runBothCtx(t,
			func(tr *pinTracer) RR.ReaderResult[[]string] { return RR.TraverseArray(f(tr))(in) },
			func(tr *pinTracer) RR.ReaderResult[[]string] { return RE.TraverseArray(RR.WithContextK(f(tr)))(in) })
	}
}

func TestFusedLaws_TraverseBuildTime(t *testing.T) {
	t.Run("f is applied when the traversal is built", func(t *testing.T) {
		calls := 0
		f := func(a int) RR.ReaderResult[int] { calls++; return RR.Of(a) }
		m := RR.TraverseArray(f)([]int{1, 2, 3})
		assert.Equal(t, 3, calls)
		m(context.Background())
		m(context.Background())
		assert.Equal(t, 3, calls)
	})
	t.Run("empty input yields Right(nil)", func(t *testing.T) {
		v, err := result.Unwrap(RR.TraverseArray(RR.Of[int])(nil)(context.Background()))
		assert.NoError(t, err)
		assert.Nil(t, v)
	})
	t.Run("cancelled context yields context.Cause", func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(context.Background())
		cancel(errPinCause)
		ran := false
		f := func(a int) RR.ReaderResult[int] {
			return func(context.Context) result.Result[int] { ran = true; return result.Of(a) }
		}
		assert.Equal(t, result.Left[[]int](errPinCause), RR.TraverseArray(f)([]int{1, 2})(ctx))
		assert.False(t, ran)
	})
}
