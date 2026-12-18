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

package readeriooption

import (
	"github.com/IBM/fp-go/v2/internal/parallel"
	O "github.com/IBM/fp-go/v2/option"
)

// TraverseArray transforms an array by applying a function that returns a ReaderIOOption to each element.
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
//	findUser := func(id int) readeroption.ReaderIOOption[DB, User] { ... }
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
	return func(as []A) ReaderIOOption[E, []B] {
		return sequenceArray(traverseBuild(as, f))
	}
}

// TraverseArrayWithIndex is like TraverseArray but the function also receives the index of each element.
//
// Example:
//
//	type DB struct { ... }
//
//	processWithIndex := func(idx int, value string) readeroption.ReaderIOOption[DB, Result] {
//	    // Use idx in processing
//	    return readeroption.Asks(func(db DB) option.Option[Result] { ... })
//	}
//
//	values := []string{"a", "b", "c"}
//	result := readeroption.TraverseArrayWithIndex[DB](processWithIndex)(values)
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArrayWithIndex[E, A, B any](f func(int, A) ReaderIOOption[E, B]) func([]A) ReaderIOOption[E, []B] {
	return func(as []A) ReaderIOOption[E, []B] {
		return sequenceArray(traverseBuildWithIndex(as, f))
	}
}

// traverseBuild applies f to every element when the traversal is built, like
// the Ap fold it replaces; nil for an empty input.
func traverseBuild[R, A, B any](as []A, f Kleisli[R, A, B]) []ReaderIOOption[R, B] {
	if len(as) == 0 {
		return nil
	}
	fs := make([]ReaderIOOption[R, B], len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return fs
}

func traverseBuildWithIndex[R, A, B any](as []A, f func(int, A) ReaderIOOption[R, B]) []ReaderIOOption[R, B] {
	if len(as) == 0 {
		return nil
	}
	fs := make([]ReaderIOOption[R, B], len(as))
	for i, a := range as {
		fs[i] = f(i, a)
	}
	return fs
}

// sequenceArray applies every element reader to the environment when the
// environment is supplied (in input order, like the Ap fold) and runs the
// resulting IOs on their own goroutines when the IO runs; any None yields None,
// but all elements run; an empty input yields Some(nil).
// fused: the Ap fold costs a Map and an Ap closure and a goroutine slot per element
func sequenceArray[R, B any](fs []ReaderIOOption[R, B]) ReaderIOOption[R, []B] {
	return func(r R) IOOption[[]B] {
		if len(fs) == 0 {
			return emptyArray[B]
		}
		ios := make([]IOOption[B], len(fs))
		for i, f := range fs {
			ios[i] = f(r)
		}
		return func() Option[[]B] {
			return parallel.SequenceOption(ios)
		}
	}
}

func emptyArray[B any]() Option[[]B] {
	return O.Some[[]B](nil)
}
