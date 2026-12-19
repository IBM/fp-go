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

package exec

import (
	"testing"

	P "github.com/IBM/fp-go/v2/pair"
	"github.com/stretchr/testify/assert"
)

func TestCommandOutput_Success(t *testing.T) {
	t.Run("StdOut and StdErr access the components", func(t *testing.T) {
		out := P.MakePair([]byte("out"), []byte("err"))
		assert.Equal(t, []byte("out"), StdOut(out))
		assert.Equal(t, []byte("err"), StdErr(out))
	})
}

func TestCommandOutput_EdgeCases(t *testing.T) {
	t.Run("empty output", func(t *testing.T) {
		out := P.MakePair[[]byte, []byte](nil, nil)
		assert.Nil(t, StdOut(out))
		assert.Nil(t, StdErr(out))
	})
}
