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

package readerio

import (
	"github.com/IBM/fp-go/v2/internal/parallel"
)

// TraverseArray transforms each element of an array using a function that returns a ReaderIO,
// then collects the results into a single ReaderIO containing an array.
//
// All transformations are executed sequentially.
//
// Type parameters:
//   - R: The context type
//   - A: The input element type
//   - B: The output element type
//
// Parameters:
//   - f: A function that transforms each element into a ReaderIO
//
// Returns:
//
//	A function that takes an array and returns a ReaderIO of an array
//
// Example:
//
//	fetchUsers := TraverseArray(func(id int) ReaderIO[Config, User] {
//	    return fetchUser(id)
//	})
//	result := fetchUsers([]int{1, 2, 3})
//	// result(cfg)() returns [user1, user2, user3]
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArray[R, A, B any](f func(A) ReaderIO[R, B]) func([]A) ReaderIO[R, []B] {
	return func(as []A) ReaderIO[R, []B] {
		return sequenceArray(traverseBuild(as, f))
	}
}

// TraverseArrayWithIndex is like TraverseArray but the transformation function also receives the index.
//
// This is useful when the transformation depends on the element's position in the array.
//
// Type parameters:
//   - R: The context type
//   - A: The input element type
//   - B: The output element type
//
// Parameters:
//   - f: A function that transforms each element and its index into a ReaderIO
//
// Returns:
//
//	A function that takes an array and returns a ReaderIO of an array
//
// Example:
//
//	processWithIndex := TraverseArrayWithIndex(func(i int, val string) ReaderIO[Config, string] {
//	    return Of[Config](fmt.Sprintf("%d: %s", i, val))
//	})
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArrayWithIndex[R, A, B any](f func(int, A) ReaderIO[R, B]) func([]A) ReaderIO[R, []B] {
	return func(as []A) ReaderIO[R, []B] {
		return sequenceArray(traverseBuildWithIndex(as, f))
	}
}

// SequenceArray converts an array of ReaderIO into a ReaderIO of an array.
//
// This is useful when you have multiple independent computations and want to execute them all
// and collect their results.
//
// Type parameters:
//   - R: The context type
//   - A: The element type
//
// Parameters:
//   - ma: An array of ReaderIO computations
//
// Returns:
//
//	A ReaderIO that produces an array of results
//
// Example:
//
//	computations := []ReaderIO[Config, int]{
//	    fetchCount("users"),
//	    fetchCount("posts"),
//	    fetchCount("comments"),
//	}
//	result := SequenceArray(computations)
//	// result(cfg)() returns [userCount, postCount, commentCount]
//
// For an empty input array the resulting array is nil, the canonical empty array.
func SequenceArray[R, A any](ma []ReaderIO[R, A]) ReaderIO[R, []A] {
	// the Ap fold this replaces did not retain the input slice either
	return sequenceArray(traverseBuild(ma, identityReaderIO[R, A]))
}

func identityReaderIO[R, A any](ma ReaderIO[R, A]) ReaderIO[R, A] {
	return ma
}

// traverseBuild applies f to every element when the traversal is built, like
// the Ap fold it replaces; nil for an empty input.
func traverseBuild[R, A, B any](as []A, f func(A) ReaderIO[R, B]) []ReaderIO[R, B] {
	if len(as) == 0 {
		return nil
	}
	fs := make([]ReaderIO[R, B], len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return fs
}

func traverseBuildWithIndex[R, A, B any](as []A, f func(int, A) ReaderIO[R, B]) []ReaderIO[R, B] {
	if len(as) == 0 {
		return nil
	}
	fs := make([]ReaderIO[R, B], len(as))
	for i, a := range as {
		fs[i] = f(i, a)
	}
	return fs
}

// sequenceArray applies every element reader to the environment when the
// environment is supplied (in input order, like the Ap fold) and runs the
// resulting IOs on their own goroutines when the IO runs.
// fused: the Ap fold costs a Map and an Ap closure, a goroutine slot and append growth per element
func sequenceArray[R, B any](fs []ReaderIO[R, B]) ReaderIO[R, []B] {
	return func(r R) IO[[]B] {
		if len(fs) == 0 {
			return emptyArray[B]
		}
		ios := make([]IO[B], len(fs))
		for i, f := range fs {
			ios[i] = f(r)
		}
		return func() []B {
			return parallel.Sequence(ios)
		}
	}
}

func emptyArray[B any]() []B {
	return nil
}
