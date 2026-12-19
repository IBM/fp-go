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

	E "github.com/IBM/fp-go/v2/either"
	"github.com/IBM/fp-go/v2/exec"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/stretchr/testify/assert"
)

func TestCommand_Success(t *testing.T) {
	t.Run("passes stdin and returns stdout", func(t *testing.T) {
		F.Pipe1(
			Command("cat")(nil)([]byte("hello")),
			E.Fold(
				func(e error) F.Void { t.Fatal(e); return F.VOID },
				func(out exec.CommandOutput) F.Void {
					assert.Equal(t, []byte("hello"), exec.StdOut(out))
					return F.VOID
				},
			),
		)
	})
}

func TestCommand_Failure(t *testing.T) {
	t.Run("non zero exit yields Left", func(t *testing.T) {
		res := Command("sh")([]string{"-c", "exit 1"})(nil)
		assert.True(t, E.IsLeft(res))
	})

	t.Run("unknown binary yields Left", func(t *testing.T) {
		assert.True(t, E.IsLeft(Command("fp-go-does-not-exist")(nil)(nil)))
	})
}
