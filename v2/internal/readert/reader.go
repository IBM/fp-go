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

package readert

import (
	"github.com/IBM/fp-go/v2/internal/apply"
	"github.com/IBM/fp-go/v2/internal/chain"
	"github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/pointed"
	R "github.com/IBM/fp-go/v2/reader/generic"
)

// here we implement the monadic operations using callbacks from
// higher kinded types, as good a golang allows use to do this

// MonadMap transforms the value of a ReaderT using the map operation of the lower monad.
func MonadMap[GEA ~func(E) HKTA, GEB ~func(E) HKTB, E, A, B, HKTA, HKTB any](
	fmap func(HKTA, func(A) B) HKTB,
	fa GEA,
	f func(A) B,
) GEB {
	return MonadLift2[GEA, GEB](fmap, fa, f)
}

// Map is the curried version of MonadMap.
func Map[GEA ~func(E) HKTA, GEB ~func(E) HKTB, E, A, B, HKTA, HKTB any](
	fmap functor.MapType[A, B, HKTA, HKTB],
	f func(A) B,
) func(GEA) GEB {
	return Lift1[GEA, GEB](fmap(f))
}

// Lift1 applies a unary operation of the lower monad under the reader, for example a curried
// operator of the lower monad. op is called when the environment is applied.
func Lift1[GEA ~func(E) HKTA, GEB ~func(E) HKTB, E, HKTA, HKTB any](
	op func(HKTA) HKTB,
) func(GEA) GEB {
	return func(ma GEA) GEB {
		return func(r E) HKTB {
			return op(ma(r))
		}
	}
}

// MonadLift2 applies a binary operation of the lower monad under the reader, with the value
// computed for the environment as the first argument and x as the second. op is called when the
// environment is applied, so ma(r) and op run in the same phase as a hand-written
// func(r) { return op(ma(r), x) }.
func MonadLift2[GEA ~func(E) HKTA, GEB ~func(E) HKTB, E, X, HKTA, HKTB any](
	op func(HKTA, X) HKTB,
	ma GEA,
	x X,
) GEB {
	return func(r E) HKTB {
		return op(ma(r), x)
	}
}

// Lift2 is the curried version of MonadLift2.
func Lift2[GEA ~func(E) HKTA, GEB ~func(E) HKTB, E, X, HKTA, HKTB any](
	op func(HKTA, X) HKTB,
	x X,
) func(GEA) GEB {
	return func(ma GEA) GEB {
		return MonadLift2[GEA, GEB](op, ma, x)
	}
}

// MonadChain sequences two ReaderT computations, both run with the same environment.
func MonadChain[GEA ~func(E) HKTA, GEB ~func(E) HKTB, A, E, HKTA, HKTB any](
	fchain chain.MonadChainType[A, HKTA, HKTB],
	ma GEA,
	f func(A) GEB,
) GEB {
	return R.MakeReader(func(r E) HKTB {
		return fchain(ma(r), func(a A) HKTB {
			return f(a)(r)
		})
	})
}

// MonadChainFirst sequences two ReaderT computations, both run with the same environment,
// and keeps the value of the first one.
func MonadChainFirst[GEA ~func(E) HKTA, GEB ~func(E) HKTB, A, E, HKTA, HKTB any](
	fchain chain.MonadChainFirstType[A, HKTA, HKTB],
	ma GEA,
	f func(A) GEB,
) GEA {
	return R.MakeReader(func(r E) HKTA {
		return fchain(ma(r), func(a A) HKTB {
			return f(a)(r)
		})
	})
}

// Chain is the curried version of MonadChain.
func Chain[GEA ~func(E) HKTA, GEB ~func(E) HKTB, A, E, HKTA, HKTB any](
	fchain chain.ChainType[A, HKTA, HKTB],
	f func(A) GEB,
) func(GEA) GEB {
	return func(ma GEA) GEB {
		return R.MakeReader(func(r E) HKTB {
			return fchain(func(a A) HKTB {
				return f(a)(r)
			})(ma(r))
		})
	}
}

// ChainFirst is the curried version of MonadChainFirst.
func ChainFirst[GEA ~func(E) HKTA, GEB ~func(E) HKTB, A, E, HKTA, HKTB any](
	fchain chain.ChainFirstType[A, HKTA, HKTB],
	f func(A) GEB,
) func(GEA) GEA {
	return func(ma GEA) GEA {
		return R.MakeReader(func(r E) HKTA {
			return fchain(func(a A) HKTB {
				return f(a)(r)
			})(ma(r))
		})
	}
}

// MonadOf lifts a value into ReaderT, ignoring the environment.
func MonadOf[GEA ~func(E) HKTA, E, A, HKTA any](fof pointed.OfType[A, HKTA], a A) GEA {
	return R.MakeReader(func(_ E) HKTA {
		return fof(a)
	})
}

// MonadAp applies the function produced by fab to the value produced by fa, both run with
// the same environment. The reader fab is evaluated before fa.
//
// HKTFAB = HKT[func(A)B]
func MonadAp[GEA ~func(E) HKTA, GEB ~func(E) HKTB, GEFAB ~func(E) HKTFAB, E, A, HKTA, HKTB, HKTFAB any](fap func(HKTFAB, HKTA) HKTB, fab GEFAB, fa GEA) GEB {
	return R.MakeReader(func(r E) HKTB {
		return fap(fab(r), fa(r))
	})
}

// Ap is the curried version of MonadAp. The reader fa is evaluated before fab.
func Ap[GEA ~func(E) HKTA, GEB ~func(E) HKTB, GEFAB ~func(E) HKTFAB, E, A, HKTA, HKTB, HKTFAB any](
	fap apply.ApType[HKTA, HKTB, HKTFAB],
	fa GEA) func(GEFAB) GEB {
	return func(fab GEFAB) GEB {
		return func(r E) HKTB {
			return fap(fa(r))(fab(r))
		}
	}
}

// MonadAlt runs first and, if the lower monad falls back to its alternative, the lazily
// created second computation, both with the same environment. The second computation is
// only created when falt evaluates its lazy argument.
func MonadAlt[LAZY ~func() GEA, GEA ~func(E) HKTA, E, HKTA any](
	falt func(HKTA, func() HKTA) HKTA,
	first GEA,
	second LAZY,
) GEA {
	return func(r E) HKTA {
		return falt(first(r), func() HKTA {
			return second()(r)
		})
	}
}

// Alt is the curried version of MonadAlt.
func Alt[LAZY ~func() GEA, GEA ~func(E) HKTA, E, HKTA any](
	falt func(HKTA, func() HKTA) HKTA,
	second LAZY,
) func(GEA) GEA {
	// direct closure instead of F.Bind13of3, which builds an extra closure per call
	return func(first GEA) GEA {
		return MonadAlt(falt, first, second)
	}
}

// MonadFromReader lifts a Reader into ReaderT using the of operation of the lower monad.
func MonadFromReader[GA ~func(E) A, GEA ~func(E) HKTA, E, A, HKTA any](
	fof pointed.OfType[A, HKTA], ma GA) GEA {
	return func(r E) HKTA {
		return fof(ma(r))
	}
}

// FromReader is the curried version of MonadFromReader.
func FromReader[GA ~func(E) A, GEA ~func(E) HKTA, E, A, HKTA any](
	fof pointed.OfType[A, HKTA]) func(ma GA) GEA {
	return func(ma GA) GEA {
		return MonadFromReader[GA, GEA](fof, ma)
	}
}
