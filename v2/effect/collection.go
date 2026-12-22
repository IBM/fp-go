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

package effect

import (
	thunk "github.com/IBM/fp-go/v2/context/readerioresult"
	"github.com/IBM/fp-go/v2/function"
)

// SequenceArray turns an array of effects into an effect of an array.
//
// The effects run in parallel, like TraverseArray, and the results are in the order of
// the input. If an effect fails, the effects that are still running are cancelled and
// the result fails with that error. For an empty input array the resulting array is nil.
//
// Type Parameters:
//   - C: The dependencies required by the effects
//   - A: The type of the values produced by the effects
//
// Parameters:
//   - ma: The effects to run
//
// Returns:
//   - Effect[C, []A]: An effect that produces the values of all effects
//
// See Also:
//   - SequenceArraySeq: Runs the effects one after the other
//   - TraverseArray: Maps and sequences in one step
func SequenceArray[C, A any](ma []Effect[C, A]) Effect[C, []A] {
	return TraverseArray(function.Identity[Effect[C, A]])(ma)
}

// SequenceArraySeq turns an array of effects into an effect of an array, running the
// effects one after the other. The result fails with the first error, but a failure does
// not stop the sequence: all effects run, in the order of the input.
//
// This differs from Effect.forEach in effect-ts, which stops at the first failure. See
// "Traversal" in the package documentation.
//
// Type Parameters:
//   - C: The dependencies required by the effects
//   - A: The type of the values produced by the effects
//
// Parameters:
//   - ma: The effects to run
//
// Returns:
//   - Effect[C, []A]: An effect that produces the values of all effects
//
// See Also:
//   - SequenceArray: Runs the effects in parallel
func SequenceArraySeq[C, A any](ma []Effect[C, A]) Effect[C, []A] {
	return TraverseArraySeq(function.Identity[Effect[C, A]])(ma)
}

// TraverseRecord applies an effectful function to each value of a map and collects the
// results into a new map with the same keys.
//
// The effects run in parallel. If an effect fails, the effects that are still running
// are cancelled and the traversal fails with that error.
//
// Type Parameters:
//   - K: The type of the keys
//   - C: The dependencies required by the effects
//   - A: The type of the input values
//   - B: The type of the output values
//
// Parameters:
//   - f: The function applied to each value
//
// Returns:
//   - Kleisli[C, map[K]A, map[K]B]: A function from the input map to an effect of the results
//
// See Also:
//   - TraverseRecordSeq: Runs the effects one after the other
//   - SequenceRecord: Sequences a map of effects
func TraverseRecord[K comparable, C, A, B any](f Kleisli[C, A, B]) Kleisli[C, map[K]A, map[K]B] {
	return liftTraverse[C](thunk.TraverseRecordPar[K, A, B])(f)
}

// TraverseRecordSeq applies an effectful function to each value of a map, one after the
// other, and collects the results into a new map with the same keys. The traversal fails
// with the first error, but a failure does not stop it: the effects of all values run.
//
// This differs from Effect.forEach in effect-ts, which stops at the first failure. See
// "Traversal" in the package documentation.
//
// Type Parameters:
//   - K: The type of the keys
//   - C: The dependencies required by the effects
//   - A: The type of the input values
//   - B: The type of the output values
//
// Parameters:
//   - f: The function applied to each value
//
// Returns:
//   - Kleisli[C, map[K]A, map[K]B]: A function from the input map to an effect of the results
//
// See Also:
//   - TraverseRecord: Runs the effects in parallel
func TraverseRecordSeq[K comparable, C, A, B any](f Kleisli[C, A, B]) Kleisli[C, map[K]A, map[K]B] {
	return liftTraverse[C](thunk.TraverseRecordSeq[K, A, B])(f)
}

// SequenceRecord turns a map of effects into an effect of a map with the same keys.
//
// The effects run in parallel. If an effect fails, the effects that are still running
// are cancelled and the result fails with that error.
//
// Type Parameters:
//   - K: The type of the keys
//   - C: The dependencies required by the effects
//   - A: The type of the values produced by the effects
//
// Parameters:
//   - ma: The effects to run
//
// Returns:
//   - Effect[C, map[K]A]: An effect that produces the values of all effects
//
// See Also:
//   - SequenceRecordSeq: Runs the effects one after the other
//   - TraverseRecord: Maps and sequences in one step
func SequenceRecord[K comparable, C, A any](ma map[K]Effect[C, A]) Effect[C, map[K]A] {
	return TraverseRecord[K](function.Identity[Effect[C, A]])(ma)
}

// SequenceRecordSeq turns a map of effects into an effect of a map with the same keys,
// running the effects one after the other. The result fails with the first error, but a
// failure does not stop the sequence: all effects run.
//
// This differs from Effect.forEach in effect-ts, which stops at the first failure. See
// "Traversal" in the package documentation.
//
// Type Parameters:
//   - K: The type of the keys
//   - C: The dependencies required by the effects
//   - A: The type of the values produced by the effects
//
// Parameters:
//   - ma: The effects to run
//
// Returns:
//   - Effect[C, map[K]A]: An effect that produces the values of all effects
//
// See Also:
//   - SequenceRecord: Runs the effects in parallel
func SequenceRecordSeq[K comparable, C, A any](ma map[K]Effect[C, A]) Effect[C, map[K]A] {
	return TraverseRecordSeq[K](function.Identity[Effect[C, A]])(ma)
}
