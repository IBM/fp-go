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

package fromiter_test

import (
	"slices"
	"strconv"
	"sync/atomic"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	FI "github.com/IBM/fp-go/v2/internal/fromiter"
	I "github.com/IBM/fp-go/v2/iterator/iter"
	"github.com/stretchr/testify/assert"
)

// repeat returns a Seq yielding strconv.Itoa(n) n times and a pointer to its run counter.
// The counter is atomic, because I.Chain runs the inner sequences concurrently.
func repeat() (func(int) I.Seq[string], *atomic.Int32) {
	var calls atomic.Int32
	return func(n int) I.Seq[string] {
		return func(yield func(string) bool) {
			calls.Add(1)
			for range n {
				if !yield(strconv.Itoa(n)) {
					return
				}
			}
		}
	}, &calls
}

func TestChainIOK_Success(t *testing.T) {
	f, calls := repeat()
	seq := FI.ChainIOK(I.Chain[int, string], F.Identity[I.Seq[string]], f)(I.From(1, 2))
	assert.Equal(t, int32(0), calls.Load())
	assert.Equal(t, []string{"1", "2", "2"}, slices.Collect(seq))
	assert.Equal(t, int32(2), calls.Load())
	assert.Equal(t, []string{"1", "2", "2"}, slices.Collect(FI.MonadChainIOK(I.MonadChain[int, string], F.Identity[I.Seq[string]], I.From(1, 2), f)))
}

func TestChainFirstIOK_Success(t *testing.T) {
	f, calls := repeat()
	seq := FI.ChainFirstIOK(I.Chain[int, int], I.Map[string, int], F.Identity[I.Seq[string]], f)(I.From(1, 2))
	assert.Equal(t, int32(0), calls.Load())
	assert.Equal(t, []int{1, 2, 2}, slices.Collect(seq))
	assert.Equal(t, int32(2), calls.Load())
	assert.Equal(t, []int{1, 2, 2}, slices.Collect(FI.MonadChainFirstIOK(I.MonadChain[int, int], I.MonadMap[string, int], F.Identity[I.Seq[string]], I.From(1, 2), f)))
}

func TestChainFirstIOK_EdgeCases(t *testing.T) {
	t.Run("empty inner sequence drops the element", func(t *testing.T) {
		f, _ := repeat()
		seq := FI.ChainFirstIOK(I.Chain[int, int], I.Map[string, int], F.Identity[I.Seq[string]], f)(I.From(0, 1))
		assert.Equal(t, []int{1}, slices.Collect(seq))
	})
}
