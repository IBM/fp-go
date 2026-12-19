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
	"fmt"
	"sync"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func TestTapIOK(t *testing.T) {
	t.Run("runs the side effect for Some and keeps the value", func(t *testing.T) {
		var seen []int
		record := func(n int) io.IO[string] {
			return func() string { recordEffect(&seen, n); return "" }
		}
		assert.Equal(t, O.Some(1), TapIOK(record)(Some(1))())
		assert.Equal(t, O.Some(2), MonadTapIOK(Some(2), record)())
		assert.Equal(t, []int{1, 2}, seen)
	})

	t.Run("skips the side effect for None", func(t *testing.T) {
		calls := 0
		record := func(n int) io.IO[int] { return func() int { countEffect(&calls); return n } }
		assert.Equal(t, O.None[int](), TapIOK(record)(None[int]())())
		assert.Equal(t, O.None[int](), MonadTapIOK(None[int](), record)())
		assert.Equal(t, 0, calls)
	})
}

// ExampleTapIOK runs a side effect for a Some value and keeps the value.
func ExampleTapIOK() {
	fmt.Println(F.Pipe1(Some(7), TapIOK(io.Printf[int]("log: %d\n")))())
	// Output:
	// log: 7
	// Some[int](7)
}

// ExampleMonadTapIOK is the non curried version of TapIOK.
func ExampleMonadTapIOK() {
	fmt.Println(MonadTapIOK(None[int](), io.Printf[int]("log: %d\n"))())
	// Output: None[int]
}

// effectMu guards the effect logs and counters of the test fixtures, which may run
// concurrently under the parallel Ap, the parallel traversals or the parallel Eq.
var effectMu sync.Mutex

// recordEffect appends values to log, safe for concurrent use.
func recordEffect[T any](log *[]T, values ...T) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*log = append(*log, values...)
}

// countEffect increments counter, safe for concurrent use.
func countEffect[N ~int | ~int32 | ~int64 | ~uint32 | ~uint64](counter *N) {
	effectMu.Lock()
	defer effectMu.Unlock()
	*counter++
}
