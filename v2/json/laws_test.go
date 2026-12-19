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

package json

import (
	"testing"

	E "github.com/IBM/fp-go/v2/either"
	F "github.com/IBM/fp-go/v2/function"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type lawItem struct {
	Name  string            `json:"name"`
	Tags  []string          `json:"tags"`
	Attrs map[string]int    `json:"attrs"`
	Next  *lawItem          `json:"next,omitempty"`
	Meta  map[string]string `json:"meta,omitempty"`
}

var lawItems = []lawItem{
	{},
	{Name: "a", Tags: []string{"x", "y"}, Attrs: map[string]int{"k": 1}},
	{Name: "nested", Tags: []string{}, Attrs: map[string]int{}, Next: &lawItem{Name: "inner"}},
	{Name: "unicode äöü \u2603 \"quoted\"", Meta: map[string]string{"<html>": "&"}},
}

// TestMarshalUnmarshal_RoundTripLaw checks that decoding an encoded value yields the original value.
func TestMarshalUnmarshal_RoundTripLaw(t *testing.T) {
	for _, item := range lawItems {
		assert.Equal(t, E.Of[error](item), F.Pipe2(item, Marshal[lawItem], E.Chain(Unmarshal[lawItem])))
		assert.Equal(t, E.Of[error](item), F.Pipe2(item, MarshalIndent[lawItem], E.Chain(Unmarshal[lawItem])))
	}
}

// TestUnmarshalMarshal_RoundTripLaw checks that re-encoding a decoded canonical document yields the same bytes.
func TestUnmarshalMarshal_RoundTripLaw(t *testing.T) {
	for _, item := range lawItems {
		data := F.Pipe1(Marshal(item), E.Fold(
			func(e error) []byte { t.Fatal(e); return nil },
			F.Identity[[]byte],
		))
		assert.Equal(t, E.Of[error](data), F.Pipe2(data, Unmarshal[lawItem], E.Chain(Marshal[lawItem])))
	}
}

// TestToTypeE_IdentityLaw checks that converting a value into its own type is the identity.
func TestToTypeE_IdentityLaw(t *testing.T) {
	for _, item := range lawItems {
		assert.Equal(t, E.Of[error](item), ToTypeE[lawItem](item))
		assert.Equal(t, O.Of(item), ToTypeO[lawItem](item))
	}
}

func TestMarshalIndent_Success(t *testing.T) {
	t.Run("indents with two spaces and no prefix", func(t *testing.T) {
		assert.Equal(t,
			E.Of[error]([]byte("{\n  \"name\": \"a\",\n  \"tags\": [\n    \"x\"\n  ],\n  \"attrs\": null\n}")),
			MarshalIndent(lawItem{Name: "a", Tags: []string{"x"}}),
		)
	})

	t.Run("scalars are not indented", func(t *testing.T) {
		assert.Equal(t, E.Of[error]([]byte("42")), MarshalIndent(42))
	})
}

func TestMarshalIndent_Failure(t *testing.T) {
	t.Run("unsupported values yield an error", func(t *testing.T) {
		assert.True(t, E.IsLeft(MarshalIndent(make(chan int))))
		assert.True(t, E.IsLeft(MarshalIndent(func() {})))
	})
}
