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

package readereither_test

// The operations of ReaderEither are written as direct closures for speed.
// These tests pin every one of them to the generic derivation from
// internal/readert, internal/eithert and the type classes in internal/,
// instantiated with Reader and Either, so that the two cannot drift apart:
// same results (including which Left wins) and the same order in which the
// readers are applied, for Right and Left inputs.

import (
	"fmt"
	"strconv"
	"testing"

	ET "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	INTA "github.com/IBM/fp-go/v2/internal/apply"
	INTAR "github.com/IBM/fp-go/v2/internal/array"
	INTC "github.com/IBM/fp-go/v2/internal/chain"
	"github.com/IBM/fp-go/v2/internal/eithert"
	"github.com/IBM/fp-go/v2/internal/fromeither"
	INTF "github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/readert"
	R "github.com/IBM/fp-go/v2/reader"
	RE "github.com/IBM/fp-go/v2/readereither"
	G "github.com/IBM/fp-go/v2/readereither/generic"
	"github.com/stretchr/testify/assert"
)

type (
	Either[A any] = ET.Either[string, A]
	RdE[A any]    = RE.ReaderEither[int, string, A]
)

// tracer records the order in which traced readers are applied.
type tracer struct{ log []string }

// re is a traced ReaderEither that yields Left(name) when a is negative.
func (t *tracer) re(name string, a int) RdE[int] {
	return func(r int) Either[int] {
		t.log = append(t.log, name)
		if a < 0 {
			return ET.Left[int](name)
		}
		return ET.Right[string](a + r)
	}
}

func (t *tracer) rd(name string, a int) R.Reader[int, int] {
	return func(r int) int {
		t.log = append(t.log, name)
		return a + r
	}
}

// runBoth runs the fused and the generic version against fresh tracers for
// several environments and compares results and application order.
func runBoth[A any](t *testing.T, build func(tr *tracer) R.Reader[int, A], generic func(tr *tracer) R.Reader[int, A]) {
	t.Helper()
	for _, env := range []int{0, 1, 7} {
		tf, tg := &tracer{}, &tracer{}
		assert.Equal(t, generic(tg)(env), build(tf)(env))
		assert.Equal(t, tg.log, tf.log)
	}
}

// inputs are a Right and a Left value for the traced readers
var inputs = []int{1, -1}

type pinState struct {
	X int
	Y int
}

func pinSetX(x int) func(pinState) pinState {
	return func(s pinState) pinState { s.X = x; return s }
}

func TestFusedLaws_Pointed(t *testing.T) {
	for _, env := range []int{0, 3} {
		assert.Equal(t, readert.MonadOf[RdE[int]](ET.Of[string, int], 5)(env), RE.Of[int, string](5)(env))
		assert.Equal(t, eithert.Right(R.Of[int, Either[int]], 5)(env), RE.Right[int, string](5)(env))
		assert.Equal(t, eithert.Left(R.Of[int, Either[int]], "e")(env), RE.Left[int, int]("e")(env))
		assert.Equal(t, eithert.RightF(R.MonadMap[int, int, Either[int]], R.Ask[int]())(env), RE.RightReader[string](R.Ask[int]())(env))
		assert.Equal(t, eithert.LeftF(R.MonadMap[int, string, Either[int]], strconv.Itoa)(env), RE.LeftReader[int](strconv.Itoa)(env))
	}
}

