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

// diSignature renders the signature of name<i> up to the function parameter f,
// with lead as the parameters in front of the dependencies.
func diSignature(name string, i int, lead string) string {
	types := seq("T%d", ", ", 1, i)
	return fmt.Sprintf("func %s%d[%s any, R any](\n%s%s  f func(%s) IOE.IOEither[error, R]", name, i, types, lead, seq("  d%[1]d Dependency[T%[1]d],\n", "", 1, i), types)
}

func generateMakeProvider(f *os.File, i int) {
	fmt.Fprintf(f, "\n// MakeProvider%[1]d creates a [DIE.Provider] for an [InjectionToken] from a function with %[1]d dependencies\n", i)
	fmt.Fprintf(f, "%s,\n) DIE.Provider {\n", diSignature("MakeProvider", i, "  token InjectionToken[R],\n"))
	fmt.Fprintf(f, "  return DIE.MakeProvider(\n    token,\n    MakeProviderFactory%d(\n%s      f,\n  ))\n}\n", i, seq("      d%d,\n", "", 1, i))
}

func generateMakeTokenWithDefault(f *os.File, i int) {
	fmt.Fprintf(f, "\n// MakeTokenWithDefault%[1]d creates an [InjectionToken] with a default implementation with %[1]d dependencies\n", i)
	fmt.Fprintf(f, "%s,\n) InjectionToken[R] {\n", diSignature("MakeTokenWithDefault", i, "  name string,\n"))
	fmt.Fprintf(f, "  return MakeTokenWithDefault[R](name, MakeProviderFactory%d(\n%s    f,\n  ))\n}\n", i, seq("    d%d,\n", "", 1, i))
}

func generateMakeProviderFactory(f *os.File, i int) {
	deps := seq("      d%d,\n", "", 1, i)
	fmt.Fprintf(f, "\n// MakeProviderFactory%[1]d creates a [DIE.ProviderFactory] from a function with %[1]d arguments and %[1]d dependencies\n", i)
	fmt.Fprintf(f, "%s,\n) DIE.ProviderFactory {\n", diSignature("MakeProviderFactory", i, ""))
	fmt.Fprintf(f, "  return DIE.MakeProviderFactory(\n    A.From[DIE.Dependency](\n%s    ),\n", deps)
	fmt.Fprintf(f, "    eraseProviderFactory%d(\n%s      f,\n    ),\n  )\n}\n", i, deps)
}

func generateEraseProviderFactory(f *os.File, i int) {
	fmt.Fprintf(f, "\n// eraseProviderFactory%[1]d creates a function that takes a variadic number of untyped arguments and from a function of %[1]d strongly typed arguments and %[1]d dependencies\n", i)
	fmt.Fprintf(f, "%s) func(params ...any) IOE.IOEither[error, any] {\n", diSignature("eraseProviderFactory", i, ""))
	fmt.Fprintf(f, "  ft := eraseTuple(T.Tupled%d(f))\n", i)
	fmt.Fprint(f, seqBy("", 1, i, func(j int) string {
		return fmt.Sprintf("  t%[1]d := lookupAt[T%[1]d](%[2]d, d%[1]d)\n", j, j-1)
	}))
	fmt.Fprintf(f, "  return func(params ...any) IOE.IOEither[error, any] {\n    return ft(E.SequenceT%d(\n", i)
	fmt.Fprintf(f, "%s    ))\n  }\n}\n", seq("      t%d(params),\n", "", 1, i))
}

// DICommand creates the command that generates the arity dependent helpers of the dependency injection package.
func DICommand() *C.Command {
	return generatorCommand("di", "generate code for the dependency injection package", "", false, func(f, _ *os.File, pkg string, count int) {
		writeImports(f, pkg, `
import (
	E "github.com/IBM/fp-go/v2/either"
	IOE "github.com/IBM/fp-go/v2/ioeither"
	T "github.com/IBM/fp-go/v2/tuple"
	A "github.com/IBM/fp-go/v2/array"
	DIE "github.com/IBM/fp-go/v2/di/erasure"
)
`)
		arities(f, 1, count, generateEraseProviderFactory, generateMakeProviderFactory, generateMakeTokenWithDefault, generateMakeProvider)
	})
}
