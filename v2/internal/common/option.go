// Copyright (c) 2025 IBM Corp.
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

package common

import (
	F "github.com/IBM/fp-go/v2/function"
)

// The Option operations below are the ones shared between the option package and the
// other packages built on internal/common (optics, either, context, logging). All
// further Option operations live in the option package and are derived from these.

// OptionFromPredicate returns a function that creates an Option based on a predicate.
// The returned function will wrap a value in Some if the predicate is satisfied, otherwise None.
//
// Example:
//
//	isPositive := OptionFromPredicate(N.MoreThan(0))
//	result := isPositive(5)  // OptionSome(5)
//	result := isPositive(-1) // None
func OptionFromPredicate[A any](pred Predicate[A]) OptionKleisli[A, A] {
	return func(a A) Option[A] {
		return OptionWrap(a, pred(a))
	}
}

// OptionMap returns a function that applies a transformation to the value inside an Option.
// If the Option is None, returns None.
//
// Example:
//
//	double := OptionMap(N.Mul(2))
//	result := double(OptionSome(5)) // OptionSome(10)
//	result := double(OptionNone[int]()) // None
//
//go:inline
func OptionMap[A, B any](f func(a A) B) OptionOperator[A, B] {
	return OptionChain(F.Flow2(f, OptionSome[B]))
}

// OptionFold provides a way to handle both Some and None cases of an Option.
// Returns a function that applies onNone if the Option is None, or onSome if it is Some.
//
// Example:
//
//	handler := OptionFold(
//	    func() string { return "no value" },
//	    func(x int) string { return fmt.Sprintf("value: %d", x) },
//	)
//	result := handler(OptionSome(42))    // "value: 42"
//	result := handler(OptionNone[int]()) // "no value"
//
//go:inline
func OptionFold[A, B any](onNone func() B, onSome func(a A) B) func(Option[A]) B {
	return F.Bind23of3(OptionMonadFold[A, B])(onNone, onSome)
}

// OptionGetOrElse returns a function that extracts the value from an Option or returns a default.
//
// Example:
//
//	getOrZero := OptionGetOrElse(lazy.Of(0))
//	result := getOrZero(OptionSome(42)) // 42
//	result := getOrZero(OptionNone[int]()) // 0
//
//go:inline
func OptionGetOrElse[A any](onNone func() A) func(Option[A]) A {
	return OptionFold(onNone, F.Identity[A])
}

// OptionChain returns a function that applies an Option-returning function to an Option value.
// This is the curried form of the monadic bind operation.
//
// Example:
//
//	validate := OptionChain(F.Flow2(Predicate(N.MoreThan(0)), Map(N.Mul(2))))
//	result := validate(OptionSome(5)) // OptionSome(10)
//
//go:inline
func OptionChain[A, B any](f OptionKleisli[A, B]) OptionOperator[A, B] {
	return OptionFold(OptionNone[B], f)
}

func optionToType[T any](a any) (T, bool) {
	b, ok := a.(T)
	return b, ok
}

// OptionInstanceOf attempts to convert a value of type any to a specific type T using type assertion.
// Returns Some(value) if the type assertion succeeds, None if it fails.
//
// Example:
//
//	var x any = 42
//	result := OptionInstanceOf[int](x) // Some(42)
//
//	var y any = "hello"
//	result := OptionInstanceOf[int](y) // None (wrong type)
func OptionInstanceOf[T any](src any) Option[T] {
	return OptionWrap(optionToType[T](src))
}

// OptionToAny converts a value of any type to Option[any].
// This always succeeds and returns Some containing the value as any.
//
// Example:
//
//	result := OptionToAny(42) // Some(any(42))
//	result := OptionToAny("hello") // Some(any("hello"))
func OptionToAny[T any](src T) Option[any] {
	return OptionSome[any](src)
}
