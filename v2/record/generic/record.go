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
	"maps"

	AG "github.com/IBM/fp-go/v2/array/generic"
	F "github.com/IBM/fp-go/v2/function"
	RAG "github.com/IBM/fp-go/v2/internal/array"
	FC "github.com/IBM/fp-go/v2/internal/functor"
	G "github.com/IBM/fp-go/v2/internal/record"
	Mg "github.com/IBM/fp-go/v2/magma"
	Mo "github.com/IBM/fp-go/v2/monoid"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/ord"
	"github.com/IBM/fp-go/v2/pair"
)

func IsEmpty[M ~map[K]V, K comparable, V any](r M) bool {
	return len(r) == 0
}

func IsNonEmpty[M ~map[K]V, K comparable, V any](r M) bool {
	return len(r) > 0
}

func Keys[M ~map[K]V, GK ~[]K, K comparable, V any](r M) GK {
	return collect[M, GK](r, F.First[K, V])
}

func Values[M ~map[K]V, GV ~[]V, K comparable, V any](r M) GV {
	return collect[M, GV](r, F.Second[K, V])
}

func KeysOrd[M ~map[K]V, GK ~[]K, K comparable, V any](o ord.Ord[K]) func(r M) GK {
	return CollectOrd[M, GK](o)(F.First[K, V])
}

func ValuesOrd[M ~map[K]V, GV ~[]V, K comparable, V any](o ord.Ord[K]) func(r M) GV {
	return CollectOrd[M, GV](o)(F.Second[K, V])
}

// collectOrd applies f to the entries sorted by key, invoking f from the last to the first entry.
// Returns nil for an empty map.
func collectOrd[M ~map[K]V, GR ~[]R, K comparable, V, R any](o ord.Ord[K], r M, f func(K, V) R) GR {
	entries := ToEntriesOrd[M, []pair.Pair[K, V]](o)(r)
	if len(entries) == 0 {
		return nil
	}
	return RAG.ReduceRightWithIndex(entries, func(i int, e pair.Pair[K, V], result GR) GR {
		result[i] = f(pair.Unpack(e))
		return result
	}, make(GR, len(entries)))
}

// collect applies f to all entries in map iteration order. Returns nil for an empty map.
func collect[M ~map[K]V, GR ~[]R, K comparable, V, R any](r M, f func(K, V) R) GR {
	count := len(r)
	// shortcut for empty records
	if count == 0 {
		return nil
	}
	// proceed for non-empty
	result := make(GR, count)
	idx := 0
	for k, v := range r {
		result[idx] = f(k, v)
		idx++
	}
	return result
}

func Collect[M ~map[K]V, GR ~[]R, K comparable, V, R any](f func(K, V) R) func(M) GR {
	return F.Bind2nd(collect[M, GR, K, V, R], f)
}

func CollectOrd[M ~map[K]V, GR ~[]R, K comparable, V, R any](o ord.Ord[K]) func(f func(K, V) R) func(M) GR {
	return F.Bind1st(F.Bind13of3(collectOrd[M, GR, K, V, R]), o)
}

func Reduce[M ~map[K]V, K comparable, V, R any](f func(R, V) R, initial R) func(M) R {
	return F.Bind23of3(G.Reduce[M, K, V, R])(f, initial)
}

func ReduceWithIndex[M ~map[K]V, K comparable, V, R any](f func(K, R, V) R, initial R) func(M) R {
	return F.Bind23of3(G.ReduceWithIndex[M, K, V, R])(f, initial)
}

func ReduceRef[M ~map[K]V, K comparable, V, R any](f func(R, *V) R, initial R) func(M) R {
	return F.Bind23of3(G.ReduceRef[M, K, V, R])(f, initial)
}

func ReduceRefWithIndex[M ~map[K]V, K comparable, V, R any](f func(K, R, *V) R, initial R) func(M) R {
	return F.Bind23of3(G.ReduceRefWithIndex[M, K, V, R])(f, initial)
}

func MonadAp[BS ~map[K]B, ABS ~map[K]func(A) B, AS ~map[K]A, K comparable, B, A any](m Mo.Monoid[BS], fab ABS, fa AS) BS {
	return MonadChain(m, fab, F.Bind1st(MonadMap[AS, BS, K, A, B], fa))
}