func TestFusedLaws_Functor(t *testing.T) {
	for _, in := range inputs {
		t.Run("MonadMap", func(t *testing.T) {
			runBoth(t,
				func(tr *tracer) R.Reader[int, Either[string]] { return RE.MonadMap(tr.re("fa", in), strconv.Itoa) },
				func(tr *tracer) R.Reader[int, Either[string]] {
					return readert.MonadMap[RdE[int], RdE[string]](ET.MonadMap[string, int, string], tr.re("fa", in), strconv.Itoa)
				})
		})
		t.Run("Map", func(t *testing.T) {
			runBoth(t,
				func(tr *tracer) R.Reader[int, Either[string]] {
					return RE.Map[int, string](strconv.Itoa)(tr.re("fa", in))
				},
				func(tr *tracer) R.Reader[int, Either[string]] {
					return readert.Map[RdE[int], RdE[string]](ET.Map[string, int, string], strconv.Itoa)(tr.re("fa", in))
				})
		})
		t.Run("MapLeft", func(t *testing.T) {
			upper := func(s string) string { return s + "!" }
			runBoth(t,
				func(tr *tracer) R.Reader[int, Either[int]] {
					return RE.MapLeft[int, string, string, int](upper)(tr.re("fa", in))
				},
				func(tr *tracer) R.Reader[int, Either[int]] {
					return eithert.MapLeft(R.Map[int, Either[int], Either[int]], upper)(tr.re("fa", in))
				})
		})
		t.Run("BiMap", func(t *testing.T) {
			upper := func(s string) string { return s + "!" }
			runBoth(t,
				func(tr *tracer) R.Reader[int, Either[string]] {
					return RE.BiMap[int](upper, strconv.Itoa)(tr.re("fa", in))
				},
				func(tr *tracer) R.Reader[int, Either[string]] {
					return eithert.BiMap(R.Map[int, Either[int], Either[string]], upper, strconv.Itoa)(tr.re("fa", in))
				})
		})
		t.Run("Flap", func(t *testing.T) {
			mul := F.Curry2(func(a, b int) int { return a * b })
			runBoth(t,
				func(tr *tracer) R.Reader[int, Either[int]] {
					return RE.Flap[int, string, int](3)(RE.Map[int, string](mul)(tr.re("fab", in)))
				},
				func(tr *tracer) R.Reader[int, Either[int]] {
					return INTF.Flap(G.Map[RdE[func(int) int], RdE[int]], 3)(RE.Map[int, string](mul)(tr.re("fab", in)))
				})
		})
	}
}

