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

package ioresult

import (
	"github.com/IBM/fp-go/v2/idiomatic/result"
	L "github.com/IBM/fp-go/v2/internal/common"
)

// Do starts a do-notation computation with an initial state.
// This is the entry point for building complex computations using the do-notation style.
//
//go:inline
func Do[S any](
	empty S,
) IOResult[S] {
	return Of(empty)
}

// Bind adds a computation step in do-notation, extending the state with a new field.
// The setter function determines how the new value is added to the state.
//
//go:inline
func Bind[S1, S2, T any](
	setter func(T) func(S1) S2,
	f Kleisli[S1, T],
) Operator[S1, S2] {
	return func(fa IOResult[S1]) IOResult[S2] {
		return monadBind(fa, setter, f)
	}
}

// monadBind is the fused body of Bind.
// fused: chain.Bind composes Chain, Map and a flipped setter closure per run
func monadBind[S1, S2, T any](fa IOResult[S1], setter func(T) func(S1) S2, f Kleisli[S1, T]) IOResult[S2] {
	return func() (S2, error) {
		s1, err := fa()
		if err != nil {
			return result.Left[S2](err)
		}
		t, err := f(s1)()
		if err != nil {
			return result.Left[S2](err)
		}
		return result.Of(setter(t)(s1))
	}
}

// Let adds a pure transformation step in do-notation.
// Unlike Bind, the function does not return an IOResult, making it suitable for pure computations.
//
//go:inline
func Let[S1, S2, T any](
	setter func(T) func(S1) S2,
	f func(S1) T,
) Operator[S1, S2] {
	return func(fa IOResult[S1]) IOResult[S2] {
		return monadLet(fa, setter, f)
	}
}

// monadLet is the fused body of Let.
// fused: functor.Let composes Map with a setter closure
func monadLet[S1, S2, T any](fa IOResult[S1], setter func(T) func(S1) S2, f func(S1) T) IOResult[S2] {
	return func() (S2, error) {
		s1, err := fa()
		if err != nil {
			return result.Left[S2](err)
		}
		return result.Of(setter(f(s1))(s1))
	}
}

// LetTo adds a constant value to the state in do-notation.
func LetTo[S1, S2, T any](
	setter func(T) func(S1) S2,
	b T,
) Operator[S1, S2] {
	// the setter is applied to b once, when the operator is built
	set := setter(b)
	return func(fa IOResult[S1]) IOResult[S2] {
		return MonadMap(fa, set)
	}
}

// BindTo wraps a value in an initial state structure.
// This is typically the first operation after creating an IOResult in do-notation.
func BindTo[S1, T any](
	setter func(T) S1,
) Operator[T, S1] {
	return func(fa IOResult[T]) IOResult[S1] {
		return MonadMap(fa, setter)
	}
}

// ApS applies an IOResult to extend the state in do-notation.
// This is used to add independent computations that don't depend on previous results.
func ApS[S1, S2, T any](
	setter func(T) func(S1) S2,
	fa IOResult[T],
) Operator[S1, S2] {
	return func(fs IOResult[S1]) IOResult[S2] {
		return monadApS(fs, setter, fa)
	}
}

// monadApS is the fused body of ApS.
// fused: apply.ApS composes Ap and Map with a flipped setter closure; like the
// parallel Ap, fs runs on a new goroutine, fa on the calling one, the error of fs wins
func monadApS[S1, S2, T any](fs IOResult[S1], setter func(T) func(S1) S2, fa IOResult[T]) IOResult[S2] {
	return func() (S2, error) {
		s1, serr, t, terr := runPar(fs, fa)
		if serr != nil {
			return result.Left[S2](serr)
		}
		if terr != nil {
			return result.Left[S2](terr)
		}
		return result.Of(setter(t)(s1))
	}
}

// ApSL applies an IOResult using a lens to update a specific field in the state.
func ApSL[S, T any](
	lens L.Lens[S, T],
	fa IOResult[T],
) Operator[S, S] {
	return ApS(lens.Set, fa)
}

// BindL binds a computation using a lens to focus on a specific field.
func BindL[S, T any](
	lens L.Lens[S, T],
	f Kleisli[T, T],
) Operator[S, S] {
	get, set := lens.Get, lens.Set
	return func(fa IOResult[S]) IOResult[S] {
		return monadBindL(fa, get, set, f)
	}
}

// monadBindL is the fused body of BindL.
// fused: Bind over F.Flow2(lens.Get, f) adds a composed closure per operator and the Bind closures per run
func monadBindL[S, T any](fa IOResult[S], get func(S) T, set func(T) func(S) S, f Kleisli[T, T]) IOResult[S] {
	return func() (S, error) {
		s, err := fa()
		if err != nil {
			return result.Left[S](err)
		}
		t, err := f(get(s))()
		if err != nil {
			return result.Left[S](err)
		}
		return result.Of(set(t)(s))
	}
}

// LetL applies a pure transformation using a lens to update a specific field.
func LetL[S, T any](
	lens L.Lens[S, T],
	f func(T) T,
) Operator[S, S] {
	get, set := lens.Get, lens.Set
	return func(fa IOResult[S]) IOResult[S] {
		return monadLetL(fa, get, set, f)
	}
}

// monadLetL is the fused body of LetL.
// fused: Let over F.Flow2(lens.Get, f) adds a composed closure and a setter closure per operator
func monadLetL[S, T any](fa IOResult[S], get func(S) T, set func(T) func(S) S, f func(T) T) IOResult[S] {
	return func() (S, error) {
		s, err := fa()
		if err != nil {
			return result.Left[S](err)
		}
		return result.Of(set(f(get(s)))(s))
	}
}

// LetToL sets a field to a constant value using a lens.
func LetToL[S, T any](
	lens L.Lens[S, T],
	b T,
) Operator[S, S] {
	return LetTo(lens.Set, b)
}
