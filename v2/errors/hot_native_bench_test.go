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

package errors_test

// Native reference benchmarks: the same work as the BenchmarkHot_* family in
// hot_bench_test.go, written in plain idiomatic Go: a closure that formats
// the error with fmt.Errorf. They define the floor that the library is
// measured against.

import (
	"fmt"
	"testing"
)

func BenchmarkNative_OnSome_NoArgs(b *testing.B) {
	f := func(value int) error { return fmt.Errorf("value %d", value) }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(f(i))
	}
}

func BenchmarkNative_OnSome_Args(b *testing.B) {
	f := func(value int) error { return fmt.Errorf("value %d in %s", value, "file") }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(f(i))
	}
}
