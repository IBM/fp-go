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

package iooption_test

// Law tests pinning the directly written constructors to the delegation they
// replaced, so that the two cannot drift apart.

import (
	"errors"
	"testing"

	"github.com/IBM/fp-go/v2/io"
	"github.com/IBM/fp-go/v2/iooption"
	"github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

var errCtor = errors.New("ctor")

func TestCtorLaws(t *testing.T) {
	_ = errCtor
	want := io.Of(option.Of(42))()
	t.Run("Of", func(t *testing.T) { assert.Equal(t, want, iooption.Of(42)()) })
	t.Run("Some", func(t *testing.T) { assert.Equal(t, want, iooption.Some(42)()) })
	t.Run("MonadOf", func(t *testing.T) { assert.Equal(t, want, iooption.MonadOf(42)()) })
	t.Run("None", func(t *testing.T) { assert.Equal(t, io.Of(option.None[int]())(), iooption.None[int]()()) })
}
