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

package ioeither

import (
	"github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/internal/parallel"
)

// MonadApFirst combines two effectful actions, keeping only the result of the first.
func MonadApFirst[A, E, B any](first IOEither[E, A], second IOEither[E, B]) IOEither[E, A] {
	// fused: apply.MonadApFirst builds a Map and a curried closure per run;
	// same as MonadAp(MonadMap(first, ...), second): first runs on the calling
	// goroutine, second on a new one, the Left of first wins
	return func() Either[E, A] {
		ea, eb := parallel.Run(first, second)
		return apFirst(ea, eb)
	}
}

// apFirst keeps a, unless a or b is a Left (the one of a wins).
func apFirst[E, A, B any](ea Either[E, A], eb Either[E, B]) Either[E, A] {
	_, e := either.Unwrap(eb)
	if either.IsRight(ea) && either.IsLeft(eb) {
		return either.Left[A](e)
	}
	return ea
}

// ApFirst combines two effectful actions, keeping only the result of the first.
func ApFirst[A, E, B any](second IOEither[E, B]) Operator[E, A, A] {
	return func(first IOEither[E, A]) IOEither[E, A] {
		return MonadApFirst(first, second)
	}
}

// MonadApSecond combines two effectful actions, keeping only the result of the second.
func MonadApSecond[A, E, B any](first IOEither[E, A], second IOEither[E, B]) IOEither[E, B] {
	// fused: see MonadApFirst
	return func() Either[E, B] {
		ea, eb := parallel.Run(first, second)
		return apSecond(ea, eb)
	}
}

// apSecond keeps b, unless a or b is a Left (the one of a wins).
func apSecond[E, A, B any](ea Either[E, A], eb Either[E, B]) Either[E, B] {
	_, e := either.Unwrap(ea)
	if either.IsLeft(ea) {
		return either.Left[B](e)
	}
	return eb
}

// ApSecond combines two effectful actions, keeping only the result of the second.
func ApSecond[A, E, B any](second IOEither[E, B]) Operator[E, A, B] {
	return func(first IOEither[E, A]) IOEither[E, B] {
		return MonadApSecond(first, second)
	}
}
