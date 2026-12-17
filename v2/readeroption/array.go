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

package readeroption

import (
	F "github.com/IBM/fp-go/v2/function"
	O "github.com/IBM/fp-go/v2/option"
)

// TraverseArray transforms an array by applying a function that returns a ReaderOption to each element.
// If any element results in None, the entire result is None.
// Otherwise, returns Some containing an array of all the unwrapped values.
//
// This is useful for performing a sequence of operations that may fail on each element of an array,
// where you want all operations to succeed or the entire computation to fail.
//
// Example:
//
//	type DB struct { ... }
//
//	findUser := func(id int) readeroption.ReaderOption[DB, User] { ... }
//
//	userIDs := []int{1, 2, 3}
//	result := F.Pipe1(
//	    readeroption.Of[DB](userIDs),
//	    readeroption.Chain(readeroption.TraverseArray[DB](findUser)),
//	)
//	// result will be Some([]User) if all users are found, None otherwise
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArray[E, A, B any](f Kleisli[E, A, B]) Kleisli[E, []A, []B] {
	return func(as []A) ReaderOption[E, []B] {
		return sequenceArray(traverseBuild(as, f))
	}
}

// TraverseArrayWithIndex is like TraverseArray but the function also receives the index of each element.
//
// Example:
//
//	type DB struct { ... }
//
//	processWithIndex := func(idx int, value string) readeroption.ReaderOption[DB, Result] {
//	    // Use idx in processing
//	    return readeroption.Asks(func(db DB) option.Option[Result] { ... })
//	}
//
//	values := []string{"a", "b", "c"}
//	result := readeroption.TraverseArrayWithIndex[DB](processWithIndex)(values)
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArrayWithIndex[E, A, B any](f func(int, A) ReaderOption[E, B]) func([]A) ReaderOption[E, []B] {
	return func(as []A) ReaderOption[E, []B] {
		return sequenceArray(traverseBuildWithIndex(as, f))
	}
}

// SequenceArray converts an array of ReaderOption values into a ReaderOption of an array.
// If any element is None, the entire result is None.
// Otherwise, returns Some containing an array of all the unwrapped values.
//
// This is useful when you have multiple independent ReaderOption computations and want to
// combine their results into a single array.
//
// Example:
//
//	type Config struct { ... }
//
//	user1 := readeroption.Of[Config](User{ID: 1, Name: "Alice"})
//	user2 := readeroption.Of[Config](User{ID: 2, Name: "Bob"})
//	user3 := readeroption.None[Config, User]()
//
//	result := readeroption.SequenceArray([]readeroption.ReaderOption[Config, User]{
//	    user1, user2, user3,
//	})
//	// result(config) will be option.None[[]User]() because user3 is None
//
//	result2 := readeroption.SequenceArray([]readeroption.ReaderOption[Config, User]{
//	    user1, user2,
//	})
//	// result2(config) will be option.Some([]User{{ID: 1, Name: "Alice"}, {ID: 2, Name: "Bob"}})
//
// For an empty input array the resulting array is nil, the canonical empty array.
func SequenceArray[E, A any](ma []ReaderOption[E, A]) ReaderOption[E, []A] {
	return sequenceArray(traverseBuild(ma, F.Identity[ReaderOption[E, A]]))
}

// traverseBuild applies f to every element when the traversal is built, like
// the Ap fold it replaces; nil for an empty input.
func traverseBuild[E, A, B any](as []A, f Kleisli[E, A, B]) []ReaderOption[E, B] {
	if len(as) == 0 {
		return nil
	}
	fs := make([]ReaderOption[E, B], len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return fs
}

func traverseBuildWithIndex[E, A, B any](as []A, f func(int, A) ReaderOption[E, B]) []ReaderOption[E, B] {
	if len(as) == 0 {
		return nil
	}
	fs := make([]ReaderOption[E, B], len(as))
	for i, a := range as {
		fs[i] = f(i, a)
	}
	return fs
}

// sequenceArray applies every reader from left to right to the environment,
// also after a None, like the Ap fold it replaces; None if any of them is None.
// fused: the Ap fold costs a Map and an Ap closure and append growth per element
func sequenceArray[E, B any](fs []ReaderOption[E, B]) ReaderOption[E, []B] {
	return func(e E) Option[[]B] {
		if len(fs) == 0 {
			return O.Some[[]B](nil)
		}
		out := make([]B, len(fs))
		none := false
		for i, f := range fs {
			b, ok := O.Unwrap(f(e))
			if !ok {
				none = true
				continue
			}
			out[i] = b
		}
		if none {
			return O.None[[]B]()
		}
		return O.Some(out)
	}
}