func Ap[BS ~map[K]B, ABS ~map[K]func(A) B, AS ~map[K]A, K comparable, B, A any](m Mo.Monoid[BS]) func(fa AS) func(ABS) BS {
	return F.Bind1st(F.Bind13of3(MonadAp[BS, ABS, AS, K, B, A]), m)
}

func MonadMap[M ~map[K]V, N ~map[K]R, K comparable, V, R any](r M, f func(V) R) N {
	return MonadMapWithIndex[M, N](r, F.Ignore1of2[K](f))
}

func MonadChainWithIndex[M ~map[K]V1, N ~map[K]V2, K comparable, V1, V2 any](m Mo.Monoid[N], r M, f func(K, V1) N) N {
	return FoldMapWithIndex[M](m)(f)(r)
}

func MonadChain[M ~map[K]V1, N ~map[K]V2, K comparable, V1, V2 any](m Mo.Monoid[N], r M, f func(V1) N) N {
	return MonadChainWithIndex(m, r, F.Ignore1of2[K](f))
}

func ChainWithIndex[M ~map[K]V1, N ~map[K]V2, K comparable, V1, V2 any](m Mo.Monoid[N]) func(func(K, V1) N) func(M) N {
	return F.Bind1st(F.Bind13of3(MonadChainWithIndex[M, N, K, V1, V2]), m)
}

func Chain[M ~map[K]V1, N ~map[K]V2, K comparable, V1, V2 any](m Mo.Monoid[N]) func(func(V1) N) func(M) N {
	return F.Bind1st(F.Bind13of3(MonadChain[M, N, K, V1, V2]), m)
}

func MonadMapWithIndex[M ~map[K]V, N ~map[K]R, K comparable, V, R any](r M, f func(K, V) R) N {
	return G.ReduceWithIndex(r, func(k K, dst N, v V) N {
		return upsertAtReadWrite(dst, k, f(k, v))
	}, make(N, len(r)))
}

func MonadMapRefWithIndex[M ~map[K]V, N ~map[K]R, K comparable, V, R any](r M, f func(K, *V) R) N {
	return G.ReduceRefWithIndex(r, func(k K, dst N, v *V) N {
		return upsertAtReadWrite(dst, k, f(k, v))
	}, make(N, len(r)))
}

func MonadMapRef[M ~map[K]V, N ~map[K]R, K comparable, V, R any](r M, f func(*V) R) N {
	return MonadMapRefWithIndex[M, N](r, F.Ignore1of2[K](f))
}

func Map[M ~map[K]V, N ~map[K]R, K comparable, V, R any](f func(V) R) func(M) N {
	return F.Bind2nd(MonadMap[M, N, K, V, R], f)
}

func MapRef[M ~map[K]V, N ~map[K]R, K comparable, V, R any](f func(*V) R) func(M) N {
	return F.Bind2nd(MonadMapRef[M, N, K, V, R], f)
}

func MapWithIndex[M ~map[K]V, N ~map[K]R, K comparable, V, R any](f func(K, V) R) func(M) N {
	return F.Bind2nd(MonadMapWithIndex[M, N, K, V, R], f)
}

func MapRefWithIndex[M ~map[K]V, N ~map[K]R, K comparable, V, R any](f func(K, *V) R) func(M) N {
	return F.Bind2nd(MonadMapRefWithIndex[M, N, K, V, R], f)
}

func MonadLookup[M ~map[K]V, K comparable, V any](m M, k K) O.Option[V] {
	if val, ok := m[k]; ok {
		return O.Some(val)
	}
	return O.None[V]()
}

func Lookup[M ~map[K]V, K comparable, V any](k K) func(M) O.Option[V] {
	return F.Bind2nd(MonadLookup[M, K, V], k)
}

func Has[M ~map[K]V, K comparable, V any](k K, r M) bool {
	_, ok := r[k]
	return ok
}

// upsertWith returns a reducer that inserts a key/value pair into a read-write map,
// combining it with an existing value for the same key as m.Concat(existing, value).
func upsertWith[M ~map[K]V, K comparable, V any](m Mg.Magma[V]) func(K, M, V) M {
	return func(k K, dst M, v V) M {
		if old, ok := dst[k]; ok {
			v = m.Concat(old, v)
		}
		dst[k] = v
		return dst
	}
}

