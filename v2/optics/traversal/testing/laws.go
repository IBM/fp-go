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

// Package testing provides law based test helpers for Traversal optics.
package testing

import (
	"testing"

	AR "github.com/IBM/fp-go/v2/array"
	C "github.com/IBM/fp-go/v2/constant"
	"github.com/IBM/fp-go/v2/endomorphism"
	E "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	M "github.com/IBM/fp-go/v2/monoid"
	G "github.com/IBM/fp-go/v2/optics/traversal/generic"
	"github.com/stretchr/testify/assert"
)

// TraversalIdentity tests the law
//
// modify(id) = id
//
// for a traversal specialised to the identity functor.
func TraversalIdentity[S, A any](
	t *testing.T,
	eqs E.Eq[S],
) func(tr G.Traversal[S, A, S, A]) func(s S) bool {
	return func(tr G.Traversal[S, A, S, A]) func(s S) bool {
		return func(s S) bool {
			return assert.True(t, eqs.Equals(tr(F.Identity[A])(s), s), "Traversal modify(id) = id")
		}
	}
}

// TraversalComposition tests the law
//
// modify(f) . modify(g) = modify(f . g)
//
// for a traversal specialised to the identity functor.
func TraversalComposition[S, A any](
	t *testing.T,
	eqs E.Eq[S],
) func(tr G.Traversal[S, A, S, A]) func(s S, f, g endomorphism.Endomorphism[A]) bool {
	return func(tr G.Traversal[S, A, S, A]) func(s S, f, g endomorphism.Endomorphism[A]) bool {
		return func(s S, f, g endomorphism.Endomorphism[A]) bool {
			return assert.True(t, eqs.Equals(F.Flow2(tr(g), tr(f))(s), tr(F.Flow2(g, f))(s)), "Traversal modify(f) . modify(g) = modify(f . g)")
		}
	}
}

// TraversalGetAllModify tests the consistency law between modification and extraction
//
// getAll(modify(f)(s)) = map(f)(getAll(s))
//
// where modify uses the traversal specialised to the identity functor and getAll uses the
// same traversal specialised to the constant functor over the array monoid.
func TraversalGetAllModify[S, A any](
	t *testing.T,
	eqa E.Eq[A],
) func(mod G.Traversal[S, A, S, A], get G.Traversal[S, A, C.Const[[]A, S], C.Const[[]A, A]]) func(s S, f endomorphism.Endomorphism[A]) bool {
	eqas := AR.Eq(eqa)
	return func(mod G.Traversal[S, A, S, A], get G.Traversal[S, A, C.Const[[]A, S], C.Const[[]A, A]]) func(s S, f endomorphism.Endomorphism[A]) bool {
		return func(s S, f endomorphism.Endomorphism[A]) bool {
			return assert.True(t, eqas.Equals(G.GetAll[[]A](mod(f)(s))(get), AR.Map(f)(G.GetAll[[]A](s)(get))), "Traversal getAll(modify(f)(s)) = map(f)(getAll(s))")
		}
	}
}

// TraversalFoldMapGetAll tests the consistency law between folding and extraction
//
// foldMap(f)(s) = concatAll(map(f)(getAll(s)))
//
// where fold is the traversal specialised to the constant functor over the monoid m and
// get is the same traversal specialised to the constant functor over the array monoid.
func TraversalFoldMapGetAll[S, A, R any](
	t *testing.T,
	eqr E.Eq[R],
	m M.Monoid[R],
) func(fold G.Traversal[S, A, C.Const[R, S], C.Const[R, A]], get G.Traversal[S, A, C.Const[[]A, S], C.Const[[]A, A]]) func(s S, f func(A) R) bool {
	return func(fold G.Traversal[S, A, C.Const[R, S], C.Const[R, A]], get G.Traversal[S, A, C.Const[[]A, S], C.Const[[]A, A]]) func(s S, f func(A) R) bool {
		return func(s S, f func(A) R) bool {
			return assert.True(t, eqr.Equals(G.FoldMap[S](f)(fold)(s), AR.FoldMap[A](m)(f)(G.GetAll[[]A](s)(get))), "Traversal foldMap(f) = concatAll . map(f) . getAll")
		}
	}
}

// AssertLaws tests the traversal laws
//
// modify(id) = id
// modify(f) . modify(g) = modify(f . g)
func AssertLaws[S, A any](
	t *testing.T,
	eqs E.Eq[S],
) func(tr G.Traversal[S, A, S, A]) func(s S, f, g endomorphism.Endomorphism[A]) bool {
	identity := TraversalIdentity[S, A](t, eqs)
	composition := TraversalComposition[S, A](t, eqs)
	return func(tr G.Traversal[S, A, S, A]) func(s S, f, g endomorphism.Endomorphism[A]) bool {
		id := identity(tr)
		comp := composition(tr)
		return func(s S, f, g endomorphism.Endomorphism[A]) bool {
			return id(s) && comp(s, f, g)
		}
	}
}