func TestFusedLaws_Chain(t *testing.T) {
	for _, in := range inputs {
		for _, kin := range inputs {
			k := func(tr *tracer) func(int) RdE[string] {
				return func(a int) RdE[string] { return RE.Map[int, string](strconv.Itoa)(tr.re("k", kin*a)) }
			}
			t.Run("MonadChain", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[string]] { return RE.MonadChain(tr.re("fa", in), k(tr)) },
					func(tr *tracer) R.Reader[int, Either[string]] {
						return readert.MonadChain(ET.MonadChain[string, int, string], tr.re("fa", in), k(tr))
					})
			})
			t.Run("Chain", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[string]] { return RE.Chain(k(tr))(tr.re("fa", in)) },
					func(tr *tracer) R.Reader[int, Either[string]] {
						return readert.Chain[RdE[int]](ET.Chain[string, int, string], k(tr))(tr.re("fa", in))
					})
			})
			t.Run("MonadChainFirst", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[int]] { return RE.MonadChainFirst(tr.re("fa", in), k(tr)) },
					func(tr *tracer) R.Reader[int, Either[int]] {
						return readert.MonadChainFirst(ET.MonadChainFirst[string, int, string], tr.re("fa", in), k(tr))
					})
			})
			t.Run("ChainFirst", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[int]] { return RE.ChainFirst(k(tr))(tr.re("fa", in)) },
					func(tr *tracer) R.Reader[int, Either[int]] {
						return readert.ChainFirst[RdE[int]](ET.ChainFirst[string, int, string], k(tr))(tr.re("fa", in))
					})
			})
			ek := func(a int) Either[string] {
				if kin < 0 {
					return ET.Left[string]("ek")
				}
				return ET.Right[string](strconv.Itoa(a))
			}
			t.Run("ChainEitherK", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[string]] { return RE.ChainEitherK[int](ek)(tr.re("fa", in)) },
					func(tr *tracer) R.Reader[int, Either[string]] {
						return fromeither.ChainEitherK(G.Chain[RdE[int], RdE[string]], RE.FromEither[int, string, string], ek)(tr.re("fa", in))
					})
			})
			t.Run("ChainFirstEitherK", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[int]] { return RE.ChainFirstEitherK[int](ek)(tr.re("fa", in)) },
					func(tr *tracer) R.Reader[int, Either[int]] {
						return fromeither.ChainFirstEitherK(G.Chain[RdE[int], RdE[int]], G.Map[RdE[string], RdE[int]], RE.FromEither[int, string, string], ek)(tr.re("fa", in))
					})
			})
			t.Run("ChainReaderK", func(t *testing.T) {
				rk := func(tr *tracer) func(int) R.Reader[int, int] {
					return func(a int) R.Reader[int, int] { return tr.rd("rk", a) }
				}
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[int]] { return RE.ChainReaderK[string](rk(tr))(tr.re("fa", in)) },
					func(tr *tracer) R.Reader[int, Either[int]] {
						return G.Chain[RdE[int], RdE[int]](F.Flow2(rk(tr), RE.FromReader[string, int, int]))(tr.re("fa", in))
					})
			})
			lk := func(tr *tracer) func(string) RdE[int] {
				return func(string) RdE[int] { return tr.re("lk", kin*2) }
			}
			t.Run("ChainLeft", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[int]] { return RE.ChainLeft(lk(tr))(tr.re("fa", in)) },
					func(tr *tracer) R.Reader[int, Either[int]] {
						return R.Chain(ET.Fold(lk(tr), RE.Of[int, string, int]))(tr.re("fa", in))
					})
			})
			t.Run("OrElse", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[int]] { return RE.OrElse(lk(tr))(tr.re("fa", in)) },
					func(tr *tracer) R.Reader[int, Either[int]] {
						return eithert.MatchE(R.MonadChain[int, Either[int], Either[int]], lk(tr), RE.Of[int, string, int])(tr.re("fa", in))
					})
			})
			t.Run("ChainFirstLeft", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[int]] { return RE.ChainFirstLeft[int](lk(tr))(tr.re("fa", in)) },
					func(tr *tracer) R.Reader[int, Either[int]] {
						return eithert.ChainFirstLeft(R.Chain[int, Either[int], Either[int]], R.Map[int, Either[int], Either[int]], R.Of[int, Either[int]], lk(tr))(tr.re("fa", in))
					})
			})
			t.Run("MonadChainFirstLeft", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[int]] { return RE.MonadChainFirstLeft(tr.re("fa", in), lk(tr)) },
					func(tr *tracer) R.Reader[int, Either[int]] {
						return eithert.MonadChainFirstLeft(R.MonadChain[int, Either[int], Either[int]], R.MonadMap[int, Either[int], Either[int]], R.Of[int, Either[int]], tr.re("fa", in), lk(tr))
					})
			})
			second := func(tr *tracer) func() RdE[int] {
				return func() RdE[int] { return tr.re("second", kin*3) }
			}
			t.Run("Alt", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[int]] { return RE.Alt(second(tr))(tr.re("first", in)) },
					func(tr *tracer) R.Reader[int, Either[int]] {
						return eithert.Alt(R.Of[int, Either[int]], R.Chain[int, Either[int], Either[int]], second(tr))(tr.re("first", in))
					})
			})
		}
	}
}

func TestFusedLaws_Fold(t *testing.T) {
	for _, in := range inputs {
		onLeft := func(tr *tracer) func(string) R.Reader[int, int] {
			return func(string) R.Reader[int, int] { return tr.rd("left", 0) }
		}
		onRight := func(tr *tracer) func(int) R.Reader[int, int] {
			return func(a int) R.Reader[int, int] { return tr.rd("right", a) }
		}
		t.Run("Fold", func(t *testing.T) {
			runBoth(t,
				func(tr *tracer) R.Reader[int, int] { return RE.Fold(onLeft(tr), onRight(tr))(tr.re("fa", in)) },
				func(tr *tracer) R.Reader[int, int] {
					return eithert.MatchE(R.MonadChain[int, Either[int], int], onLeft(tr), onRight(tr))(tr.re("fa", in))
				})
		})
		t.Run("GetOrElse", func(t *testing.T) {
			runBoth(t,
				func(tr *tracer) R.Reader[int, int] { return RE.GetOrElse(onLeft(tr))(tr.re("fa", in)) },
				func(tr *tracer) R.Reader[int, int] {
					return eithert.GetOrElse(R.MonadChain[int, Either[int], int], R.Of[int, int], onLeft(tr))(tr.re("fa", in))
				})
		})
		t.Run("OrLeft", func(t *testing.T) {
			toLen := func(tr *tracer) func(string) R.Reader[int, int] {
				return func(s string) R.Reader[int, int] { return tr.rd("orleft", len(s)) }
			}
			runBoth(t,
				func(tr *tracer) R.Reader[int, ET.Either[int, int]] { return RE.OrLeft[int](toLen(tr))(tr.re("fa", in)) },
				func(tr *tracer) R.Reader[int, ET.Either[int, int]] {
					return eithert.OrLeft(
						R.MonadChain[int, Either[int], ET.Either[int, int]],
						R.MonadMap[int, int, ET.Either[int, int]],
						R.Of[int, ET.Either[int, int]],
						toLen(tr))(tr.re("fa", in))
				})
		})
	}
}

