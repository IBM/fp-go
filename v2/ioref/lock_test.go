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

// Every modifying operation goes through the single locked read-modify-write core. These tests
// check that the core is atomic under concurrent use and releases the lock when the
// transformation panics.

import (
	"sync"
	"testing"

	"github.com/IBM/fp-go/v2/ioref"
	"github.com/IBM/fp-go/v2/pair"
	"github.com/stretchr/testify/assert"
)

func TestModify_IsAtomic(t *testing.T) {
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

func TestModify_UnlocksOnPanic(t *testing.T) {
	ref := ioref.MakeIORef(1)()
	assert.Panics(t, func() { ioref.Modify(func(int) int { panic("boom") })(ref)() })
	assert.Panics(t, func() {
		ioref.ModifyWithResult(func(int) pair.Pair[int, int] { panic("boom") })(ref)()
	})
	// the lock was released, the value is unchanged
	assert.Equal(t, 1, ioref.Read(ref)())
	assert.Equal(t, 5, ioref.Write(5)(ref)())
}
