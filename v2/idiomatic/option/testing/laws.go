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

// Package testing provides law helpers for the idiomatic Option represented as a (value, bool) tuple.
package testing

import (
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	O "github.com/IBM/fp-go/v2/idiomatic/option"
	"github.com/stretchr/testify/assert"
)

// AssertLaws asserts the functor, applicative and monad laws for the idiomatic Option.
//
// The laws are checked for Some(a) and for None. They include functor identity and
// composition, applicative identity, homomorphism, interchange and composition, monad
// left identity, right identity and associativity, and the consistency of Map and Ap
// with Chain and Of.
//
// Type Parameters:
//   - A: Type of the initial value
//   - B: Type after applying ab
//   - C: Type after applying bc
//
// Parameters:
//   - t: The testing instance
//   - eqa: Equality for A
//   - eqb: Equality for B
//   - eqc: Equality for C
//   - ab: A function from A to B
//   - bc: A function from B to C
//
// Returns:
//   - func(A) bool: A function that checks all laws for the given value and reports whether they hold
func AssertLaws[A, B, C any](t *testing.T,
	eqa EQ.Eq[A],
	eqb EQ.Eq[B],
	eqc EQ.Eq[C],

	ab func(A) B,
	bc func(B) C,
) func(a A) bool {

	ea, eb, ec := O.Eq(eqa), O.Eq(eqb), O.Eq(eqc)

	abK := func(a A) (B, bool) { return O.Of(ab(a)) }
	bcK := func(b B) (C, bool) { return O.Of(bc(b)) }

	check := func(name string, ok bool) bool {
		return assert.True(t, ok, name)
	}

	laws := func(a A, aok bool) bool {
		// functor
		identity := check("functor identity", ea(O.Map(F.Identity[A])(a, aok))(a, aok))
		composition := check("functor composition", ec(O.Map(F.Flow2(ab, bc))(a, aok))(O.Map(bc)(O.Map(ab)(a, aok))))
		// applicative
		apIdentity := check("applicative identity", ea(O.Ap[A](a, aok)(O.Of(F.Identity[A])))(a, aok))
		compose := func(g func(B) C) func(func(A) B) func(A) C {
			return F.Bind2nd(F.Flow2[func(A) B, func(B) C], g)
		}
		apComposition := check("applicative composition", ec(
			O.Ap[C](a, aok)(O.Ap[func(A) C](O.Of(ab))(O.Map(compose)(O.Of(bc)))),
		)(
			O.Ap[C](O.Ap[B](a, aok)(O.Of(ab)))(O.Of(bc)),
		))
		// monad
		rightIdentity := check("monad right identity", ea(O.Chain(O.Of[A])(a, aok))(a, aok))
		associativity := check("monad associativity", ec(O.Chain(bcK)(O.Chain(abK)(a, aok)))(O.Chain(func(x A) (C, bool) {
			return O.Chain(bcK)(abK(x))
		})(a, aok)))
		mapChain := check("map == chain . of", eb(O.Map(ab)(a, aok))(O.Chain(abK)(a, aok)))
		apChain := check("ap consistent with chain", eb(O.Ap[B](a, aok)(O.Of(ab)))(O.Chain(func(f func(A) B) (B, bool) {
			return O.Map(f)(a, aok)
		})(O.Of(ab))))
		return identity && composition && apIdentity && apComposition &&
			rightIdentity && associativity && mapChain && apChain
	}

	return func(a A) bool {
		// homomorphism and left identity only make sense for Some
		homomorphism := check("applicative homomorphism", eb(O.Ap[B](O.Of(a))(O.Of(ab)))(O.Of(ab(a))))
		leftIdentity := check("monad left identity", eb(O.Chain(abK)(O.Of(a)))(abK(a)))
		interchange := func(fab func(A) B, fabok bool) bool {
			return check("applicative interchange", eb(O.Ap[B](O.Of(a))(fab, fabok))(O.Ap[B](fab, fabok)(O.Of(func(f func(A) B) B {
				return f(a)
			}))))
		}
		var zero A
		return homomorphism && leftIdentity && interchange(O.Of(ab)) && interchange(ab, false) &&
			laws(O.Of(a)) && laws(zero, false)
	}
}
