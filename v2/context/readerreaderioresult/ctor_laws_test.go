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

package readerreaderioresult_test

// Law tests pinning the directly written constructors to the delegation they
// replaced, so that the two cannot drift apart.

import (
	"context"
	"errors"
	"testing"

	RRIOR "github.com/IBM/fp-go/v2/context/readerreaderioresult"
	RRIOE "github.com/IBM/fp-go/v2/readerreaderioeither"
	"github.com/stretchr/testify/assert"
)

var errCtor = errors.New("ctor")

func TestCtorLaws(t *testing.T) {
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, ctx := range []context.Context{t.Context(), cancelled} {
		assert.Equal(t, RRIOE.Left[string, context.Context, int](errCtor)("r")(ctx)(), RRIOR.Left[string, int](errCtor)("r")(ctx)())
		assert.Equal(t, RRIOE.Right[string, context.Context, error](42)("r")(ctx)(), RRIOR.Right[string](42)("r")(ctx)())
		assert.Equal(t, RRIOE.Of[string, context.Context, error](42)("r")(ctx)(), RRIOR.Of[string](42)("r")(ctx)())
	}
}
