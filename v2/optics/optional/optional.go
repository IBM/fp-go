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

// Package optional provides an optic for focusing on values that may not exist.
//
// # Overview
//
// Optional is an optic used to zoom inside a product. Unlike the Lens, the element that the Optional focuses
// on may not exist. An Optional[S, A] represents a relationship between a source type S and a focus type A,
// where the focus may or may not be present.
//
// # Optional Laws
//
// An Optional must satisfy the following laws, which are consistent with other functional programming libraries
// such as monocle-ts (https://gcanti.github.io/monocle-ts/modules/Optional.ts.html) and the Haskell lens library
// (https://hackage.haskell.org/package/lens):
//
//  1. GetSet Law (No-op on None):
//     If GetOption(s) returns None, then Set(a)(s) must return s unchanged (no-op).
//     This ensures that attempting to update a value that doesn't exist has no effect.
//
//     Formally: GetOption(s) = None => Set(a)(s) = s
//
//  2. SetGet Law (Get what you Set):
//     If GetOption(s) returns Some(_), then GetOption(Set(a)(s)) must return Some(a).
//     This ensures that after setting a value, you can retrieve it.
//
//     Formally: GetOption(s) = Some(_) => GetOption(Set(a)(s)) = Some(a)
//
//  3. SetSet Law (Last Set Wins):
//     Setting twice is the same as setting once with the final value.
//
//     Formally: Set(b)(Set(a)(s)) = Set(b)(s)
//
// # No-op Behavior
//
// A key property of Optional is that updating a value for which GetOption returns None is a no-op.
// This behavior is implemented through the optionalModify function, which only applies the modification
// if the optional value exists. When GetOption returns None, the original structure is returned unchanged.
//
// This is consistent with the behavior in:
//   - monocle-ts: Optional.modify returns the original value when the optional doesn't match
//   - Haskell lens: over and set operations are no-ops when the traversal finds no targets
//
// # Example
//
//	type Person struct {
//	    Name string
//	    Age  int
//	}
//
//	// Create an optional that focuses on non-empty names
//	nameOptional := MakeOptional(
//	    func(p Person) option.Option[string] {
//	        if p.Name != "" {
//	            return option.Some(p.Name)
//	        }
//	        return option.None[string]()
//	    },
//	    func(p Person, name string) Person {
//	        p.Name = name
//	        return p
//	    },
//	)
//
//	// When the optional matches, Set updates the value
//	person1 := Person{Name: "Alice", Age: 30}
//	updated1 := nameOptional.Set("Bob")(person1)
//	// updated1.Name == "Bob"
//
//	// When the optional doesn't match (Name is empty), Set is a no-op
//	person2 := Person{Name: "", Age: 30}
//	updated2 := nameOptional.Set("Bob")(person2)
//	// updated2 == person2 (unchanged)
package optional

import (
	"github.com/IBM/fp-go/v2/internal/common"
	O "github.com/IBM/fp-go/v2/option"
)

type (
	Optional[S, A any] = common.Optional[S, A]

	// Kleisli represents a function that takes a value of type A and returns an Optional[S, B].
	// This is commonly used for composing optionals in a monadic style.
	//
	// Type Parameters:
	//   - S: The source type of the resulting optional
	//   - A: The input type to the function
	//   - B: The focus type of the resulting optional
	Kleisli[S, A, B any] = common.OptionalKleisli[S, A, B]

	// Operator represents a function that transforms one optional into another.
	// It takes an Optional[S, A] and returns an Optional[S, B], allowing for optional transformations.
	//
	// Type Parameters:
	//   - S: The source type (remains constant)
	//   - A: The original focus type
	//   - B: The new focus type
	Operator[S, A, B any] = common.OptionalOperator[S, A, B]

	// Endomorphism is a function from a type to itself.
	Endomorphism[A any] = common.Endomorphism[A]
)

// MakeOptional creates an Optional based on a getter and a setter function. Make sure that the setter creates a (shallow) copy of the
// data. This happens automatically if the data is passed by value. For pointers consider to use `MakeOptionalRef`
// and for other kinds of data structures that are copied by reference make sure the setter creates the copy.
//
//go:inline
func MakeOptional[S, A any](get O.Kleisli[S, A], set func(S, A) S) Optional[S, A] {
	return common.MakeOptional(get, set)
}

//go:inline
func MakeOptionalCurried[S, A any](get O.Kleisli[S, A], set func(A) func(S) S) Optional[S, A] {
	return common.MakeOptionalCurried(get, set)
}

//go:inline
func MakeOptionalWithName[S, A any](get O.Kleisli[S, A], set func(S, A) S, name string) Optional[S, A] {
	return common.MakeOptionalWithName(get, set, name)
}

func MakeOptionalCurriedWithName[S, A any](get O.Kleisli[S, A], set func(A) func(S) S, name string) Optional[S, A] {
	return common.MakeOptionalCurriedWithName(get, set, name)
}

