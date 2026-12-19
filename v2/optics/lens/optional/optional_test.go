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

package optional

import (
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	C "github.com/IBM/fp-go/v2/internal/common"
	OT "github.com/IBM/fp-go/v2/optics/optional/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func TestLensAsOptional_Success(t *testing.T) {
	first := C.MakeLens(
		func(p [2]int) int { return p[0] },
		func(p [2]int, a int) [2]int { p[0] = a; return p },
	)
	opt := LensAsOptional(first)

	assert.Equal(t, O.Some(1), opt.GetOption([2]int{1, 2}))
	assert.Equal(t, [2]int{5, 2}, opt.Set(5)([2]int{1, 2}))
	for i := range 3 {
		s := [2]int{i, i}
		assert.Equal(t, O.Some(first.Get(s)), opt.GetOption(s))
		assert.Equal(t, first.Set(i+1)(s), opt.Set(i+1)(s))
	}
}

func TestLensAsOptional_Laws(t *testing.T) {
	first := C.MakeLens(
		func(p [2]int) int { return p[0] },
		func(p [2]int, a int) [2]int { p[0] = a; return p },
	)
	laws := OT.AssertStrictLaws(t, EQ.FromStrictEquals[int](), EQ.FromStrictEquals[[2]int]())(LensAsOptional(first))
	for i := range 3 {
		assert.True(t, laws([2]int{i, 2 * i}, i+1, i+2))
	}
}