func TestFusedLaws_Apply(t *testing.T) {
	add := F.Curry2(func(a, b int) int { return a*10 + b })
	for _, fin := range inputs {
		for _, in := range inputs {
			t.Run("MonadAp", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[int]] {
						return RE.MonadAp(RE.Map[int, string](add)(tr.re("fab", fin)), tr.re("fa", in))
					},
					func(tr *tracer) R.Reader[int, Either[int]] {
						return readert.MonadAp[RdE[int], RdE[int], RdE[func(int) int], int, int](ET.MonadAp[int, string, int], RE.Map[int, string](add)(tr.re("fab", fin)), tr.re("fa", in))
					})
			})
			t.Run("Ap", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[int]] {
						return RE.Ap[int](tr.re("fa", in))(RE.Map[int, string](add)(tr.re("fab", fin)))
					},
					func(tr *tracer) R.Reader[int, Either[int]] {
						return readert.Ap[RdE[int], RdE[int], RdE[func(int) int], int, int](ET.Ap[int, string, int], tr.re("fa", in))(RE.Map[int, string](add)(tr.re("fab", fin)))
					})
			})
		}
	}
}

func TestFusedLaws_Bind(t *testing.T) {
	for _, in := range inputs {
		start := func(tr *tracer) RdE[pinState] {
			return RE.Map[int, string](func(y int) pinState { return pinState{Y: y} })(tr.re("fs", in))
		}
		for _, kin := range inputs {
			k := func(tr *tracer) func(pinState) RdE[int] {
				return func(s pinState) RdE[int] { return tr.re("k", kin*(s.Y+5)) }
			}
			t.Run("Bind", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[pinState]] { return RE.Bind(pinSetX, k(tr))(start(tr)) },
					func(tr *tracer) R.Reader[int, Either[pinState]] {
						return INTC.Bind(G.Chain[RdE[pinState], RdE[pinState]], G.Map[RdE[int], RdE[pinState]], pinSetX, k(tr))(start(tr))
					})
			})
			t.Run("ApS", func(t *testing.T) {
				runBoth(t,
					func(tr *tracer) R.Reader[int, Either[pinState]] { return RE.ApS(pinSetX, tr.re("fa", kin))(start(tr)) },
					func(tr *tracer) R.Reader[int, Either[pinState]] {
						return INTA.ApS(
							G.Ap[RdE[int], RdE[pinState], RdE[func(int) pinState]],
							G.Map[RdE[pinState], RdE[func(int) pinState]],
							pinSetX, tr.re("fa", kin))(start(tr))
					})
			})
		}
		t.Run("Let", func(t *testing.T) {
			f := func(s pinState) int { return s.Y * 3 }
			runBoth(t,
				func(tr *tracer) R.Reader[int, Either[pinState]] { return RE.Let[int, string](pinSetX, f)(start(tr)) },
				func(tr *tracer) R.Reader[int, Either[pinState]] {
					return INTF.Let(G.Map[RdE[pinState], RdE[pinState]], pinSetX, f)(start(tr))
				})
		})
		t.Run("LetTo", func(t *testing.T) {
			runBoth(t,
				func(tr *tracer) R.Reader[int, Either[pinState]] { return RE.LetTo[int, string](pinSetX, 9)(start(tr)) },
				func(tr *tracer) R.Reader[int, Either[pinState]] {
					return INTF.LetTo(G.Map[RdE[pinState], RdE[pinState]], pinSetX, 9)(start(tr))
				})
		})
		t.Run("BindTo", func(t *testing.T) {
			toState := func(y int) pinState { return pinState{Y: y} }
			runBoth(t,
				func(tr *tracer) R.Reader[int, Either[pinState]] {
					return RE.BindTo[int, string](toState)(tr.re("fa", in))
				},
				func(tr *tracer) R.Reader[int, Either[pinState]] {
					return INTC.BindTo(G.Map[RdE[int], RdE[pinState]], toState)(tr.re("fa", in))
				})
		})
	}
	t.Run("Do", func(t *testing.T) {
		assert.Equal(t, G.Do[RdE[pinState]](pinState{X: 1})(0), RE.Do[int, string](pinState{X: 1})(0))
	})
}

