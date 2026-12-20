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
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	OT "github.com/IBM/fp-go/v2/optics/optional/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func TestCompose_Laws(t *testing.T) {
	eqInner := EQ.FromEquals(func(l, r *Inner) bool { return *l == *r })
	eqState := O.Eq(eqInner)
	laws := OT.AssertStrictLaws(t, EQ.FromStrictEquals[int](), eqState)(makeLensAComposed())
	for _, s := range []State{O.None[*Inner](), O.Of(&Inner{A: 1}), O.Of(&Inner{A: 7})} {
		assert.True(t, laws(s, 10, 20))
	}
}
