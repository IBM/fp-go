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

package lens_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go. A lens get is a plain
// struct field access, a set is a copy of the struct with the field
// replaced, a composed lens is nested field access and Modify is a get, a
// function call and a set. Values that the Hot benchmarks build outside the
// loop are built as closures outside the loop here, too. They define the
// floor that the library is measured against.

import (
	"testing"
)

func nativeSetValue(v int) func(hotInner) hotInner {
	return func(i hotInner) hotInner { i.Value = v; return i }
}

func nativeSetComposed(v int) func(hotOuter) hotOuter {
	return func(o hotOuter) hotOuter { o.Inner.Value = v; return o }
}

func nativeModify(f func(int) int) func(hotOuter) hotOuter {
	return func(o hotOuter) hotOuter { o.Inner.Value = f(o.Inner.Value); return o }
}

func BenchmarkNative_Get(b *testing.B) {
	hotLoop(b, func() { hotUse(hotSubject.Inner.Value) })
}

func BenchmarkNative_Set(b *testing.B) {
	set := nativeSetValue(2)
	hotLoop(b, func() { hotUse(set(hotSubject.Inner)) })
}

func BenchmarkNative_ComposedGet(b *testing.B) {
	get := func(o hotOuter) int { return o.Inner.Value }
	hotLoop(b, func() { hotUse(get(hotSubject)) })
}

func BenchmarkNative_ComposedSet(b *testing.B) {
	set := nativeSetComposed(2)
	hotLoop(b, func() { hotUse(set(hotSubject)) })
}

func BenchmarkNative_Modify(b *testing.B) {
	m := nativeModify(hotInc)
	hotLoop(b, func() { hotUse(m(hotSubject)) })
}

func BenchmarkNative_Modify_Build(b *testing.B) {
	hotLoop(b, func() { hotUse(nativeModify(hotInc)(hotSubject)) })
}

func BenchmarkNative_Compose_Build(b *testing.B) {
	hotLoop(b, func() {
		get := func(o hotOuter) int { return o.Inner.Value }
		hotUse(get(hotSubject))
	})
}
