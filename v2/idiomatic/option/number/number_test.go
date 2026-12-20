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

package number

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAtoi_Success(t *testing.T) {
	n, ok := Atoi("42")
	assert.True(t, ok)
	assert.Equal(t, 42, n)
}

func TestAtoi_Failure(t *testing.T) {
	for _, s := range []string{"abc", "", "1.5"} {
		_, ok := Atoi(s)
		assert.False(t, ok, s)
	}
}

func TestItoa_Success(t *testing.T) {
	for _, n := range []int{0, -10, 42} {
		s, ok := Itoa(n)
		assert.True(t, ok)
		back, bok := Atoi(s)
		assert.True(t, bok)
		assert.Equal(t, n, back)
	}
}

// ExampleAtoi demonstrates parsing a string into an Option of int.
func ExampleAtoi() {
	fmt.Println(Atoi("42"))
	_, ok := Atoi("abc")
	fmt.Println(ok)
	// Output:
	// 42 true
	// false
}

// ExampleItoa demonstrates converting an int into an Option of string.
func ExampleItoa() {
	fmt.Println(Itoa(42))
	// Output: 42 true
}