// union returns the other map if one side is empty, otherwise a new map that combines
// the values of keys present in both maps as m.Concat(left, right).
func union[M ~map[K]V, K comparable, V any](m Mg.Magma[V], left, right M) M {
	if len(left) == 0 {
		return right
	}
	if len(right) == 0 {
		return left
	}
	return G.ReduceWithIndex(right, upsertWith[M](m), maps.Clone(left))
}

// intersection returns nil if one side is empty, otherwise a new map with the keys present
// in both maps and values combined as m.Concat(left, right).
func intersection[M ~map[K]V, K comparable, V any](m Mg.Magma[V], left, right M) M {
	if len(left) == 0 || len(right) == 0 {
		return nil
	}
	return filterMapWithIndex[M, M](left, func(k K, v V) O.Option[V] {
		return O.MonadMap(MonadLookup(right, k), F.Bind1st(m.Concat, v))
	})
}

func unionLast[M ~map[K]V, K comparable, V any](left, right M) M {
	return union(Mg.Second[V](), left, right)
}

func Union[M ~map[K]V, K comparable, V any](m Mg.Magma[V]) func(M) func(M) M {
	return F.Flip(F.Curry2(F.Bind1of3(union[M, K, V])(m)))
}

func UnionLast[M ~map[K]V, K comparable, V any](right M) func(M) M {
	return F.Bind2nd(unionLast[M, K, V], right)
}

func Merge[M ~map[K]V, K comparable, V any](right M) func(M) M {
	return UnionLast(right)
}

func UnionFirst[M ~map[K]V, K comparable, V any](right M) func(M) M {
	return F.Bind1st(unionLast[M, K, V], right)
}

func Empty[M ~map[K]V, K comparable, V any]() M {
	return make(M)
}

func Size[M ~map[K]V, K comparable, V any](r M) int {
	return len(r)
}

func ToArray[M ~map[K]V, GT ~[]pair.Pair[K, V], K comparable, V any](r M) GT {
	return collect[M, GT](r, pair.MakePair[K, V])
}

func ToEntriesOrd[M ~map[K]V, GT ~[]pair.Pair[K, V], K comparable, V any](o ord.Ord[K]) func(r M) GT {
	return F.Flow2(ToArray[M, GT], AG.SortByKey[GT](o, pair.Head[K, V]))
}

func ToEntries[M ~map[K]V, GT ~[]pair.Pair[K, V], K comparable, V any](r M) GT {
	return ToArray[M, GT](r)
}

// FromFoldableMap uses the reduce method for a higher kinded type to transform
// its values into a tuple. The key and value are then used to populate the map. Duplicate
// values are resolved via the provided [Mg.Magma]
func FromFoldableMap[
	FCT ~func(A) pair.Pair[K, V],
	HKTA any,
	FOLDABLE ~func(func(M, A) M, M) func(HKTA) M,
	M ~map[K]V,
	A any,
	K comparable,
	V any](m Mg.Magma[V], fld FOLDABLE) func(f FCT) func(fa HKTA) M {
	upsert := upsertWith[M](m)
	return func(f FCT) func(fa HKTA) M {
		return fld(func(dst M, a A) M {
			if IsEmpty(dst) {
				dst = make(M)
			}
			e := f(a)
			return upsert(pair.Head(e), dst, pair.Tail(e))
		}, nil)
	}
}

func FromFoldable[
	HKTA any,
	FOLDABLE ~func(func(M, pair.Pair[K, V]) M, M) func(HKTA) M,
	M ~map[K]V,
	K comparable,
	V any](m Mg.Magma[V], red FOLDABLE) func(fa HKTA) M {
	return FromFoldableMap[func(pair.Pair[K, V]) pair.Pair[K, V]](m, red)(F.Identity[pair.Pair[K, V]])
}

func FromArrayMap[
	FCT ~func(A) pair.Pair[K, V],
	GA ~[]A,
	M ~map[K]V,
	A any,
	K comparable,
	V any](m Mg.Magma[V]) func(f FCT) func(fa GA) M {
	return FromFoldableMap[FCT](m, F.Bind23of3(RAG.Reduce[GA, A, M]))
}

func FromArray[
	GA ~[]pair.Pair[K, V],
	M ~map[K]V,
	K comparable,
	V any](m Mg.Magma[V]) func(fa GA) M {
	return FromFoldable(m, F.Bind23of3(RAG.Reduce[GA, pair.Pair[K, V], M]))
}

