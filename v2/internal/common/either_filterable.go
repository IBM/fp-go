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

import "github.com/IBM/fp-go/v2/pair"

// The filterable primitives below read the fields of Either directly, like the
// primitives in either_core.go. They are the implementations behind
// either.Partition, either.Filter, either.FilterMap and either.PartitionMap.
// Going through IsLeft/Unwrap copies both sides on every call.

// EitherPartition splits an Either into a pair by the predicate p. A Left goes to
// both sides, a Right that fails p goes left, a Right that passes p goes right.
func EitherPartition[E, A any](p func(A) bool, empty E) func(Either[E, A]) pair.Pair[Either[E, A], Either[E, A]] {
	l := EitherLeft[A](empty)
	return func(e Either[E, A]) pair.Pair[Either[E, A], Either[E, A]] {
		if e.l {
			return pair.Of(e)
		}
		if p(e.a) {
			return pair.MakePair(l, e)
		}
		return pair.MakePair(e, l)
	}
}

// EitherFilter keeps a Right that passes p, turns a Right that fails p into
// Left(empty), and passes a Left through unchanged.
func EitherFilter[E, A any](p func(A) bool, empty E) func(Either[E, A]) Either[E, A] {
	l := EitherLeft[A](empty)
	return func(e Either[E, A]) Either[E, A] {
		if e.l || p(e.a) {
			return e
		}
		return l
	}
}

// EitherFilterMap maps a Right with f, turns None into Left(empty), and passes a
// Left through unchanged.
func EitherFilterMap[E, A, B any](f func(A) Option[B], empty E) func(Either[E, A]) Either[E, B] {
	l := EitherLeft[B](empty)
	return func(e Either[E, A]) Either[E, B] {
		if e.l {
			return EitherLeft[B](e.e)
		}
		if b, ok := OptionUnwrap(f(e.a)); ok {
			return EitherRight[E](b)
		}
		return l
	}
}

// EitherPartitionMap maps a Right with f and puts a Left result on the left side
// and a Right result on the right side of the pair. The other side is
// Left(empty). A Left input goes to both sides.
func EitherPartitionMap[E, A, B, C any](f func(A) Either[B, C], empty E) func(Either[E, A]) pair.Pair[Either[E, B], Either[E, C]] {
	return func(e Either[E, A]) pair.Pair[Either[E, B], Either[E, C]] {
		if e.l {
			return pair.MakePair(EitherLeft[B](e.e), EitherLeft[C](e.e))
		}
		res := f(e.a)
		if res.l {
			return pair.MakePair(EitherRight[E](res.e), EitherLeft[C](empty))
		}
		return pair.MakePair(EitherLeft[B](empty), EitherRight[E](res.a))
	}
}
