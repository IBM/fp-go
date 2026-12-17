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

package common

type (
	// Either defines a data structure that logically holds either an E or an A. The flag discriminates the cases
	Either[E, A any] struct {
		a A
		e E
		l bool
	}
)

// EitherIsLeft tests if the Either is a Left value.
// Rather use [EitherMonadFold] if you need to access the values.
// Inverse is [EitherIsRight].
//
// Example:
//
//	either.EitherIsLeft(either.Left[int](errors.New("err"))) // true
//	either.EitherIsLeft(either.Right[error](42)) // false
//
//go:inline
func EitherIsLeft[E, A any](val Either[E, A]) bool {
	return val.l
}

// EitherIsRight tests if the Either is a Right value.
// Rather use [EitherMonadFold] if you need to access the values.
// Inverse is [EitherIsLeft].
//
// Example:
//
//	either.EitherIsRight(either.Right[error](42)) // true
//	either.EitherIsRight(either.Left[int](errors.New("err"))) // false
//
//go:inline
func EitherIsRight[E, A any](val Either[E, A]) bool {
	return !val.l
}

// EitherLeft creates a new Either representing a EitherLeft (error/failure) value.
// By convention, EitherLeft represents the error case.
//
// Example:
//
//	result := either.EitherLeft[int](errors.New("something went wrong"))
//
//go:inline
func EitherLeft[A, E any](value E) Either[E, A] {
	return Either[E, A]{l: true, e: value}
}

// EitherRight creates a new Either representing a EitherRight (success) value.
// By convention, EitherRight represents the success case.
//
// Example:
//
//	result := either.EitherRight[error](42)
//
//go:inline
func EitherRight[E, A any](value A) Either[E, A] {
	return Either[E, A]{a: value}
}

// EitherMonadFold extracts the value from an Either by providing handlers for both cases.
// This is the fundamental pattern matching operation for Either.
//
// Example:
//
//	result := either.EitherMonadFold(
//	    either.Right[error](42),
//	    func(err error) string { return "Error: " + err.Error() },
//	    func(n int) string { return fmt.Sprintf("Value: %d", n) },
//	) // "Value: 42"
//
//go:inline
func EitherMonadFold[E, A, B any](ma Either[E, A], onLeft func(e E) B, onRight func(a A) B) B {
	if !ma.l {
		return onRight(ma.a)
	}
	return onLeft(ma.e)
}

// EitherUnwrap converts an Either into the idiomatic Go tuple (value, error).
// For Right values, returns (value, zero-error).
// For Left values, returns (zero-value, error).
//
// Example:
//
//	val, err := either.EitherUnwrap(either.Right[error](42)) // 42, nil
//	val, err := either.EitherUnwrap(either.Left[int](errors.New("fail"))) // 0, error
//
//go:inline
func EitherUnwrap[E, A any](ma Either[E, A]) (A, E) {
	return ma.a, ma.e
}

// The primitives below read the fields of [Either] directly. They are the
// direct implementations behind either.MonadMap, either.MonadChain and so on.
// Accessing the fields here (instead of through IsLeft/Unwrap in package
// either) keeps their inline cost low enough that they inline into their
// callers, which in turn lets closures passed to them stay on the stack.
// Do not rewrite them point-free: every layer of indirection allocates.

// EitherMonadMap applies f to the Right value.
func EitherMonadMap[E, A, B any](fa Either[E, A], f func(A) B) Either[E, B] {
	if fa.l {
		return Either[E, B]{l: true, e: fa.e}
	}
	return Either[E, B]{a: f(fa.a)}
}

// EitherMonadMapTo replaces the Right value with b.
func EitherMonadMapTo[E, A, B any](fa Either[E, A], b B) Either[E, B] {
	if fa.l {
		return Either[E, B]{l: true, e: fa.e}
	}
	return Either[E, B]{a: b}
}

// EitherMonadBiMap applies f to the Left value or g to the Right value.
func EitherMonadBiMap[E1, E2, A, B any](fa Either[E1, A], f func(E1) E2, g func(A) B) Either[E2, B] {
	if fa.l {
		return Either[E2, B]{l: true, e: f(fa.e)}
	}
	return Either[E2, B]{a: g(fa.a)}
}

