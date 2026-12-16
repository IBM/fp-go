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

package cli

import (
	"os"

	F "github.com/IBM/fp-go/v2/function"
	C "github.com/urfave/cli/v3"
)

// IdentityCommand creates the command that generates the arity dependent helpers of Identity.
func IdentityCommand() *C.Command {
	return generatorCommand("identity", "generate code for Identity", "", false, func(f, _ *os.File, pkg string, count int) {
		writeImports(f, pkg, importsApplyTuple)
		arities(f, 1, count, generateSequences1(F.Identity[string], nil))
	})
}