func FromEntries[M ~map[K]V, GT ~[]pair.Pair[K, V], K comparable, V any](fa GT) M {
	return FromArray[GT, M](Mg.Second[V]())(fa)
}

func duplicate[M ~map[K]V, K comparable, V any](r M) M {
	return MonadMap[M, M](r, F.Identity[V])
}

func upsertAt[M ~map[K]V, K comparable, V any](r M, k K, v V) M {
	// fast path
	if len(r) == 0 {
		return Singleton[M](k, v)
	}
	// duplicate and update
	dup := duplicate(r)
	dup[k] = v
	return dup
}

func deleteAt[M ~map[K]V, K comparable, V any](r M, k K) M {
	// fast path
	if len(r) == 0 {
		return r
	}
	// duplicate and update
	dup := duplicate(r)
	delete(dup, k)
	return dup
}

func upsertAtReadWrite[M ~map[K]V, K comparable, V any](r M, k K, v V) M {
	r[k] = v
	return r
}

func UpsertAt[M ~map[K]V, K comparable, V any](k K, v V) func(M) M {
	return F.Bind23of3(upsertAt[M, K, V])(k, v)
}

func DeleteAt[M ~map[K]V, K comparable, V any](k K) func(M) M {
	return F.Bind2nd(deleteAt[M, K, V], k)
}

func Singleton[M ~map[K]V, K comparable, V any](k K, v V) M {
	return M{k: v}
}

func filterMapWithIndex[M ~map[K]V1, N ~map[K]V2, K comparable, V1, V2 any](fa M, f func(K, V1) O.Option[V2]) N {
	return G.ReduceWithIndex(fa, func(key K, n N, value V1) N {
		return O.MonadFold(f(key, value), F.Constant(n), F.Bind12of3(upsertAtReadWrite[N, K, V2])(n, key))
	}, make(N))
}

func filterWithIndex[M ~map[K]V, K comparable, V any](fa M, f func(K, V) bool) M {
	return filterMapWithIndex[M, M](fa, func(k K, v V) O.Option[V] {
		return O.FromPredicate(F.Bind1st(f, k))(v)
	})
}

// Filter creates a new map with only the elements that match the predicate
func Filter[M ~map[K]V, K comparable, V any](f func(K) bool) func(M) M {
	return FilterWithIndex[M](F.Ignore2of2[V](f))
}

// FilterWithIndex creates a new map with only the elements that match the predicate
func FilterWithIndex[M ~map[K]V, K comparable, V any](f func(K, V) bool) func(M) M {
	return F.Bind2nd(filterWithIndex[M, K, V], f)
}

// FilterMapWithIndex creates a new map with only the elements for which the transformation function creates a Some
func FilterMapWithIndex[M ~map[K]V1, N ~map[K]V2, K comparable, V1, V2 any](f func(K, V1) O.Option[V2]) func(M) N {
	return F.Bind2nd(filterMapWithIndex[M, N, K, V1, V2], f)
}

// FilterMap creates a new map with only the elements for which the transformation function creates a Some
func FilterMap[M ~map[K]V1, N ~map[K]V2, K comparable, V1, V2 any](f func(V1) O.Option[V2]) func(M) N {
	return FilterMapWithIndex[M, N](F.Ignore1of2[K](f))
}

// Flatten converts a nested map into a regular map
func Flatten[M ~map[K]N, N ~map[K]V, K comparable, V any](m Mo.Monoid[N]) func(M) N {
	return Chain[M](m)(F.Identity[N])
}

// FilterChainWithIndex creates a new map with only the elements for which the transformation function creates a Some
func FilterChainWithIndex[M ~map[K]V1, N ~map[K]V2, K comparable, V1, V2 any](m Mo.Monoid[N]) func(func(K, V1) O.Option[N]) func(M) N {
	flatten := Flatten[map[K]N](m)
	return func(f func(K, V1) O.Option[N]) func(M) N {
		return F.Flow2(
			FilterMapWithIndex[M, map[K]N](f),
			flatten,
		)
	}
}

// FilterChain creates a new map with only the elements for which the transformation function creates a Some
func FilterChain[M ~map[K]V1, N ~map[K]V2, K comparable, V1, V2 any](m Mo.Monoid[N]) func(func(V1) O.Option[N]) func(M) N {
	return F.Flow2(F.Ignore1of2[K, func(V1) O.Option[N]], FilterChainWithIndex[M](m))
}

