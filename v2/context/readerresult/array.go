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

import (
	"context"

	"github.com/IBM/fp-go/v2/readereither"
	"github.com/IBM/fp-go/v2/result"
)

// TraverseArray transforms an array
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArray[A, B any](f Kleisli[A, B]) Kleisli[[]A, []B] {
	return func(as []A) ReaderResult[[]B] {
		return sequenceArrayWithContext(traverseBuild(as, f))
	}
}

// traverseBuild applies f to every element when the traversal is built.
// It returns nil for an empty input.
func traverseBuild[A, B any](as []A, f Kleisli[A, B]) []ReaderResult[B] {
	if len(as) == 0 {
		return nil
	}
	fs := make([]ReaderResult[B], len(as))
	for i, a := range as {
		fs[i] = f(a)
	}
	return fs
}

// sequenceArrayWithContext runs every element reader in order, each preceded by
// the WithContext cancellation check, into one pre-sized result slice. The
// leftmost Left wins; an empty input yields Right(nil).
func sequenceArrayWithContext[B any](fs []ReaderResult[B]) ReaderResult[[]B] {
	// fused: readereither.TraverseArray(WithContextK(f)) without one WithContext wrapper closure per element
	return func(ctx context.Context) Result[[]B] {
		if len(fs) == 0 {
			return result.Of[[]B](nil)
		}
		out := make([]B, len(fs))
		left := false
		var err error
		for i, fb := range fs {
			if ctx.Err() != nil {
				if !left {
					left, err = true, context.Cause(ctx)
				}
				continue
			}
			eb := fb(ctx)
			b, e := result.Unwrap(eb)
			if result.IsLeft(eb) {
				if !left {
					left, err = true, e
				}
				continue
			}
			out[i] = b
		}
		if left {
			return result.Left[[]B](err)
		}
		return result.Of(out)
	}
}

// TraverseArrayWithIndex transforms an array
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArrayWithIndex[A, B any](f func(int, A) ReaderResult[B]) Kleisli[[]A, []B] {
	return readereither.TraverseArrayWithIndex(f)
}

// SequenceArray converts a homogeneous sequence of either into an either of sequence
//
// For an empty input array the resulting array is nil, the canonical empty array.
func SequenceArray[A any](ma []ReaderResult[A]) ReaderResult[[]A] {
	return readereither.SequenceArray(ma)
}
