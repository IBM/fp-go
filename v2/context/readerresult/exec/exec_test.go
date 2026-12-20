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
	"context"
	"testing"

	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

func TestCommand_Failure(t *testing.T) {
	// a non-existent command yields an error
	res := Command("fp-go-command-that-does-not-exist")(nil)(nil)(t.Context())
	assert.True(t, result.IsLeft(res))
}

func TestCommand_EdgeCases(t *testing.T) {
	// construction is lazy and a cancelled context prevents execution
	rr := Command("fp-go-command-that-does-not-exist")([]string{"a"})([]byte("in"))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	assert.True(t, result.IsLeft(rr(ctx)))
}
