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

package prism

import (
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	OPT "github.com/IBM/fp-go/v2/optics/optional"
	OT "github.com/IBM/fp-go/v2/optics/optional/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

func TestAsOptional_Laws(t *testing.T) {
	eqResult := EQ.FromEquals(func(l, r Result) bool { return l == r })
	laws := OT.AssertStrictLaws(t, EQ.FromStrictEquals[int](), eqResult)(AsOptional(makeSuccessPrism()))
	for _, r := range []Result{Success{Value: 1}, Failure{Error: "e"}} {
		assert.True(t, laws(r, 10, 20))
	}
}

func TestSome_Laws(t *testing.T) {
	eqConfig := EQ.FromEquals(func(l, r Config) bool { return l == r })
	laws := OT.AssertStrictLaws(t, EQ.FromStrictEquals[int](), eqConfig)(Some(makeTimeoutOptional()))
	for _, c := range []Config{{}, {Timeout: O.Of(1)}, {Timeout: O.Of(2), Retries: O.Of(3)}} {
		assert.True(t, laws(c, 10, 20))
	}
}

func TestCompose_Laws(t *testing.T) {
	eqConfig := EQ.FromEquals(func(l, r Config) bool { return l == r })
	o := F.Pipe1(makeTimeoutOptional(), Compose[Config](PrismSome[int]()))
	laws := OT.AssertStrictLaws(t, EQ.FromStrictEquals[int](), eqConfig)(o)
	for _, c := range []Config{{}, {Timeout: O.Of(1)}} {
		assert.True(t, laws(c, 10, 20))
	}
}

func TestPrismSome_Laws(t *testing.T) {
	eqOpt := O.Eq(EQ.FromStrictEquals[int]())
	laws := OT.AssertStrictLaws(t, EQ.FromStrictEquals[int](), eqOpt)(F.Pipe1(OPT.Id[O.Option[int]](), Compose[O.Option[int]](PrismSome[int]())))
	for _, s := range []O.Option[int]{O.None[int](), O.Of(1)} {
		assert.True(t, laws(s, 10, 20))
	}
}
