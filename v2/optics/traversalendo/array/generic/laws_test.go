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

package generic

import (
	"slices"
	"strings"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	"github.com/IBM/fp-go/v2/identity"
	TT "github.com/IBM/fp-go/v2/optics/traversal/testing"
	TEG "github.com/IBM/fp-go/v2/optics/traversalendo/generic"
	S "github.com/IBM/fp-go/v2/string"
	"github.com/stretchr/testify/assert"
)

func toIdentity[S, A any](trv Traversal[S, A, Endomorphism[S], A]) func(func(A) A) func(S) S {
	return TEG.ToTraversal[A, A, S, Endomorphism[S], S](identity.Map[Endomorphism[S], S])(trv)
}

func TestFromArrayLens_Laws(t *testing.T) {
	eqBasket := EQ.FromEquals(func(l, r basket) bool { return l.owner == r.owner && slices.Equal(l.items, r.items) })
	laws := TT.AssertLaws[basket, string](t, eqBasket)(toIdentity(fromArrayLensIdentity[basket, string]()(itemsLens())))
	for _, b := range []basket{{}, {owner: "o", items: []string{"a", "b"}}} {
		assert.True(t, laws(b, strings.ToUpper, S.Append("!")))
	}
}
