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
	osexec "os/exec"
	"testing"

	EX "github.com/IBM/fp-go/v2/exec"
	"github.com/stretchr/testify/assert"
)

func TestExec_Success(t *testing.T) {
	requireSh(t)
	t.Run("passes stdin and captures stdout and stderr", func(t *testing.T) {
		out, err := Exec(context.Background(), "sh", []string{"-c", "cat; echo err >&2"}, []byte("hello"))
		assert.NoError(t, err)
		assert.Equal(t, []byte("hello"), EX.StdOut(out))
		assert.Equal(t, []byte("err\n"), EX.StdErr(out))
	})
}

func TestExec_Failure(t *testing.T) {
	requireSh(t)
	t.Run("non zero exit wraps outputs into the error", func(t *testing.T) {
		out, err := Exec(context.Background(), "sh", []string{"-c", "echo out; echo bad >&2; exit 3"}, nil)
		assert.EqualError(t, err, "command execution of [sh][[-c echo out; echo bad >&2; exit 3]] failed, stdout [out\n], stderr [bad\n], cause [exit status 3]")
		assert.Equal(t, []byte("out\n"), EX.StdOut(out))
		assert.Equal(t, []byte("bad\n"), EX.StdErr(out))
	})

	t.Run("cancelled context fails", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := Exec(ctx, "sh", []string{"-c", "true"}, nil)
		assert.Error(t, err)
	})
}

func TestCommand_Success(t *testing.T) {
	t.Run("equals Exec with a background context", func(t *testing.T) {
		out, err := Command("cat", nil, []byte("data"))
		assert.NoError(t, err)
		assert.Equal(t, []byte("data"), EX.StdOut(out))
	})
}

func TestCommand_Failure(t *testing.T) {
	t.Run("unknown binary", func(t *testing.T) {
		_, err := Command("fp-go-does-not-exist", nil, nil)
		assert.ErrorContains(t, err, "command execution of [fp-go-does-not-exist][[]] failed")
	})
}

func requireSh(t *testing.T) {
	t.Helper()
	if _, err := osexec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}
}