// MakeOptionalRef creates an Optional based on a getter and a setter function. The setter passed in does not have to create a shallow
// copy, the implementation wraps the setter into one that copies the pointer before modifying it
//
//go:inline
func MakeOptionalRef[S, A any](get O.Kleisli[*S, A], set func(*S, A) *S) Optional[*S, A] {
	return common.MakeOptionalRef(get, set)
}

//go:inline
func MakeOptionalRefWithName[S, A any](get O.Kleisli[*S, A], set func(*S, A) *S, name string) Optional[*S, A] {
	return common.MakeOptionalRefWithName(get, set, name)
}

//go:inline
func MakeOptionalRefCurriedWithName[S, A any](get O.Kleisli[*S, A], set func(A) func(*S) *S, name string) Optional[*S, A] {
	return common.MakeOptionalRefCurriedWithName(get, set, name)
}

// Id returns am optional implementing the identity operation
func Id[S any]() Optional[S, S] {
	return common.OptionalId[S]()
}

// Id returns am optional implementing the identity operation
func IdRef[S any]() Optional[*S, *S] {
	return common.OptionalIdRef[S]()
}

// Compose combines two Optional and allows to narrow down the focus to a sub-Optional
func Compose[S, A, B any](ab Optional[A, B]) Operator[S, A, B] {
	return common.OptionalComposeOptional[S](ab)
}

// ComposeRef combines two Optional and allows to narrow down the focus to a sub-Optional
func ComposeRef[S, A, B any](ab Optional[A, B]) Operator[*S, A, B] {
	return common.OptionalComposeOptionalRef[S](ab)
}

// FromPredicate creates an optional from getter and setter functions.
//
// The focus is present if the value returned by the getter satisfies pred. Set is a no-op
// if the focus is absent or if the new value does not satisfy pred, so Set can never
// remove the focus and the Optional laws hold.
func FromPredicate[S, A any](pred func(A) bool) func(func(S) A, func(S, A) S) Optional[S, A] {
	return common.OptionalFromPredicate[S](pred)
}

// FromPredicateRef is the pointer variant of FromPredicate. The setter operates on a
// shallow copy of the source.
func FromPredicateRef[S, A any](pred func(A) bool) func(func(*S) A, func(*S, A) *S) Optional[*S, A] {
	return common.OptionalFromPredicateRef[S](pred)
}

// IMap implements a bidirectional mapping of the transform
func IMap[S, A, B any](ab func(A) B, ba func(B) A) Operator[S, A, B] {
	return common.OptionalIMap[S](ab, ba)
}

func ModifyOption[S, A any](f func(A) A) func(Optional[S, A]) O.Kleisli[S, S] {
	return common.OptionalModifyOption[S](f)
}

func SetOption[S, A any](a A) func(Optional[S, A]) O.Kleisli[S, S] {
	return common.OptionalSetOption[S](a)
}

// IChain implements a bidirectional mapping of the transform if the transform can produce optionals (e.g. in case of type mappings)
func IChain[S, A, B any](ab O.Kleisli[A, B], ba O.Kleisli[B, A]) Operator[S, A, B] {
	return common.OptionalIChain[S](ab, ba)
}

// IChainAny implements a bidirectional mapping to and from any
func IChainAny[S, A any]() Operator[S, any, A] {
	return common.OptionalIChainAny[S, A]()
}

// ComposeIso composes an Optional[S, A] with an Iso[A, B] to produce an Optional[S, B].
//
// Type Parameters:
//   - S: The source type
//   - A: The focus type of the Optional
//   - B: The focus type of the resulting Optional
//
// Parameters:
//   - ab: Iso[A, B] applied to the focus of the optional
//
// Returns:
//   - Operator[S, A, B]: Transforms an Optional[S, A] into an Optional[S, B]
func ComposeIso[S, A, B any](ab common.Iso[A, B]) Operator[S, A, B] {
	return common.OptionalComposeIso[S](ab)
}

// Modify applies f to the focus of the optional, if present.
//
// If GetOption returns None, the source is returned unchanged.
//
// Type Parameters:
//   - S: The source type
//   - A: The focus type
//
// Parameters:
//   - f: The transformation of the focus
//
// Returns:
//   - func(Optional[S, A]) Endomorphism[S]: Applies f through an optional
//
// See Also:
//   - ModifyOption: Returns None instead of the unchanged source
func Modify[S, A any](f func(A) A) func(Optional[S, A]) Endomorphism[S] {
	return common.OptionalModify[S](f)
}

// Set sets the focus of the optional to a, if present.
//
// This is the same as o.Set(a); it exists for pipeline composition.
//
// Type Parameters:
//   - S: The source type
//   - A: The focus type
//
// Parameters:
//   - a: The new value of the focus
//
// Returns:
//   - func(Optional[S, A]) Endomorphism[S]: Sets a through an optional
//
// See Also:
//   - SetOption: Returns None instead of the unchanged source
func Set[S, A any](a A) func(Optional[S, A]) Endomorphism[S] {
	return common.OptionalSet[S](a)
}
