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

func optionHKT(typeA string) string {
	return fmt.Sprintf("Option[%s]", typeA)
}

func generateOptionize(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Optionize%[1]d converts a function with %[1]d parameters returning a tuple of a return value R and a boolean into a function with %[1]d parameters returning an Option[R]\n", i)
	writeLift(f, "Optionize", i, "(R, bool)", "Option[R]", "optionize(func() (R, bool) {\n      return f(%s)\n    })")
}

func generateUnoptionize(f *os.File, i int) {
	fmt.Fprintf(f, "\n// Unoptionize%[1]d converts a function with %[1]d parameters returning a tuple of a return value R and a boolean into a function with %[1]d parameters returning an Option[R]\n", i)
	writeLift(f, "Unoptionize", i, "Option[R]", "(R, bool)", "Unwrap(f(%s))")
}

// OptionCommand creates the command that generates the arity dependent helpers of Option.
func OptionCommand() *C.Command {
	return generatorCommand("option", "generate code for Option", "", false, func(f, _ *os.File, pkg string, count int) {
		writeImports(f, pkg, importsApplyTuple)
		// print out some helpers
		fmt.Fprint(f, `// optionize converts a nullary function to an option
func optionize[R any](f func() (R, bool)) Option[R] {
	if r, ok := f(); ok {
		return Some(r)
	}
	return None[R]()
}
`)
		// zero level functions
		arities(f, 0, 0, generateOptionize, generateUnoptionize)
		arities(f, 1, count, generateOptionize, generateUnoptionize, generateSequences1(optionHKT, nil))
	})
}
