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
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/apply"
	"github.com/IBM/fp-go/v2/internal/chain"
	"github.com/IBM/fp-go/v2/internal/functor"
	"github.com/IBM/fp-go/v2/internal/pointed"
	R "github.com/IBM/fp-go/v2/reader/generic"
)

// here we implement the monadic operations using callbacks from
// higher kinded types, as good a golang allows use to do this

// flip turns a Kleisli arrow into a reader of continuations for the lower monad.
func flip[GEB ~func(E) HKTB, E, A, HKTB any](f func(A) GEB) func(E) func(A) HKTB {
	return func(r E) func(A) HKTB {
		return func(a A) HKTB {
			return f(a)(r)
		}
	}
}

// chainK applies the chain-like operation fchain of the lower monad to the continuation f
// and the value produced by the reader, both evaluated with the same environment.
func chainK[GEA ~func(E) HKTA, GEB ~func(E) HKTB, GEC ~func(E) HKTC, A, E, HKTA, HKTB, HKTC any](
	fchain func(func(A) HKTB) func(HKTA) HKTC,
	f func(A) GEB,
) func(GEA) GEC {
	return F.Bind1st(R.MonadAp[GEA, GEC, func(E) func(HKTA) HKTC], F.Flow2(flip(f), fchain))
}

// MonadMap transforms the value of a ReaderT using the map operation of the lower monad.
func MonadMap[GEA ~func(E) HKTA, GEB ~func(E) HKTB, E, A, B, HKTA, HKTB any](
	fmap func(HKTA, func(A) B) HKTB,
	fa GEA,
	f func(A) B,
) GEB {
	return Map[GEA, GEB](F.Bind2of2(fmap), f)(fa)
}

// Map is the curried version of MonadMap.
func Map[GEA ~func(E) HKTA, GEB ~func(E) HKTB, E, A, B, HKTA, HKTB any](
	fmap functor.MapType[A, B, HKTA, HKTB],
	f func(A) B,
) func(GEA) GEB {
	return R.Map[GEA, GEB](fmap(f))
}

// MonadChain sequences two ReaderT computations, both run with the same environment.
func MonadChain[GEA ~func(E) HKTA, GEB ~func(E) HKTB, A, E, HKTA, HKTB any](
	fchain chain.MonadChainType[A, HKTA, HKTB],
	ma GEA,
	f func(A) GEB,
) GEB {
	return Chain[GEA, GEB](F.Bind2of2(fchain), f)(ma)
}

// MonadChainFirst sequences two ReaderT computations, both run with the same environment,
// and keeps the value of the first one.
func MonadChainFirst[GEA ~func(E) HKTA, GEB ~func(E) HKTB, A, E, HKTA, HKTB any](
	fchain chain.MonadChainFirstType[A, HKTA, HKTB],
	ma GEA,
	f func(A) GEB,
) GEA {
	return ChainFirst[GEA, GEB](F.Bind2of2(fchain), f)(ma)
}

// Chain is the curried version of MonadChain.
func Chain[GEA ~func(E) HKTA, GEB ~func(E) HKTB, A, E, HKTA, HKTB any](
	fchain chain.ChainType[A, HKTA, HKTB],
	f func(A) GEB,
) func(GEA) GEB {
	return chainK[GEA, GEB, GEB](fchain, f)
}

// ChainFirst is the curried version of MonadChainFirst.
func ChainFirst[GEA ~func(E) HKTA, GEB ~func(E) HKTB, A, E, HKTA, HKTB any](
	fchain chain.ChainFirstType[A, HKTA, HKTB],
	f func(A) GEB,
) func(GEA) GEA {
	return chainK[GEA, GEB, GEA](fchain, f)
}

// MonadOf lifts a value into ReaderT, ignoring the environment.
func MonadOf[GEA ~func(E) HKTA, E, A, HKTA any](fof pointed.OfType[A, HKTA], a A) GEA {
	return R.MakeReader(F.Ignore1of1[E](F.Bind1of1(fof)(a)))
}

// MonadAp applies the function produced by fab to the value produced by fa, both run with
// the same environment. The reader fab is evaluated before fa.
//
// HKTFAB = HKT[func(A)B]
func MonadAp[GEA ~func(E) HKTA, GEB ~func(E) HKTB, GEFAB ~func(E) HKTFAB, E, A, HKTA, HKTB, HKTFAB any](fap func(HKTFAB, HKTA) HKTB, fab GEFAB, fa GEA) GEB {
	return R.MonadAp[GEA, GEB](F.Flow2(fab, F.Bind1of2(fap)), fa)
}

// Ap is the curried version of MonadAp. The reader fa is evaluated before fab.
func Ap[GEA ~func(E) HKTA, GEB ~func(E) HKTB, GEFAB ~func(E) HKTFAB, E, A, HKTA, HKTB, HKTFAB any](
	fap apply.ApType[HKTA, HKTB, HKTFAB],
	fa GEA) func(GEFAB) GEB {
	return F.Bind1st(R.MonadAp[GEFAB, GEB, func(E) func(HKTFAB) HKTB], F.Flow2(fa, fap))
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
	return F.Bind13of3(MonadAlt[LAZY, GEA, E, HKTA])(falt, second)
}

// MonadFromReader lifts a Reader into ReaderT using the of operation of the lower monad.
func MonadFromReader[GA ~func(E) A, GEA ~func(E) HKTA, E, A, HKTA any](
	fof pointed.OfType[A, HKTA], ma GA) GEA {
	return R.MakeReader(F.Flow2(ma, fof))
}

// FromReader is the curried version of MonadFromReader.
func FromReader[GA ~func(E) A, GEA ~func(E) HKTA, E, A, HKTA any](
	fof pointed.OfType[A, HKTA]) func(ma GA) GEA {
	return F.Bind1st(MonadFromReader[GA, GEA, E, A, HKTA], fof)
}
