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

import (
	"iter"
	"slices"

	RA "github.com/IBM/fp-go/v2/internal/array"
)

// The traversal loops below read the fields of Either directly, like the
// primitives in either_core.go. They are the implementations behind the
// TraverseArray, TraverseRecord, TraverseSeq and Compact functions of package
// either. Calling either.Unwrap and either.Of from inside the loop costs about
// 50 % more run time, because those calls are not inlined into the shape
// instantiated loop body.

// EitherTraverseArrayG applies f to each element and stops at the first Left.
// An empty input yields Right(nil).
func EitherTraverseArrayG[GA ~[]A, GB ~[]B, E, A, B any](f func(A) Either[E, B]) func(GA) Either[E, GB] {
	return func(ga GA) Either[E, GB] {
		if len(ga) == 0 {
			return Either[E, GB]{}
		}
		bs := make(GB, len(ga))
		for i, a := range ga {
			fb := f(a)
			if fb.l {
				return Either[E, GB]{l: true, e: fb.e}
			}
			bs[i] = fb.a
		}
		return Either[E, GB]{a: bs}
	}
}

// EitherTraverseArrayWithIndexG is EitherTraverseArrayG with the index passed to f.
func EitherTraverseArrayWithIndexG[GA ~[]A, GB ~[]B, E, A, B any](f func(int, A) Either[E, B]) func(GA) Either[E, GB] {
	return func(ga GA) Either[E, GB] {
		if len(ga) == 0 {
			return Either[E, GB]{}
		}
		bs := make(GB, len(ga))
		for i, a := range ga {
			fb := f(i, a)
			if fb.l {
				return Either[E, GB]{l: true, e: fb.e}
			}
			bs[i] = fb.a
		}
		return Either[E, GB]{a: bs}
	}
}

// EitherTraverseRecordG applies f to each value of the map and stops at the first Left.
func EitherTraverseRecordG[GA ~map[K]A, GB ~map[K]B, K comparable, E, A, B any](f func(A) Either[E, B]) func(GA) Either[E, GB] {
	return func(ga GA) Either[E, GB] {
		bs := make(GB, len(ga))
		for k, a := range ga {
			fb := f(a)
			if fb.l {
				return Either[E, GB]{l: true, e: fb.e}
			}
			bs[k] = fb.a
		}
		return Either[E, GB]{a: bs}
	}
}

// EitherTraverseRecordWithIndexG is EitherTraverseRecordG with the key passed to f.
func EitherTraverseRecordWithIndexG[GA ~map[K]A, GB ~map[K]B, K comparable, E, A, B any](f func(K, A) Either[E, B]) func(GA) Either[E, GB] {
	return func(ga GA) Either[E, GB] {
		bs := make(GB, len(ga))
		for k, a := range ga {
			fb := f(k, a)
			if fb.l {
				return Either[E, GB]{l: true, e: fb.e}
			}
			bs[k] = fb.a
		}
		return Either[E, GB]{a: bs}
	}
}

// EitherTraverseSeq applies f to each element of the sequence and stops at the
// first Left. The Right values are collected into a slice.
func EitherTraverseSeq[E, A, B any](f func(A) Either[E, B]) func(iter.Seq[A]) Either[E, iter.Seq[B]] {
	return func(ga iter.Seq[A]) Either[E, iter.Seq[B]] {
		var bs []B
		for a := range ga {
			fb := f(a)
			if fb.l {
				return Either[E, iter.Seq[B]]{l: true, e: fb.e}
			}
			bs = append(bs, fb.a)
		}
		return Either[E, iter.Seq[B]]{a: slices.Values(bs)}
	}
}

// EitherCompactArrayG keeps the Right values and drops the Left values. An
// array without Right values yields nil.
func EitherCompactArrayG[A1 ~[]Either[E, A], A2 ~[]A, E, A any](fa A1) A2 {
	out := make(A2, 0, len(fa))
	for _, value := range fa {
		if !value.l {
			out = append(out, value.a)
		}
	}
	return RA.EmptyToNil(out)
}

// EitherCompactRecordG keeps the Right values and drops the Left values.
func EitherCompactRecordG[M1 ~map[K]Either[E, A], M2 ~map[K]A, K comparable, E, A any](m M1) M2 {
	out := make(M2)
	for key, value := range m {
		if !value.l {
			out[key] = value.a
		}
	}
	return out
}
