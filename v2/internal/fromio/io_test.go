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

package fromio_test

import (
	"strconv"
	"sync"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	FIO "github.com/IBM/fp-go/v2/internal/fromio"
	IO "github.com/IBM/fp-go/v2/io"
	"github.com/stretchr/testify/assert"
)

// counting returns an IO producing strconv.Itoa of its input and a pointer to its run counter
func counting() (func(int) IO.IO[string], *int) {
	calls := 0
	return func(n int) IO.IO[string] {
		return func() string {
			countEffect(&calls)
			return strconv.Itoa(n)
		}
	}, &calls
}

func TestChainIOK_Success(t *testing.T) {
	f, calls := counting()
	io := FIO.ChainIOK(IO.Chain[int, string], F.Identity[IO.IO[string]], f)(IO.Of(1))
	assert.Equal(t, 0, *calls)
	assert.Equal(t, "1", io())
	assert.Equal(t, 1, *calls)

	mio := FIO.MonadChainIOK(IO.MonadChain[int, string], F.Identity[IO.IO[string]], IO.Of(2), f)
	assert.Equal(t, 1, *calls)
	assert.Equal(t, "2", mio())
	assert.Equal(t, 2, *calls)
}

func TestChainFirstIOK_Success(t *testing.T) {
	f, calls := counting()
	io := FIO.ChainFirstIOK(IO.Chain[int, int], IO.Map[string, int], F.Identity[IO.IO[string]], f)(IO.Of(1))
	assert.Equal(t, 0, *calls)
	assert.Equal(t, 1, io())
	assert.Equal(t, 1, *calls)

	mio := FIO.MonadChainFirstIOK(IO.MonadChain[int, int], IO.MonadMap[string, int], F.Identity[IO.IO[string]], IO.Of(2), f)
	assert.Equal(t, 1, *calls)
	assert.Equal(t, 2, mio())
	assert.Equal(t, 2, *calls)
}

func TestChainFirstIOK_EdgeCases(t *testing.T) {
	t.Run("effect runs once per execution", func(t *testing.T) {
		f, calls := counting()
		io := FIO.ChainFirstIOK(IO.Chain[int, int], IO.Map[string, int], F.Identity[IO.IO[string]], f)(IO.Of(7))
		for i := range 3 {
			assert.Equal(t, 7, io())
			assert.Equal(t, i+1, *calls)
		}
	})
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
