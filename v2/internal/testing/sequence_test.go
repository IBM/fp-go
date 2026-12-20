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

package testing_test

import (
	"fmt"
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	TST "github.com/IBM/fp-go/v2/internal/testing"
	O "github.com/IBM/fp-go/v2/option"
)

func TestSequenceArrayTest_Success(t *testing.T) {
	s := TST.SequenceArrayTest(
		O.FromStrictEquals[bool](),
		O.Pointed[string](),
		O.Pointed[bool](),
		O.Functor[[]string, bool](),
		O.SequenceArray[string],
	)
	for i := range 4 {
		t.Run(fmt.Sprintf("count %d", i), s(i))
	}
}

func TestSequenceArrayErrorTest_Success(t *testing.T) {
	s := TST.SequenceArrayErrorTest(
		E.FromStrictEquals[error, bool](),
		E.Left[string, error],
		E.Left[bool, error],
		E.Pointed[error, string](),
		E.Pointed[error, bool](),
		E.Functor[error, []string, bool](),
		E.SequenceArray[error, string],
	)
	for i := 1; i < 4; i++ {
		t.Run(fmt.Sprintf("count %d", i), s(i))
	}
}

func TestSequenceRecordTest_Success(t *testing.T) {
	s := TST.SequenceRecordTest(
		O.FromStrictEquals[bool](),
		O.Pointed[string](),
		O.Pointed[bool](),
		O.Functor[map[string]string, bool](),
		O.SequenceRecord[string, string],
	)
	for i := range 4 {
		t.Run(fmt.Sprintf("count %d", i), s(i))
	}
}
