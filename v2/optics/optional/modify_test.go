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
	"fmt"
	"strings"
	"testing"

	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/common"
	OT "github.com/IBM/fp-go/v2/optics/optional/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

// runesIso is an Iso[string, []rune] used to compose optionals with isos.
var runesIso = common.MakeIso(
	func(s string) []rune { return []rune(s) },
	func(r []rune) string { return string(r) },
)

func TestModify_Success(t *testing.T) {
	t.Run("modifies a present focus", func(t *testing.T) {
		assert.Equal(t, person{name: "ALICE"}, Modify[person](strings.ToUpper)(nameOptional)(person{name: "alice"}))
	})
}

func TestModify_EdgeCases(t *testing.T) {
	t.Run("returns the source when the focus is absent", func(t *testing.T) {
		assert.Equal(t, person{age: 3}, Modify[person](strings.ToUpper)(nameOptional)(person{age: 3}))
	})
}

func TestSet_Success(t *testing.T) {
	assert.Equal(t, person{name: "bob"}, Set[person]("bob")(nameOptional)(person{name: "alice"}))
	assert.Equal(t, person{}, Set[person]("bob")(nameOptional)(person{}))
}

func TestComposeIso_Success(t *testing.T) {
	o := ComposeIso[person](runesIso)(nameOptional)

	t.Run("focuses through the iso", func(t *testing.T) {
		assert.Equal(t, O.Some([]rune("alice")), o.GetOption(person{name: "alice"}))
		assert.Equal(t, person{name: "bob"}, o.Set([]rune("bob"))(person{name: "alice"}))
	})

	t.Run("is a no-op when the focus is absent", func(t *testing.T) {
		assert.Equal(t, O.None[[]rune](), o.GetOption(person{}))
		assert.Equal(t, person{}, o.Set([]rune("bob"))(person{}))
	})
}

func TestComposeIso_Laws(t *testing.T) {
	o := ComposeIso[person](common.IsoId[string]())(nameOptional)
	laws := OT.AssertStrictLaws[person, string](t, eqString, eqPerson)(o)
	for _, p := range []person{{}, {name: "alice"}} {
		assert.True(t, laws(p, "a", "b"))
	}
}

// ExampleModify demonstrates modifying the focus of an optional.
func ExampleModify() {
	upper := Modify[person](strings.ToUpper)(nameOptional)
	fmt.Println(upper(person{name: "alice"}).name)
	fmt.Println(upper(person{}).name == "")
	// Output:
	// ALICE
	// true
}

// ExampleSet demonstrates setting the focus of an optional in a pipeline.
func ExampleSet() {
	p := F.Pipe1(nameOptional, Set[person]("bob"))(person{name: "alice"})
	fmt.Println(p.name)
	// Output: bob
}

// ExampleComposeIso demonstrates composing an optional with an iso.
func ExampleComposeIso() {
	o := ComposeIso[person](runesIso)(nameOptional)
	fmt.Println(O.IsSome(o.GetOption(person{name: "alice"})))
	// Output: true
}