func TestFusedLaws_Traverse(t *testing.T) {
	// a negative element yields Left: every element reader is still applied,
	// in order, and the leftmost Left wins, exactly like the Ap fold
	for _, in := range [][]int{nil, {}, {1}, {1, 2, 3, 4, 5}, {1, -2, 3}, {-1, 2, -3}} {
		f := func(tr *tracer) func(int) RdE[string] {
			return func(a int) RdE[string] {
				return RE.Map[int, string](strconv.Itoa)(tr.re(fmt.Sprint("e", a), a*2))
			}
		}
		runBoth(t,
			func(tr *tracer) R.Reader[int, Either[[]string]] { return RE.TraverseArray(f(tr))(in) },
			func(tr *tracer) R.Reader[int, Either[[]string]] {
				return INTAR.Traverse[[]int](
					G.Of[RdE[[]string]],
					G.Map[RdE[[]string], RdE[func(string) []string]],
					G.Ap[RdE[string], RdE[[]string], RdE[func(string) []string]],
					f(tr))(in)
			})
		runBoth(t,
			func(tr *tracer) R.Reader[int, Either[[]string]] {
				return RE.TraverseArrayWithIndex(func(i, a int) RdE[string] { return f(tr)(a + i) })(in)
			},
			func(tr *tracer) R.Reader[int, Either[[]string]] {
				return G.TraverseArrayWithIndex[RdE[string], RdE[[]string], []int](func(i, a int) RdE[string] { return f(tr)(a + i) })(in)
			})
		runBoth(t,
			func(tr *tracer) R.Reader[int, Either[[]string]] {
				return RE.SequenceArray(INTAR.MonadMap[[]int, []RdE[string]](in, f(tr)))
			},
			func(tr *tracer) R.Reader[int, Either[[]string]] {
				return G.SequenceArray[RdE[string], RdE[[]string]](INTAR.MonadMap[[]int, []RdE[string]](in, f(tr)))
			})
	}
}

func TestFusedLaws_TraverseBuildTime(t *testing.T) {
	t.Run("f is applied when the traversal is built", func(t *testing.T) {
		calls := 0
		f := func(a int) RdE[int] { calls++; return RE.Of[int, string](a) }
		m := RE.TraverseArray(f)([]int{1, 2, 3})
		assert.Equal(t, 3, calls)
		m(0)
		m(0)
		assert.Equal(t, 3, calls)
	})
	t.Run("SequenceArray snapshots its input", func(t *testing.T) {
		in := []RdE[int]{RE.Of[int, string](1), RE.Of[int, string](2)}
		m := RE.SequenceArray(in)
		in[0] = RE.Of[int, string](9)
		assert.Equal(t, ET.Right[string]([]int{1, 2}), m(0))
	})
	t.Run("empty input yields Right(nil)", func(t *testing.T) {
		v, _ := ET.Unwrap(RE.TraverseArray(RE.Of[int, string, int])(nil)(0))
		assert.Nil(t, v)
	})
}
