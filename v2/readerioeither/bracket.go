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

package readerioeither

import (
	"github.com/IBM/fp-go/v2/either"
)

// Bracket makes sure that a resource is cleaned up in the event of an error. The release action is called regardless of
// whether the body action returns and error or not.
//
//go:inline
func Bracket[
	R, E, A, B, ANY any](

	acquire ReaderIOEither[R, E, A],
	use func(A) ReaderIOEither[R, E, B],
	release func(A, either.Either[E, B]) ReaderIOEither[R, E, ANY],
) ReaderIOEither[R, E, B] {
	// fused: bracket.MonadBracket nests three MonadChain closures and a constant closure per run;
	// acquire is applied to the environment eagerly, use and release inside the IO
	return func(r R) IOEither[E, B] {
		acq := acquire(r)
		return func() Either[E, B] {
			ea := acq()
			a, e := either.Unwrap(ea)
			if either.IsLeft(ea) {
				return either.Left[B](e)
			}
			eb := use(a)(r)()
			rel := release(a, eb)(r)()
			_, re := either.Unwrap(rel)
			if either.IsLeft(rel) {
				return either.Left[B](re)
			}
			return eb
		}
	}
}