// IsNil checks if the map is set to nil
func IsNil[M ~map[K]V, K comparable, V any](m M) bool {
	return m == nil
}

// IsNonNil checks if the map is set to nil
func IsNonNil[M ~map[K]V, K comparable, V any](m M) bool {
	return m != nil
}

// ConstNil return a nil map
func ConstNil[M ~map[K]V, K comparable, V any]() M {
	return M(nil)
}

// concatMap returns a reducer that appends f(k, a) to the accumulator using the monoid.
func concatMap[K, A, B any](m Mo.Monoid[B], f func(K, A) B) func(K, B, A) B {
	return func(k K, cur B, a A) B {
		return m.Concat(cur, f(k, a))
	}
}

func FoldMap[AS ~map[K]A, K comparable, A, B any](m Mo.Monoid[B]) func(func(A) B) func(AS) B {
	return F.Flow2(F.Ignore1of2[K, func(A) B], FoldMapWithIndex[AS](m))
}

func Fold[AS ~map[K]A, K comparable, A any](m Mo.Monoid[A]) func(AS) A {
	return Reduce[AS](m.Concat, m.Empty())
}

func FoldMapWithIndex[AS ~map[K]A, K comparable, A, B any](m Mo.Monoid[B]) func(func(K, A) B) func(AS) B {
	return func(f func(K, A) B) func(AS) B {
		return ReduceWithIndex[AS](concatMap(m, f), m.Empty())
	}
}

func ReduceOrdWithIndex[M ~map[K]V, K comparable, V, R any](o ord.Ord[K]) func(func(K, R, V) R, R) func(M) R {
	toEntries := ToEntriesOrd[M, []pair.Pair[K, V]](o)
	return func(f func(K, R, V) R, initial R) func(M) R {
		return F.Flow2(toEntries, F.Bind23of3(RAG.Reduce[[]pair.Pair[K, V], pair.Pair[K, V], R])(func(cur R, e pair.Pair[K, V]) R {
			return f(pair.Head(e), cur, pair.Tail(e))
		}, initial))
	}
}

func ReduceOrd[M ~map[K]V, K comparable, V, R any](o ord.Ord[K]) func(func(R, V) R, R) func(M) R {
	ro := ReduceOrdWithIndex[M, K, V, R](o)
	return func(f func(R, V) R, initial R) func(M) R {
		return ro(F.Ignore1of3[K](f), initial)
	}
}

func FoldMapOrd[AS ~map[K]A, K comparable, A, B any](o ord.Ord[K]) func(m Mo.Monoid[B]) func(func(A) B) func(AS) B {
	fm := FoldMapOrdWithIndex[AS, K, A, B](o)
	return func(m Mo.Monoid[B]) func(func(A) B) func(AS) B {
		return F.Flow2(F.Ignore1of2[K, func(A) B], fm(m))
	}
}

func FoldOrd[AS ~map[K]A, K comparable, A any](o ord.Ord[K]) func(m Mo.Monoid[A]) func(AS) A {
	red := ReduceOrd[AS, K, A, A](o)
	return func(m Mo.Monoid[A]) func(AS) A {
		return red(m.Concat, m.Empty())
	}
}

func FoldMapOrdWithIndex[AS ~map[K]A, K comparable, A, B any](o ord.Ord[K]) func(m Mo.Monoid[B]) func(func(K, A) B) func(AS) B {
	red := ReduceOrdWithIndex[AS, K, A, B](o)
	return func(m Mo.Monoid[B]) func(func(K, A) B) func(AS) B {
		return func(f func(K, A) B) func(AS) B {
			return red(concatMap(m, f), m.Empty())
		}
	}
}

func MonadFlap[GFAB ~map[K]func(A) B, GB ~map[K]B, K comparable, A, B any](fab GFAB, a A) GB {
	return FC.MonadFlap(MonadMap[GFAB, GB], fab, a)
}

func Flap[GFAB ~map[K]func(A) B, GB ~map[K]B, K comparable, A, B any](a A) func(GFAB) GB {
	return FC.Flap(Map[GFAB, GB], a)
}

func Copy[M ~map[K]V, K comparable, V any](m M) M {
	return duplicate(m)
}

func Clone[M ~map[K]V, K comparable, V any](f func(V) V) func(m M) M {
	// impementation assumes that map does not optimize for the empty map
	return Map[M, M](f)
}
