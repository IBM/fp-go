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

package readerresult

import "github.com/IBM/fp-go/v2/idiomatic/result"

// Bracket makes sure that a resource is cleaned up in the event of an error. The release action is called regardless of
// whether the body action returns and error or not.
func Bracket[
	R, A, B, ANY any](

	acquire Lazy[ReaderResult[R, A]],
	use Kleisli[R, A, B],
	release func(A, B, error) ReaderResult[R, ANY],
) ReaderResult[R, B] {
	// direct closure: the result.Chain/ChainTo form allocates per call
	return func(r R) (B, error) {
		// acquire the resource
		a, aerr := acquire()(r)
		if aerr != nil {
			return result.Left[B](aerr)
		}
		b, berr := use(a)(r)
		_, xerr := release(a, b, berr)(r)
		// the error of use takes precedence over the error of release
		if berr != nil {
			return result.Left[B](berr)
		}
		if xerr != nil {
			return result.Left[B](xerr)
		}
		return result.Of(b)
	}
}

// WithResource acquires a resource with onCreate, passes it to the given Kleisli arrow and
// releases it with onRelease, regardless of whether the arrow succeeds or fails.
func WithResource[B, R, A, ANY any](
	onCreate Lazy[ReaderResult[R, A]],
	onRelease Kleisli[R, A, ANY],
) Kleisli[R, Kleisli[R, A, B], B] {
	// direct closure: the F.Bind13of3(Bracket) form allocates per call
	return func(k Kleisli[R, A, B]) ReaderResult[R, B] {
		return func(r R) (B, error) {
			a, aerr := onCreate()(r)
			if aerr != nil {
				return result.Left[B](aerr)
			}
			b, berr := k(a)(r)
			_, xerr := onRelease(a)(r)
			if berr != nil {
				return result.Left[B](berr)
			}
			if xerr != nil {
				return result.Left[B](xerr)
			}
			return result.Of(b)
		}
	}
}
