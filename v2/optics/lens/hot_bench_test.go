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

// Hot path benchmarks. They use the public API only, so the same file
// runs against the baseline commit and the current code.

import (
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	L "github.com/IBM/fp-go/v2/optics/lens"
)

type hotInner struct{ Value int }

type hotOuter struct {
	Name  string
	Inner hotInner
}

var (
	hotInnerL = L.MakeLens(
		func(o hotOuter) hotInner { return o.Inner },
		func(o hotOuter, i hotInner) hotOuter { o.Inner = i; return o },
	)
	hotValueL = L.MakeLens(
		func(i hotInner) int { return i.Value },
		func(i hotInner, v int) hotInner { i.Value = v; return i },
	)
	hotComposed = F.Pipe1(hotInnerL, L.Compose[hotOuter](hotValueL))
	hotSubject  = hotOuter{Name: "x", Inner: hotInner{Value: 1}}
)

//go:noinline
func hotUse[T any](_ T) {}

func hotInc(a int) int { return a + 1 }

func hotLoop(b *testing.B, f func()) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		f()
	}
}

func BenchmarkHot_Get(b *testing.B) {
	hotLoop(b, func() { hotUse(hotValueL.Get(hotSubject.Inner)) })
}

func BenchmarkHot_Set(b *testing.B) {
	set := hotValueL.Set(2)
	hotLoop(b, func() { hotUse(set(hotSubject.Inner)) })
}

func BenchmarkHot_ComposedGet(b *testing.B) {
	hotLoop(b, func() { hotUse(hotComposed.Get(hotSubject)) })
}

func BenchmarkHot_ComposedSet(b *testing.B) {
	set := hotComposed.Set(2)
	hotLoop(b, func() { hotUse(set(hotSubject)) })
}

func BenchmarkHot_Modify(b *testing.B) {
	m := L.Modify[hotOuter](hotInc)(hotComposed)
	hotLoop(b, func() { hotUse(m(hotSubject)) })
}

func BenchmarkHot_Modify_Build(b *testing.B) {
	hotLoop(b, func() { hotUse(L.Modify[hotOuter](hotInc)(hotComposed)(hotSubject)) })
}

func BenchmarkHot_Compose_Build(b *testing.B) {
	hotLoop(b, func() {
		hotUse(F.Pipe1(hotInnerL, L.Compose[hotOuter](hotValueL)).Get(hotSubject))
	})
}
