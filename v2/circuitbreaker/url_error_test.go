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

package circuitbreaker

import (
	"errors"
	"net/url"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShouldOpenCircuit_URLErrorRecursion(t *testing.T) {
	t.Run("url error wrapping a plain error does not open", func(t *testing.T) {
		err := &url.Error{Op: "Get", URL: "http://x", Err: errors.New("plain")}
		assert.False(t, shouldOpenCircuit(err))
	})

	t.Run("url error wrapping an infrastructure error opens", func(t *testing.T) {
		err := &url.Error{Op: "Get", URL: "http://x", Err: syscall.ECONNREFUSED}
		assert.True(t, shouldOpenCircuit(err))
	})
}
