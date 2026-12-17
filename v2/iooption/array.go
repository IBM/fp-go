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

package iooption

import (
	"github.com/IBM/fp-go/v2/internal/parallel"
)

// TraverseArray transforms an array
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArray[A, B any](f Kleisli[A, B]) Kleisli[[]A, []B] {
	return func(tas []A) IOOption[[]B] {
		return sequenceArray(traverseBuild(tas, f))
	}
}

// TraverseArrayWithIndex transforms an array
//
// For an empty input array the resulting array is nil, the canonical empty array.
func TraverseArrayWithIndex[A, B any](f func(int, A) IOOption[B]) Kleisli[[]A, []B] {
	return func(tas []A) IOOption[[]B] {
		return sequenceArray(traverseBuildWithIndex(tas, f))
	}
}

// SequenceArray converts a homogeneous sequence of either into an either of sequence
//
// For an empty input array the resulting array is nil, the canonical empty array.
func SequenceArray[A any](ma []IOOption[A]) IOOption[[]A] {
	// the copy snapshots ma, like the traversal with the identity did
	var fs []IOOption[A]
	if len(ma) > 0 {
		fs = make([]IOOption[A], len(ma))
		copy(fs, ma)
	}
	return sequenceArray(fs)
}

// traverseBuild applies f to every element when the traversal is built.
func traverseBuild[A, B any](tas []A, f Kleisli[A, B]) []IOOption[B] {
	if len(tas) == 0 {
		return nil
	}
	fs := make([]IOOption[B], len(tas))
	for i, a := range tas {
		fs[i] = f(a)
	}
	return fs
}

func traverseBuildWithIndex[A, B any](tas []A, f func(int, A) IOOption[B]) []IOOption[B] {
	if len(tas) == 0 {
		return nil
	}
	fs := make([]IOOption[B], len(tas))
	for i, a := range tas {
		fs[i] = f(i, a)
	}
	return fs
}

// sequenceArray runs every element on its own goroutine, all of them run even if one yields None.
// fused: io.TraverseArray followed by io.Map(option.SequenceArray) costs an extra
// []Option slice and a Map closure per run
func sequenceArray[B any](fs []IOOption[B]) IOOption[[]B] {
	return func() Option[[]B] {
		return parallel.SequenceOption(fs)
	}
}