// EitherMonadMapLeft applies f to the Left value.
func EitherMonadMapLeft[E1, A, E2 any](fa Either[E1, A], f func(E1) E2) Either[E2, A] {
	if fa.l {
		return Either[E2, A]{l: true, e: f(fa.e)}
	}
	return Either[E2, A]{a: fa.a}
}

// EitherMonadChain applies f to the Right value.
func EitherMonadChain[E, A, B any](fa Either[E, A], f func(A) Either[E, B]) Either[E, B] {
	if fa.l {
		return Either[E, B]{l: true, e: fa.e}
	}
	return f(fa.a)
}

// EitherMonadChainLeft applies f to the Left value.
func EitherMonadChainLeft[EA, EB, A any](fa Either[EA, A], f func(EA) Either[EB, A]) Either[EB, A] {
	if fa.l {
		return f(fa.e)
	}
	return Either[EB, A]{a: fa.a}
}

// EitherMonadChainFirst runs f on the Right value and keeps the original value
// unless f fails.
func EitherMonadChainFirst[E, A, B any](ma Either[E, A], f func(A) Either[E, B]) Either[E, A] {
	if ma.l {
		return ma
	}
	if fb := f(ma.a); fb.l {
		return Either[E, A]{l: true, e: fb.e}
	}
	return ma
}

// EitherMonadAp applies the function in fab to the value in fa. The Left of
// fab wins over the Left of fa.
func EitherMonadAp[B, E, A any](fab Either[E, func(A) B], fa Either[E, A]) Either[E, B] {
	if fab.l {
		return Either[E, B]{l: true, e: fab.e}
	}
	if fa.l {
		return Either[E, B]{l: true, e: fa.e}
	}
	return Either[E, B]{a: fab.a(fa.a)}
}

// EitherFlatten removes one level of nesting.
func EitherFlatten[E, A any](mma Either[E, Either[E, A]]) Either[E, A] {
	if mma.l {
		return Either[E, A]{l: true, e: mma.e}
	}
	return mma.a
}

// EitherSwap exchanges the Left and Right channels.
func EitherSwap[E, A any](val Either[E, A]) Either[A, E] {
	if val.l {
		return Either[A, E]{a: val.e}
	}
	return Either[A, E]{l: true, e: val.a}
}

// EitherGetOrElse returns the Right value or onLeft applied to the Left value.
func EitherGetOrElse[E, A any](ma Either[E, A], onLeft func(E) A) A {
	if ma.l {
		return onLeft(ma.e)
	}
	return ma.a
}

// EitherMonadAlt returns fa if it is a Right, otherwise the result of that.
func EitherMonadAlt[E1, E2, A any](fa Either[E1, A], that func() Either[E2, A]) Either[E2, A] {
	if fa.l {
		return that()
	}
	return Either[E2, A]{a: fa.a}
}

// EitherMonadSequence2 applies f to two Right values, short-circuiting on the
// first Left.
func EitherMonadSequence2[E, T1, T2, R any](e1 Either[E, T1], e2 Either[E, T2], f func(T1, T2) Either[E, R]) Either[E, R] {
	if e1.l {
		return Either[E, R]{l: true, e: e1.e}
	}
	if e2.l {
		return Either[E, R]{l: true, e: e2.e}
	}
	return f(e1.a, e2.a)
}

// EitherMonadSequence3 applies f to three Right values, short-circuiting on
// the first Left.
func EitherMonadSequence3[E, T1, T2, T3, R any](e1 Either[E, T1], e2 Either[E, T2], e3 Either[E, T3], f func(T1, T2, T3) Either[E, R]) Either[E, R] {
	if e1.l {
		return Either[E, R]{l: true, e: e1.e}
	}
	if e2.l {
		return Either[E, R]{l: true, e: e2.e}
	}
	if e3.l {
		return Either[E, R]{l: true, e: e3.e}
	}
	return f(e1.a, e2.a, e3.a)
}

// EitherMonadFlap applies the function in fab to a.
func EitherMonadFlap[E, B, A any](fab Either[E, func(A) B], a A) Either[E, B] {
	if fab.l {
		return Either[E, B]{l: true, e: fab.e}
	}
	return Either[E, B]{a: fab.a(a)}
}
