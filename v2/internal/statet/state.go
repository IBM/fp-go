// Copyright (c) 2024 - 2025 IBM Corp.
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

// Package statet implements the state monad transformer StateT[S, M, A] = func(S) M[Pair[S, A]]
// generically over the operations of the lower monad M.
//
// Everything that does not depend on the run (lifted functions, continuations) is built once
// when the operator is built, and the returned closures call the operations of M directly.
package statet

import (
	"github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/pair"
)

// Uncurry turns a state Kleisli arrow into a function of the pair (state, value) produced by the
// lower monad.
func Uncurry[
	HKTSB ~func(S) HKTB,
	HKTB,
	S, A any,
](f func(A) HKTSB) func(pair.Pair[S, A]) HKTB {
	return func(p pair.Pair[S, A]) HKTB {
		return f(pair.Tail(p))(pair.Head(p))
	}
}

// Of lifts a value into StateT, the state is passed through unchanged.
func Of[
	HKTSA ~func(S) HKTA,
	HKTA,
	S, A any,
](
	fof func(pair.Pair[S, A]) HKTA,

	a A) HKTSA {

	return func(s S) HKTA {
		return fof(pair.MakePair(s, a))
	}
}

// MonadMap transforms the value of a StateT using the map operation of the lower monad.
func MonadMap[
	HKTSA ~func(S) HKTA,
	HKTSB ~func(S) HKTB,
	HKTA,
	HKTB,
	S, A, B any,
](
	fmap func(HKTA, func(pair.Pair[S, A]) pair.Pair[S, B]) HKTB,

	fa HKTSA,
	f func(A) B,
) HKTSB {
	pf := pair.Map[S](f)
	return func(s S) HKTB {
		return fmap(fa(s), pf)
	}
}

// Map is the curried version of MonadMap.
func Map[
	HKTSA ~func(S) HKTA,
	HKTSB ~func(S) HKTB,
	HKTA,
	HKTB,
	S, A, B any,
](
	fmap func(func(pair.Pair[S, A]) pair.Pair[S, B]) func(HKTA) HKTB,

	f func(A) B,
) func(HKTSA) HKTSB {
	mp := fmap(pair.Map[S](f))

	return func(fa HKTSA) HKTSB {
		return func(s S) HKTB {
			return mp(fa(s))
		}
	}
}

// MonadChain sequences two StateT computations, the state produced by fa is passed to the
// computation returned by f.
func MonadChain[
	HKTSA ~func(S) HKTA,
	HKTSB ~func(S) HKTB,
	HKTA,
	HKTB,
	S, A any,
](
	fchain func(HKTA, func(pair.Pair[S, A]) HKTB) HKTB,

	fa HKTSA,
	f func(A) HKTSB,
) HKTSB {
	k := Uncurry(f)
	return func(s S) HKTB {
		return fchain(fa(s), k)
	}
}

// Chain is the curried version of MonadChain.
func Chain[
	HKTSA ~func(S) HKTA,
	HKTSB ~func(S) HKTB,
	HKTA,
	HKTB,
	S, A any,
](
	fchain func(func(pair.Pair[S, A]) HKTB) func(HKTA) HKTB,

	f func(A) HKTSB,
) func(HKTSA) HKTSB {
	mp := fchain(Uncurry(f))

	return func(fa HKTSA) HKTSB {
		return func(s S) HKTB {
			return mp(fa(s))
		}
	}
}

// MonadChainFirst sequences two StateT computations like MonadChain, but keeps the value of the
// first one. The state produced by the second computation is the resulting state.
func MonadChainFirst[
	HKTSA ~func(S) HKTA,
	HKTSB ~func(S) HKTB,
	HKTA,
	HKTB,
	S, A, B any,
](
	fchain func(HKTA, func(pair.Pair[S, A]) HKTA) HKTA,
	fmap func(HKTB, func(pair.Pair[S, B]) pair.Pair[S, A]) HKTA,

	fa HKTSA,
	f func(A) HKTSB,
) HKTSA {
	k := func(p pair.Pair[S, A]) HKTA {
		a := pair.Tail(p)
		return fmap(f(a)(pair.Head(p)), func(pb pair.Pair[S, B]) pair.Pair[S, A] {
			return pair.MakePair(pair.Head(pb), a)
		})
	}
	return func(s S) HKTA {
		return fchain(fa(s), k)
	}
}

// ChainFirst is the curried version of MonadChainFirst.
func ChainFirst[
	HKTSA ~func(S) HKTA,
	HKTSB ~func(S) HKTB,
	HKTA,
	HKTB,
	S, A, B any,
](
	fchain func(HKTA, func(pair.Pair[S, A]) HKTA) HKTA,
	fmap func(HKTB, func(pair.Pair[S, B]) pair.Pair[S, A]) HKTA,

	f func(A) HKTSB,
) func(HKTSA) HKTSA {
	return func(fa HKTSA) HKTSA {
		return MonadChainFirst(fchain, fmap, fa, f)
	}
}

