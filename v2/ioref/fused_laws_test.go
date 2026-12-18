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

package ioref_test

// Modify and ModifyWithResult are fused into single closures instead of
// being derived from ModifyIOK and ModifyIOKWithResult. These tests pin them
// to that derivation: same results, same stored values, and the transformation
// still runs while the write lock is held.

import (
	"sync"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/ioref"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/stretchr/testify/assert"
)

func TestFusedLaws_Modify(t *testing.T) {
	double := func(a int) int { return a * 2 }
	rf, rg := ioref.MakeIORef(3)(), ioref.MakeIORef(3)()
	fused, generic := ioref.Modify(double)(rf), ioref.ModifyIOK(F.Flow2(double, io.Of[int]))(rg)
	for range 3 {
		assert.Equal(t, generic(), fused())
		assert.Equal(t, ioref.Read(rg)(), ioref.Read(rf)())
	}
}

func TestFusedLaws_ModifyWithResult(t *testing.T) {
	swap := func(a int) pair.Pair[int, string] { return pair.MakePair(a+1, F.Pipe1(a, letter)) }
	rf, rg := ioref.MakeIORef(3)(), ioref.MakeIORef(3)()
	fused, generic := ioref.ModifyWithResult(swap)(rf), ioref.ModifyIOKWithResult(F.Flow2(swap, io.Of[pair.Pair[int, string]]))(rg)
	for range 3 {
		assert.Equal(t, generic(), fused())
		assert.Equal(t, ioref.Read(rg)(), ioref.Read(rf)())
	}
}

func letter(a int) string { return string(rune('a' + a)) }

func TestFusedLaws_ModifyIsAtomic(t *testing.T) {
	const n = 100
	ref := ioref.MakeIORef(0)()
	inc := ioref.Modify(func(a int) int { return a + 1 })(ref)
	incR := ioref.ModifyWithResult(func(a int) pair.Pair[int, int] { return pair.MakePair(a+1, a) })(ref)
	var wg sync.WaitGroup
	for range n {
		wg.Add(2)
		go func() { defer wg.Done(); inc() }()
		go func() { defer wg.Done(); incR() }()
	}
	wg.Wait()
	assert.Equal(t, 2*n, ioref.Read(ref)())
}

func TestFusedLaws_ModifyUnlocksOnPanic(t *testing.T) {
	ref := ioref.MakeIORef(1)()
	assert.Panics(t, func() { ioref.Modify(func(int) int { panic("boom") })(ref)() })
	assert.Panics(t, func() {
		ioref.ModifyWithResult(func(int) pair.Pair[int, int] { panic("boom") })(ref)()
	})
	// the lock was released, the value is unchanged
	assert.Equal(t, 1, ioref.Read(ref)())
	assert.Equal(t, 5, ioref.Write(5)(ref)())
}
