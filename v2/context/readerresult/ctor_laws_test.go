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

package readerresult_test

// Law tests pinning the directly written constructors to the delegation they
// replaced, so that the two cannot drift apart.

import (
	"context"
	"errors"
	"testing"

	RR "github.com/IBM/fp-go/v2/context/readerresult"
	"github.com/IBM/fp-go/v2/readereither"
	"github.com/stretchr/testify/assert"
)

var errCtor = errors.New("ctor")

func TestCtorLaws(t *testing.T) {
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, ctx := range []context.Context{t.Context(), cancelled} {
		assert.Equal(t, readereither.Left[context.Context, int](errCtor)(ctx), RR.Left[int](errCtor)(ctx))
		assert.Equal(t, readereither.Right[context.Context, error](42)(ctx), RR.Right(42)(ctx))
		assert.Equal(t, readereither.Of[context.Context, error](42)(ctx), RR.Of(42)(ctx))
	}
}
