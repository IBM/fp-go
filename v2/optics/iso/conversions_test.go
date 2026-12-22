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

package iso

import (
	"fmt"
	"strconv"
	"testing"

	C "github.com/IBM/fp-go/v2/internal/common"
	N "github.com/IBM/fp-go/v2/number"
	OT "github.com/IBM/fp-go/v2/optics/optional/testing"
	PT "github.com/IBM/fp-go/v2/optics/prism/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

// positive is an Optional[int, int] that focuses on positive numbers.
var positive = C.OptionalFromPredicate[int](N.MoreThan(0))(
	func(n int) int { return n },
	func(_ int, n int) int { return n },
)

func TestAsPrism_Success(t *testing.T) {
	t.Run("always matches", func(t *testing.T) {
		p := AsPrism(Add(1))
		assert.Equal(t, O.Some(3), p.GetOption(2))
		assert.Equal(t, 1, p.ReverseGet(2))
	})

	t.Run("satisfies the prism laws", func(t *testing.T) {
		laws := PT.AssertLaws[int, int](t, strictEq[int](), strictEq[int]())(AsPrism(Add(1)))
		for _, v := range []int{-1, 0, 7} {
			assert.True(t, laws(v, v))
		}
	})
}

func TestAsOptional_Success(t *testing.T) {
	t.Run("always matches", func(t *testing.T) {
		o := AsOptional(Add(1))
		assert.Equal(t, O.Some(3), o.GetOption(2))
		assert.Equal(t, 1, o.Set(2)(10))
	})

	t.Run("satisfies the strict optional laws", func(t *testing.T) {
		laws := OT.AssertStrictLaws[int, int](t, strictEq[int](), strictEq[int]())(AsOptional(Add(1)))
		for _, v := range []int{-1, 0, 7} {
			assert.True(t, laws(v, 1, 2))
		}
	})
}

func TestComposeOptional_Success(t *testing.T) {
	// int ↔ string, then the string must be a positive number
	parsed := C.MakeIso(strconv.Itoa, func(s string) int { n, _ := strconv.Atoi(s); return n })
	o := ComposeOptional[string](positive)(Reverse(parsed))

	t.Run("focuses through the iso", func(t *testing.T) {
		assert.Equal(t, O.Some(5), o.GetOption("5"))
		assert.Equal(t, "8", o.Set(8)("5"))
	})

	t.Run("is a no-op when the optional does not match", func(t *testing.T) {
		assert.Equal(t, O.None[int](), o.GetOption("-5"))
		assert.Equal(t, "-5", o.Set(8)("-5"))
	})

	t.Run("satisfies the strict optional laws", func(t *testing.T) {
		laws := OT.AssertStrictLaws[string, int](t, strictEq[int](), strictEq[string]())(o)
		for _, s := range []string{"-5", "0", "5"} {
			assert.True(t, laws(s, 1, 2))
		}
	})
}

func TestIsoComposeIso_Integration(t *testing.T) {
	t.Run("PrismComposeIso agrees with ComposePrism on AsPrism", func(t *testing.T) {
		viaIso := C.PrismComposeIso[int](Add(1))(C.PrismId[int]())
		viaPrism := C.PrismComposePrism[int](AsPrism(Add(1)))(C.PrismId[int]())
		for _, v := range []int{-1, 0, 7} {
			assert.Equal(t, viaPrism.GetOption(v), viaIso.GetOption(v))
			assert.Equal(t, viaPrism.ReverseGet(v), viaIso.ReverseGet(v))
		}
	})
}

// ExampleAsPrism demonstrates that every iso is a prism that always matches.
func ExampleAsPrism() {
	p := AsPrism(Add(1))
	fmt.Println(p.GetOption(2))
	fmt.Println(p.ReverseGet(2))
	// Output:
	// Some[int](3)
	// 1
}

// ExampleAsOptional demonstrates that every iso is an optional that always matches.
func ExampleAsOptional() {
	o := AsOptional(Add(1))
	fmt.Println(o.GetOption(2))
	fmt.Println(o.Set(2)(10))
	// Output:
	// Some[int](3)
	// 1
}

// ExampleComposeOptional demonstrates composing an iso with an optional.
func ExampleComposeOptional() {
	o := ComposeOptional[int](positive)(Add(1))
	fmt.Println(o.GetOption(2))
	fmt.Println(o.GetOption(-5))
	// Output:
	// Some[int](3)
	// None[int]
}
