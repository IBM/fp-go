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
	"fmt"
	"os"

	C "github.com/urfave/cli/v3"
)

func nonGenericIOOption(param string) string {
	return fmt.Sprintf("IOOption[%s]", param)
}

// IOOptionCommand creates the command that generates the arity dependent helpers of IOOption.
func IOOptionCommand() *C.Command {
	return generatorCommand("iooption", "generate code for IOOption", "", false, func(f, _ *os.File, pkg string, count int) {
		writeImports(f, pkg, importsTupleApply)
		arities(f, 1, count, generateGenericSequences(nonGenericIOOption, nil))
	})
}
