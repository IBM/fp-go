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

package lens

import (
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	C "github.com/IBM/fp-go/v2/internal/common"
	LT "github.com/IBM/fp-go/v2/optics/lens/testing"
	"github.com/stretchr/testify/assert"
)

type wrapper struct {
	value int
}

func TestIsoAsLens_Success(t *testing.T) {
	l := IsoAsLens(C.MakeIso(strconv.Itoa, func(s string) int { n, _ := strconv.Atoi(s); return n }))
	assert.Equal(t, "3", l.Get(3))
	assert.Equal(t, 8, l.Set("8")(3))
	assert.Equal(t, 5, l.Set(l.Get(5))(5))
}

func TestIsoAsLensRef_Success(t *testing.T) {
	l := IsoAsLensRef(C.MakeIso(
		func(w *wrapper) int { return w.value },
		func(n int) *wrapper { return &wrapper{value: n} },
	))
	w := &wrapper{value: 1}
	assert.Equal(t, 1, l.Get(w))
	assert.Equal(t, 2, l.Get(l.Set(2)(w)))
}

func TestIsoAsLens_Laws(t *testing.T) {
	laws := LT.AssertLaws(t, EQ.FromStrictEquals[int](), EQ.FromStrictEquals[[2]int]())(IsoAsLens(C.MakeIso(
		func(p [2]int) int { return p[0] },
		func(n int) [2]int { return [2]int{n, n} },
	)))
	// an iso viewed as a lens satisfies the lens laws on the image of ReverseGet
	for i := range 3 {
		assert.True(t, laws([2]int{i, i}, i+1))
	}
}

func TestIsoAsLensRef_Laws(t *testing.T) {
	eqw := EQ.FromEquals(func(x, y *wrapper) bool { return *x == *y })
	laws := LT.AssertLaws(t, EQ.FromStrictEquals[int](), eqw)(IsoAsLensRef(C.MakeIso(
		func(w *wrapper) int { return w.value },
		func(n int) *wrapper { return &wrapper{value: n} },
	)))
	for i := range 3 {
		assert.True(t, laws(&wrapper{value: i}, i+1))
	}
}