// MonadAp applies the function produced by fab to the value produced by fa, threading the
// state through fab first and then through fa.
func MonadAp[
	HKTSA ~func(S) HKTA,
	HKTSB ~func(S) HKTB,
	HKTSAB ~func(S) HKTAB,
	HKTA,
	HKTB,
	HKTAB,

	S, A, B any,
](
	fmap func(HKTA, func(pair.Pair[S, A]) pair.Pair[S, B]) HKTB,
	fchain func(HKTAB, func(pair.Pair[S, func(A) B]) HKTB) HKTB,

	fab HKTSAB,
	fa HKTSA,
) HKTSB {
	k := func(ab pair.Pair[S, func(A) B]) HKTB {
		return fmap(fa(pair.Head(ab)), pair.Map[S](pair.Tail(ab)))
	}
	return func(s S) HKTB {
		return fchain(fab(s), k)
	}
}

// Ap is the curried version of MonadAp.
func Ap[
	HKTSA ~func(S) HKTA,
	HKTSB ~func(S) HKTB,
	HKTSAB ~func(S) HKTAB,
	HKTA,
	HKTB,
	HKTAB,

	S, A, B any,
](
	fmap func(func(pair.Pair[S, A]) pair.Pair[S, B]) func(HKTA) HKTB,
	fchain func(func(pair.Pair[S, func(A) B]) HKTB) func(HKTAB) HKTB,

	fa HKTSA,
) func(HKTSAB) HKTSB {
	mp := fchain(func(ab pair.Pair[S, func(A) B]) HKTB {
		return fmap(pair.Map[S](pair.Tail(ab)))(fa(pair.Head(ab)))
	})
	return func(fab HKTSAB) HKTSB {
		return func(s S) HKTB {
			return mp(fab(s))
		}
	}
}

// FromF lifts a computation of the lower monad into StateT, the state is passed through unchanged.
func FromF[
	HKTSA ~func(S) HKTA,
	HKTA,

	HKTFA,

	S, A any,
](
	fmap func(HKTFA, func(A) pair.Pair[S, A]) HKTA,
	ma HKTFA) HKTSA {

	return func(s S) HKTA {
		return fmap(ma, func(a A) pair.Pair[S, A] {
			return pair.MakePair(s, a)
		})
	}
}

// FromState lifts a State computation into StateT. sa runs when the state is applied.
func FromState[
	HKTSA ~func(S) HKTA,
	ST ~func(S) pair.Pair[S, A],
	HKTA,

	S, A any,
](
	fof func(pair.Pair[S, A]) HKTA,
	sa ST,
) HKTSA {
	return func(s S) HKTA {
		return fof(sa(s))
	}
}

// Get returns the current state as the value.
func Get[
	HKTSS ~func(S) HKTS,
	HKTS,
	S any,
](fof func(pair.Pair[S, S]) HKTS) HKTSS {
	return func(s S) HKTS {
		return fof(pair.MakePair(s, s))
	}
}

// Gets returns a value computed from the current state, the state is unchanged.
func Gets[
	HKTSA ~func(S) HKTA,
	HKTA,
	S, A any,
](fof func(pair.Pair[S, A]) HKTA, f func(S) A) HKTSA {
	return func(s S) HKTA {
		return fof(pair.MakePair(s, f(s)))
	}
}

// Modify replaces the state by f applied to it, the value is Void.
func Modify[
	HKTSV ~func(S) HKTV,
	HKTV,
	S any,
](fof func(pair.Pair[S, function.Void]) HKTV, f func(S) S) HKTSV {
	return func(s S) HKTV {
		return fof(pair.MakePair(f(s), function.VOID))
	}
}

// Local transforms the computation of the lower monad that a StateT produces for each state,
// for example to change the environment of a reader-based lower monad. local runs when the state
// is applied.
func Local[
	HKTSA ~func(S) HKTA,
	HKTSB ~func(S) HKTB,
	HKTA,
	HKTB,
	S any,
](local func(HKTA) HKTB) func(HKTSA) HKTSB {
	return func(ma HKTSA) HKTSB {
		return func(s S) HKTB {
			return local(ma(s))
		}
	}
}

// Asks builds a StateT over a reader-based lower monad from a function of the environment.
// f runs when the environment is applied.
func Asks[
	HKTSA ~func(S) GRA,
	GRA ~func(R) HKTA,
	S, R, HKTA any,
](f func(R) HKTSA) HKTSA {
	return func(s S) GRA {
		return func(r R) HKTA {
			return f(r)(s)(r)
		}
	}
}

// WithResource acquires a resource with onCreate, passes it to the function, and releases it
// with onRelease, threading the state through the three steps. withResource is the resource
// bracket of the lower monad.
func WithResource[
	HKTSA ~func(S) HKTA,
	HKTSRES ~func(S) HKTRES,
	HKTSANY ~func(S) HKTANY,
	HKTA,
	HKTRES,
	HKTANY,
	S, RES any,
](
	withResource func(HKTRES, func(pair.Pair[S, RES]) HKTANY) func(func(pair.Pair[S, RES]) HKTA) HKTA,
	onCreate HKTSRES,
	onRelease func(RES) HKTSANY,
) func(func(RES) HKTSA) HKTSA {
	release := Uncurry(onRelease)
	return func(f func(RES) HKTSA) HKTSA {
		use := Uncurry(f)
		return func(s S) HKTA {
			return withResource(onCreate(s), release)(use)
		}
	}
}
