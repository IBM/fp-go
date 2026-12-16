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

package generic

import (
	"github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/pair"
)

// MonadPartition splits a map into two maps based on a predicate applied to
// each value. Entries for which the predicate returns true are placed in the
// right (tail) map; entries for which it returns false are placed in the left
// (head) map.
//
// Type Parameters:
//   - M: map type, must be ~map[K]V
//   - K: key type, must be comparable
//   - V: value type
//
// Parameters:
//   - kvs: the source map to partition
//   - pred: a function that tests each value
//
// Returns:
//   - pair.Pair[M, M]: a pair where Head holds the non-matching entries and
//     Tail holds the matching entries
//
// See Also:
//   - MonadPartitionWithIndex: index-aware variant
//   - Partition: curried variant
func MonadPartition[M ~map[K]V, K comparable, V any](kvs M, pred func(V) bool) pair.Pair[M, M] {
	return MonadPartitionWithIndex(kvs, F.Ignore1of2[K](pred))
}

func MonadPartitionMap[MA ~map[K]A, ML ~map[K]L, MR ~map[K]R, K comparable, A, L, R any](kvs MA, pred either.Kleisli[L, A, R]) pair.Pair[ML, MR] {
	return MonadPartitionMapWithIndex[MA, ML, MR](kvs, F.Ignore1of2[K](pred))
}

func PartitionMap[MA ~map[K]A, ML ~map[K]L, MR ~map[K]R, K comparable, A, L, R any](pred either.Kleisli[L, A, R]) pair.Kleisli[ML, MA, MR] {
	return F.Bind2nd(MonadPartitionMap[MA, ML, MR, K, A, L, R], pred)
}

func MonadPartitionMapWithIndex[MA ~map[K]A, ML ~map[K]L, MR ~map[K]R, K comparable, A, L, R any](kvs MA, pred func(K, A) either.Either[L, R]) pair.Pair[ML, MR] {
	left := make(ML)
	right := make(MR)
	for k, v := range kvs {
		res := pred(k, v)
		r, l := either.Unwrap(res)
		if either.IsRight(res) {
			right[k] = r
		} else {
			left[k] = l
		}
	}
	// returns the partition
	return pair.MakePair(left, right)
}

func PartitionMapWithIndex[MA ~map[K]A, ML ~map[K]L, MR ~map[K]R, K comparable, A, L, R any](pred func(K, A) either.Either[L, R]) pair.Kleisli[ML, MA, MR] {
	return F.Bind2nd(MonadPartitionMapWithIndex[MA, ML, MR, K, A, L, R], pred)
}

// MonadPartitionWithIndex splits a map into two maps based on a predicate
// applied to each key-value pair. Entries for which the predicate returns true
// are placed in the right (tail) map; entries for which it returns false are
// placed in the left (head) map.
//
// Type Parameters:
//   - M: map type, must be ~map[K]V
//   - K: key type, must be comparable
//   - V: value type
//
// Parameters:
//   - kvs: the source map to partition
//   - pred: a function that tests each key-value pair; returns true to route
//     the entry to the right (tail) map
//
// Returns:
//   - pair.Pair[M, M]: a pair where Head holds the non-matching entries and
//     Tail holds the matching entries
//
// See Also:
//   - MonadPartition: value-only variant
//   - PartitionWithIndex: curried variant
func MonadPartitionWithIndex[M ~map[K]V, K comparable, V any](kvs M, pred func(K, V) bool) pair.Pair[M, M] {
	return MonadPartitionMapWithIndex[M, M, M](kvs, func(k K, v V) either.Either[V, V] {
		return either.FromPredicate(F.Bind1st(pred, k), F.Identity[V])(v)
	})
}

// Partition returns a curried function that splits a map into two maps based
// on a predicate applied to each value. The returned function accepts a map and
// returns a pair where Head holds the non-matching entries and Tail holds the
// matching entries.
//
// Type Parameters:
//   - M: map type, must be ~map[K]V
//   - K: key type, must be comparable
//   - V: value type
//
// Parameters:
//   - pred: a function that tests each value
//
// Returns:
//   - pair.Kleisli[M, M, M]: a reusable function from M to Pair[M, M]
//
// See Also:
//   - PartitionWithIndex: index-aware variant
//   - MonadPartition: uncurried variant
func Partition[M ~map[K]V, K comparable, V any](pred func(V) bool) pair.Kleisli[M, M, M] {
	return F.Bind2nd(MonadPartition[M], pred)
}

// PartitionWithIndex returns a curried function that splits a map into two maps
// based on a predicate applied to each key-value pair. The returned function
// accepts a map and returns a pair where Head holds the non-matching entries
// and Tail holds the matching entries.
//
// Type Parameters:
//   - M: map type, must be ~map[K]V
//   - K: key type, must be comparable
//   - V: value type
//
// Parameters:
//   - pred: a function that tests each key-value pair; returns true to route
//     the entry to the right (tail) map
//
// Returns:
//   - pair.Kleisli[M, M, M]: a reusable function from M to Pair[M, M]
//
// See Also:
//   - Partition: value-only variant
//   - MonadPartitionWithIndex: uncurried variant
func PartitionWithIndex[M ~map[K]V, K comparable, V any](pred func(K, V) bool) pair.Kleisli[M, M, M] {
	return F.Bind2nd(MonadPartitionWithIndex[M], pred)
}
