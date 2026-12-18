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

package record

// UnzipMapWithIndex collects the keys of m and applies f to every entry, both
// in the iteration order of m. This is the build step of the record
// traversals of the effect stacks: f runs when the traversal is built and the
// effects run later, zipped back with FromArrays.
//
// Returns nil slices for an empty map.
func UnzipMapWithIndex[M ~map[K]A, K comparable, A, B any](m M, f func(K, A) B) ([]K, []B) {
	if len(m) == 0 {
		return nil, nil
	}
	ks := make([]K, 0, len(m))
	bs := make([]B, 0, len(m))
	for k, a := range m {
		ks = append(ks, k)
		bs = append(bs, f(k, a))
	}
	return ks, bs
}

// UnzipMap is UnzipMapWithIndex for a function that ignores the key.
func UnzipMap[M ~map[K]A, K comparable, A, B any](m M, f func(A) B) ([]K, []B) {
	if len(m) == 0 {
		return nil, nil
	}
	ks := make([]K, 0, len(m))
	bs := make([]B, 0, len(m))
	for k, a := range m {
		ks = append(ks, k)
		bs = append(bs, f(a))
	}
	return ks, bs
}

// FromArrays zips keys and values (of the same length) into a new map. The
// result is empty and non-nil for no keys.
func FromArrays[K comparable, B any](ks []K, bs []B) map[K]B {
	out := make(map[K]B, len(ks))
	for i, k := range ks {
		out[k] = bs[i]
	}
	return out
}
