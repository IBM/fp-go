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

package readeriooption_test

// Additional hot path benchmarks (Alt, ChainOptionK). Like hot_bench_test.go
// they use the public API only, so the same file runs against the baseline.

import (
	"testing"

	O "github.com/IBM/fp-go/v2/option"
	readeriooption "github.com/IBM/fp-go/v2/readeriooption"
)

func hotOptK(a int) O.Option[int] { return O.Some(a + 1) }

func hotAltSecond() readeriooption.ReaderIOOption[int, int] {
	return readeriooption.Of[int](2)
}

func BenchmarkHot_Alt_Exec(b *testing.B) {
	m := readeriooption.Alt(hotAltSecond)(readeriooption.None[int, int]())
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_Alt_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readeriooption.Alt(hotAltSecond)(readeriooption.None[int, int]())
		hotUse(m(1)())
	}
}

func BenchmarkHot_ChainOptionK_Exec(b *testing.B) {
	m := readeriooption.ChainOptionK[int](hotOptK)(readeriooption.Of[int](1))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hotUse(m(1)())
	}
}

func BenchmarkHot_ChainOptionK_Build(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := readeriooption.ChainOptionK[int](hotOptK)(readeriooption.Of[int](i))
		hotUse(m(1)())
	}
}
