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

// readerContext describes the context parameter shared by the generators of
// the reader based packages.
type readerContext struct {
	// ctx is the type of the context parameter
	ctx string
	// typeParams are the trailing type parameters
	typeParams string
	// readerType is the non generic result type
	readerType string
}

// writeEitherize writes Eitherize<i> to f, delegating to the generic package,
// and the signature of the generic Eitherize<i> followed by genericBody to fg.
func (rc readerContext) writeEitherize(f, fg *os.File, i int, doc, genericDoc, genericBody string) {
	types, args := seq("T%d", ", ", 0, i-1), seq(", T%d", "", 0, i-1)
	fmt.Fprint(f, doc)
	fmt.Fprintf(f, "func Eitherize%d[F ~func(%s%s) (R, error)%s, %s any](f F) func(%s) %s {\n", i, rc.ctx, args, args, rc.typeParams, types, rc.readerType)
	fmt.Fprintf(f, "  return G.Eitherize%d[%s](f)\n}\n", i, rc.readerType)

	fmt.Fprint(fg, genericDoc)
	fmt.Fprintf(fg, "func Eitherize%d[GRA ~func(%s) GIOA, F ~func(%s%s) (R, error), GIOA ~func() E.Either[error, R]%s, %s any](f F) func(%s) GRA {\n", i, rc.ctx, rc.ctx, args, args, rc.typeParams, types)
	fmt.Fprint(fg, genericBody)
}

// writeUneitherize writes Uneitherize<i> to f, delegating to the generic
// package, and the generic Uneitherize<i> to fg.
func (rc readerContext) writeUneitherize(f, fg *os.File, i int, doc, genericDoc string) {
	types, args := seq("T%d", ", ", 0, i-1), seq(", T%d", "", 0, i-1)
	fmt.Fprint(f, doc)
	fmt.Fprintf(f, "func Uneitherize%d[F ~func(%s) %s%s, %s any](f F) func(%s%s) (R, error) {\n", i, types, rc.readerType, args, rc.typeParams, rc.ctx, args)
	fmt.Fprintf(f, "  return G.Uneitherize%d[%s, func(%s%s)(R, error)](f)\n}\n", i, rc.readerType, rc.ctx, args)

	fmt.Fprint(fg, genericDoc)
	fmt.Fprintf(fg, "func Uneitherize%d[GRA ~func(%s) GIOA, F ~func(%s%s) (R, error), GIOA ~func() E.Either[error, R]%s, %s any](f func(%s) GRA) F {\n", i, rc.ctx, rc.ctx, args, args, rc.typeParams, types)
	fmt.Fprintf(fg, "  return func(c %s%s) (R, error) {\n", rc.ctx, seq(", t%[1]d T%[1]d", "", 0, i-1))
	fmt.Fprintf(fg, "    return E.UnwrapError(f(%s)(c)())\n  }\n}\n", seq("t%d", ", ", 0, i-1))
}

var readerIOEitherContext = readerContext{ctx: "C", typeParams: "C, R", readerType: "ReaderIOEither[C, error, R]"}

func generateReaderIOEitherFrom(f, fg *os.File, i int) {
	types, args := seq("T%d", ", ", 0, i-1), seq(", T%d", "", 0, i-1)
	// non generic version
	fmt.Fprintf(f, "\n// From%d converts a function with %d parameters returning a tuple into a function with %d parameters returning a [ReaderIOEither[R]]\n// The first parameter is considered to be the context [C].\n", i, i+1, i)
	fmt.Fprintf(f, "func From%d[F ~func(C%s) func() (R, error)%s, C, R any](f F) func(%s) ReaderIOEither[C, error, R] {\n", i, args, args, types)
	fmt.Fprintf(f, "  return G.From%d[ReaderIOEither[C, error, R]](f)\n}\n", i)

	// generic version
	fmt.Fprintf(fg, "\n// From%d converts a function with %d parameters returning a tuple into a function with %d parameters returning a [GRA]\n// The first parameter is considerd to be the context [C].\n", i, i+1, i)
	fmt.Fprintf(fg, "func From%d[GRA ~func(C) GIOA, F ~func(C%s) func() (R, error), GIOA ~func() E.Either[error, R]%s, C, R any](f F) func(%s) GRA {\n", i, args, args, types)
	fmt.Fprintf(fg, "  return RD.From%d[GRA](func(r C%s) GIOA {\n", i, seq(", t%[1]d T%[1]d", "", 0, i-1))
	fmt.Fprintf(fg, "    return E.Eitherize0(f(r%s))\n  })\n}\n", seq(", t%d", "", 0, i-1))
}

func generateReaderIOEitherEitherize(f, fg *os.File, i int) {
	readerIOEitherContext.writeEitherize(f, fg, i,
		fmt.Sprintf("\n// Eitherize%d converts a function with %d parameters returning a tuple into a function with %d parameters returning a [ReaderIOEither[C, error, R]]\n// The first parameter is considered to be the context [C].\n", i, i+1, i),
		fmt.Sprintf("\n// Eitherize%[1]d converts a function with %[1]d parameters returning a tuple into a function with %[1]d parameters returning a [GRA]\n// The first parameter is considered to be the context [C].\n", i),
		fmt.Sprintf("  return From%d[GRA](func(r C%s) func() (R, error) {\n    return func() (R, error) {\n      return f(r%s)\n    }})\n}\n", i, seq(", t%[1]d T%[1]d", "", 0, i-1), seq(", t%d", "", 0, i-1)),
	)
}

func generateReaderIOEitherUneitherize(f, fg *os.File, i int) {
	readerIOEitherContext.writeUneitherize(f, fg, i,
		fmt.Sprintf("\n// Uneitherize%d converts a function with %d parameters returning a [ReaderIOEither[C, error, R]] into a function with %d parameters returning a tuple.\n// The first parameter is considered to be the context [C].\n", i, i+1, i),
		fmt.Sprintf("\n// Uneitherize%[1]d converts a function with %[1]d parameters returning a [GRA] into a function with %[1]d parameters returning a tuple.\n// The first parameter is considered to be the context [C].\n", i),
	)
}

// ReaderIOEitherCommand creates the command that generates the arity dependent helpers of ReaderIOEither.
func ReaderIOEitherCommand() *C.Command {
	return generatorCommand("readerioeither", "generate code for ReaderIOEither", "", true, func(f, fg *os.File, pkg string, count int) {
		writeImports(f, pkg, fmt.Sprintf(importsGeneric, pkg))
		writeGenericImports(fg, `
import (
	E "github.com/IBM/fp-go/v2/either"
	RD "github.com/IBM/fp-go/v2/reader/generic"
)
`)
		for i := 0; i <= count; i++ {
			generateReaderIOEitherFrom(f, fg, i)
			generateReaderIOEitherEitherize(f, fg, i)
			generateReaderIOEitherUneitherize(f, fg, i)
		}
	})
}
