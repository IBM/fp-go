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

package builder

import (
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	C "github.com/IBM/fp-go/v2/internal/common"
	OT "github.com/IBM/fp-go/v2/optics/optional/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type config struct {
	port string
}

var (
	portLens = C.MakeLensWithName(
		func(c config) string { return c.port },
		func(c config, p string) config { c.port = p; return c },
		"Config.Port",
	)
	intPrism = C.MakePrismWithName(
		O.FromValidation(func(s string) (int, bool) { n, err := strconv.Atoi(s); return n, err == nil }),
		strconv.Itoa,
		"Int",
	)
)

func TestMakeBuilder_Success(t *testing.T) {
	b := MakeBuilder(F.Flow2(portLens.Get, O.Some[string]), portLens.Set, "b")
	assert.Equal(t, "b", b.name)
	assert.Equal(t, O.Some("8080"), b.GetOption(config{port: "8080"}))
	assert.Equal(t, config{port: "1"}, b.Set("1")(config{port: "2"}))
}

func TestComposeLensPrism_Success(t *testing.T) {
	b := ComposeLensPrism[config](intPrism)(portLens)
	assert.Equal(t, "Compose[Config.Port -> Int]", b.name)
	assert.Equal(t, O.Some(8080), b.GetOption(config{port: "8080"}))
	assert.Equal(t, config{port: "42"}, b.Set(42)(config{port: "8080"}))
}

func TestComposeLensPrism_Failure(t *testing.T) {
	b := ComposeLensPrism[config](intPrism)(portLens)
	assert.Equal(t, O.None[int](), b.GetOption(config{port: "abc"}))
	// the setter always writes through the lens, even if the focus is absent
	assert.Equal(t, config{port: "1"}, b.Set(1)(config{port: "abc"}))
}

func TestComposeLensPrism_Laws(t *testing.T) {
	b := ComposeLensPrism[config](intPrism)(portLens)
	laws := OT.AssertLaws(t, EQ.FromStrictEquals[int](), EQ.FromStrictEquals[config]())(C.MakeOptionalCurried(b.GetOption, b.Set))
	for _, s := range []config{{port: "8080"}, {port: "abc"}, {port: "0"}} {
		assert.True(t, laws(s, 1, 2))
	}
}

func TestComposeLensPrism_Integration(t *testing.T) {
	t.Run("differs from the lawful Optional composition only on mismatch", func(t *testing.T) {
		b := ComposeLensPrism[config](intPrism)(portLens)
		o := C.LensComposePrism[config](intPrism)(portLens)
		for _, s := range []config{{port: "8080"}, {port: "abc"}} {
			assert.Equal(t, o.GetOption(s), b.GetOption(s))
		}
		assert.Equal(t, o.Set(1)(config{port: "8080"}), b.Set(1)(config{port: "8080"}))
		// the Optional is a no-op on mismatch, the Builder writes
		assert.Equal(t, config{port: "abc"}, o.Set(1)(config{port: "abc"}))
		assert.Equal(t, config{port: "1"}, b.Set(1)(config{port: "abc"}))
	})
}
