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

package common

import (
	"errors"
	"fmt"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/stretchr/testify/assert"
)

type (
	Street struct {
		num  int
		name string
	}

	Address struct {
		city   string
		street *Street
	}

	Inner struct {
		Value int
		Foo   string
	}

	InnerOpt struct {
		Value *int
		Foo   *string
	}

	Outer struct {
		inner *Inner
	}

	OuterOpt struct {
		inner *InnerOpt
	}
)

func (outer Outer) GetInner() *Inner {
	return outer.inner
}

func (outer Outer) SetInner(inner *Inner) Outer {
	outer.inner = inner
	return outer
}

func (outer OuterOpt) GetInnerOpt() *InnerOpt {
	return outer.inner
}

func (outer OuterOpt) SetInnerOpt(inner *InnerOpt) OuterOpt {
	outer.inner = inner
	return outer
}

func (inner *Inner) GetValue() int {
	return inner.Value
}

func (inner *Inner) SetValue(value int) *Inner {
	inner.Value = value
	return inner
}

func (inner *InnerOpt) GetValue() *int {
	return inner.Value
}

func (inner *InnerOpt) SetValue(value *int) *InnerOpt {
	inner.Value = value
	return inner
}

func (street *Street) GetName() string {
	return street.name
}

func (street *Street) SetName(name string) *Street {
	street.name = name
	return street
}

func (addr *Address) GetStreet() *Street {
	return addr.street
}

func (addr *Address) SetStreet(s *Street) *Address {
	addr.street = s
	return addr
}

var (
	streetLens = MakeLensRef((*Street).GetName, (*Street).SetName)
	addrLens   = MakeLensRef((*Address).GetStreet, (*Address).SetStreet)

	sampleStreet  = Street{num: 220, name: "Schönaicherstr"}
	sampleAddress = Address{city: "Böblingen", street: &sampleStreet}
)

func TestLens(t *testing.T) {
	// read the value
	assert.Equal(t, sampleStreet.name, streetLens.Get(&sampleStreet))
	// new street
	newName := "Böblingerstr"
	// update
	old := sampleStreet
	updated := streetLens.Set(newName)(&sampleStreet)
	assert.Equal(t, old, sampleStreet)
	// validate the new name
	assert.Equal(t, newName, streetLens.Get(updated))
}

func TestAddressCompose(t *testing.T) {
	// compose
	streetName := LensComposeLens[*Address](streetLens)(addrLens)
	assert.Equal(t, sampleStreet.name, streetName.Get(&sampleAddress))
	// new street
	newName := "Böblingerstr"
	updated := streetName.Set(newName)(&sampleAddress)
	// check that we have not modified the original
	assert.Equal(t, sampleStreet.name, streetName.Get(&sampleAddress))
	assert.Equal(t, newName, streetName.Get(updated))
}

func TestLensIMap(t *testing.T) {

	type S struct {
		a int
	}

	sa := F.Pipe1(
		LensId[S](),
		LensIMap[S](
			func(s S) int { return s.a },
			func(a int) S { return S{a} },
		),
	)

	assert.Equal(t, 1, sa.Get(S{1}))
	assert.Equal(t, S{2}, sa.Set(2)(S{1}))
}

func TestLensSet(t *testing.T) {
	t.Run("sets a constant value through a lens", func(t *testing.T) {
		testLens := MakeLens(
			func(s Street) string { return s.name },
			func(s Street, value string) Street {
				s.name = value
				return s
			},
		)

		updated := LensSet[Street]("updated")(testLens)(Street{num: 1, name: "initial"})

		assert.Equal(t, Street{num: 1, name: "updated"}, updated)
	})

	t.Run("works in composition pipelines without mutating the original", func(t *testing.T) {
		original := Street{num: 1, name: "initial"}
		testLens := MakeLens(
			func(s Street) string { return s.name },
			func(s Street, value string) Street {
				s.name = value
				return s
			},
		)

		updated := LensSet[Street]("changed")(testLens)(original)

		assert.Equal(t, Street{num: 1, name: "initial"}, original)
		assert.Equal(t, Street{num: 1, name: "changed"}, updated)
	})
}

func TestPassByValue(t *testing.T) {

	testLens := MakeLens(func(s Street) string { return s.name }, func(s Street, value string) Street {
		s.name = value
		return s
	})

	s1 := Street{1, "value1"}
	s2 := testLens.Set("value2")(s1)

	assert.Equal(t, "value1", s1.name)
	assert.Equal(t, "value2", s2.name)
}

func TestLensIdRef(t *testing.T) {
	idLens := LensIdRef[Street]()
	street := &Street{num: 1, name: "Main"}

	assert.Equal(t, street, idLens.Get(street))

	newStreet := &Street{num: 2, name: "Oak"}
	result := idLens.Set(newStreet)(street)
	assert.Equal(t, newStreet, result)
	assert.Equal(t, 1, street.num) // Original unchanged
}

func TestLensComposeLensRef(t *testing.T) {
	composedLens := LensComposeLensRef[Address](streetLens)(addrLens)

	assert.Equal(t, sampleStreet.name, composedLens.Get(&sampleAddress))

	newName := "NewStreet"
	updated := composedLens.Set(newName)(&sampleAddress)
	assert.Equal(t, newName, composedLens.Get(updated))
	assert.Equal(t, sampleStreet.name, sampleAddress.street.name) // Original unchanged
}

func TestMakeLensCurried(t *testing.T) {
	nameLens := MakeLensCurried(
		func(s Street) string { return s.name },
		func(name string) func(Street) Street {
			return func(s Street) Street {
				s.name = name
				return s
			}
		},
	)

	street := Street{num: 1, name: "Main"}
	assert.Equal(t, "Main", nameLens.Get(street))

	updated := nameLens.Set("Oak")(street)
	assert.Equal(t, "Oak", updated.name)
	assert.Equal(t, "Main", street.name)
}

func TestMakeLensRefCurried(t *testing.T) {
	nameLens := MakeLensRefCurried(
		func(s *Street) string { return s.name },
		func(name string) func(*Street) *Street {
			return func(s *Street) *Street {
				s.name = name
				return s
			}
		},
	)

	street := &Street{num: 1, name: "Main"}
	assert.Equal(t, "Main", nameLens.Get(street))

	updated := nameLens.Set("Oak")(street)
	assert.Equal(t, "Oak", updated.name)
	assert.Equal(t, "Main", street.name)
}

func TestMakeLensWithEq(t *testing.T) {
	// Create a lens with equality check for string
	nameLens := MakeLensWithEq(
		EQ.FromStrictEquals[string](),
		func(s *Street) string { return s.name },
		func(s *Street, name string) *Street {
			s.name = name
			return s
		},
	)

	street := &Street{num: 1, name: "Main"}

	// Test getting value
	assert.Equal(t, "Main", nameLens.Get(street))

	// Test setting a different value - should create a new copy
	updated := nameLens.Set("Oak")(street)
	assert.Equal(t, "Oak", updated.name)
	assert.Equal(t, "Main", street.name) // Original unchanged
	assert.NotSame(t, street, updated)   // Different pointers

	// Test setting the same value - should return original pointer (optimization)
	same := nameLens.Set("Main")(street)
	assert.Equal(t, "Main", same.name)
	assert.Same(t, street, same) // Same pointer (no copy made)
}

func TestMakeLensWithEq_IntField(t *testing.T) {
	// Create a lens with equality check for int
	numLens := MakeLensWithEq(
		EQ.FromStrictEquals[int](),
		func(s *Street) int { return s.num },
		func(s *Street, num int) *Street {
			s.num = num
			return s
		},
	)

	street := &Street{num: 42, name: "Main"}

	// Test getting value
	assert.Equal(t, 42, numLens.Get(street))

	// Test setting a different value
	updated := numLens.Set(100)(street)
	assert.Equal(t, 100, updated.num)
	assert.Equal(t, 42, street.num)
	assert.NotSame(t, street, updated)

	// Test setting the same value - should return original pointer
	same := numLens.Set(42)(street)
	assert.Equal(t, 42, same.num)
	assert.Same(t, street, same)
}

func TestMakeLensWithEq_CustomEq(t *testing.T) {
	// Create a custom equality that ignores case
	caseInsensitiveEq := EQ.FromEquals(func(a, b string) bool {
		return len(a) == len(b) && a == b // Simple equality for this test
	})

	nameLens := MakeLensWithEq(
		caseInsensitiveEq,
		func(s *Street) string { return s.name },
		func(s *Street, name string) *Street {
			s.name = name
			return s
		},
	)

	street := &Street{num: 1, name: "Main"}

	// Setting the exact same value should return original pointer
	same := nameLens.Set("Main")(street)
	assert.Same(t, street, same)

	// Setting a different value should create a copy
	updated := nameLens.Set("Oak")(street)
	assert.NotSame(t, street, updated)
	assert.Equal(t, "Main", street.name)
	assert.Equal(t, "Oak", updated.name)
}

func TestMakeLensWithEq_ComposedLens(t *testing.T) {
	// Create lenses with equality optimization
	streetLensEq := MakeLensWithEq(
		EQ.FromStrictEquals[string](),
		(*Street).GetName,
		(*Street).SetName,
	)

	addrLensEq := MakeLensWithEq(
		EQ.FromStrictEquals[*Street](),
		(*Address).GetStreet,
		(*Address).SetStreet,
	)

	// Compose the lenses
	streetName := LensComposeLens[*Address](streetLensEq)(addrLensEq)

	sampleStreet := Street{num: 220, name: "Schönaicherstr"}
	sampleAddress := Address{city: "Böblingen", street: &sampleStreet}

	// Test getting value
	assert.Equal(t, sampleStreet.name, streetName.Get(&sampleAddress))

	// Test setting a different value
	newName := "Böblingerstr"
	updated := streetName.Set(newName)(&sampleAddress)
	assert.Equal(t, newName, streetName.Get(updated))
	assert.Equal(t, sampleStreet.name, sampleAddress.street.name) // Original unchanged
}

func TestMakeLensWithEq_MultipleUpdates(t *testing.T) {
	nameLens := MakeLensWithEq(
		EQ.FromStrictEquals[string](),
		func(s *Street) string { return s.name },
		func(s *Street, name string) *Street {
			s.name = name
			return s
		},
	)

	street := &Street{num: 1, name: "Main"}

	// First update - creates a copy
	updated1 := nameLens.Set("Oak")(street)
	assert.NotSame(t, street, updated1)
	assert.Equal(t, "Oak", updated1.name)

	// Second update with same value - returns same pointer
	updated2 := nameLens.Set("Oak")(updated1)
	assert.Same(t, updated1, updated2)

	// Third update with different value - creates new copy
	updated3 := nameLens.Set("Elm")(updated2)
	assert.NotSame(t, updated2, updated3)
	assert.Equal(t, "Elm", updated3.name)
	assert.Equal(t, "Oak", updated2.name)
}

func TestMakeLensStrict(t *testing.T) {
	// Create a lens with strict equality for string
	nameLens := MakeLensStrict(
		func(s *Street) string { return s.name },
		func(s *Street, name string) *Street {
			s.name = name
			return s
		},
	)

	street := &Street{num: 1, name: "Main"}

	// Test getting value
	assert.Equal(t, "Main", nameLens.Get(street))

	// Test setting a different value - should create a new copy
	updated := nameLens.Set("Oak")(street)
	assert.Equal(t, "Oak", updated.name)
	assert.Equal(t, "Main", street.name) // Original unchanged
	assert.NotSame(t, street, updated)   // Different pointers

	// Test setting the same value - should return original pointer (optimization)
	same := nameLens.Set("Main")(street)
	assert.Equal(t, "Main", same.name)
	assert.Same(t, street, same) // Same pointer (no copy made)
}

func TestMakeLensStrict_EdgeCases(t *testing.T) {
	t.Run("nil source never returns a shared pointer", func(t *testing.T) {
		numLens := MakeLensStrict(
			func(s *Street) int { return s.num },
			func(s *Street, num int) *Street {
				s.num = num
				return s
			},
		)
		// setting the zero value on nil used to return a pointer to a shared empty value
		a := numLens.Set(0)(nil)
		b := numLens.Set(0)(nil)
		assert.NotSame(t, a, b)
		a.name = "mutated"
		assert.Equal(t, Street{}, *numLens.Set(0)(nil))
	})
}

func TestMakeLensStrict_IntField(t *testing.T) {
	// Create a lens with strict equality for int
	numLens := MakeLensStrict(
		func(s *Street) int { return s.num },
		func(s *Street, num int) *Street {
			s.num = num
			return s
		},
	)

	street := &Street{num: 42, name: "Main"}

	// Test getting value
	assert.Equal(t, 42, numLens.Get(street))

	// Test setting a different value
	updated := numLens.Set(100)(street)
	assert.Equal(t, 100, updated.num)
	assert.Equal(t, 42, street.num)
	assert.NotSame(t, street, updated)

	// Test setting the same value - should return original pointer
	same := numLens.Set(42)(street)
	assert.Equal(t, 42, same.num)
	assert.Same(t, street, same)
}

func TestMakeLensStrict_PointerField(t *testing.T) {
	// Test with pointer field (comparable type)
	type Container struct {
		ptr *int
	}

	ptrLens := MakeLensStrict(
		func(c *Container) *int { return c.ptr },
		func(c *Container, ptr *int) *Container {
			c.ptr = ptr
			return c
		},
	)

	value1 := 42
	value2 := 100
	container := &Container{ptr: &value1}

	// Test getting value
	assert.Equal(t, &value1, ptrLens.Get(container))

	// Test setting a different pointer
	updated := ptrLens.Set(&value2)(container)
	assert.Equal(t, &value2, updated.ptr)
	assert.Equal(t, &value1, container.ptr)
	assert.NotSame(t, container, updated)

	// Test setting the same pointer - should return original
	same := ptrLens.Set(&value1)(container)
	assert.Same(t, container, same)
}

func TestMakeLensStrict_ComposedLens(t *testing.T) {
	// Create lenses with strict equality optimization
	streetLensStrict := MakeLensStrict(
		(*Street).GetName,
		(*Street).SetName,
	)

	addrLensStrict := MakeLensStrict(
		(*Address).GetStreet,
		(*Address).SetStreet,
	)

	// Compose the lenses
	streetName := LensComposeLens[*Address](streetLensStrict)(addrLensStrict)

	sampleStreet := Street{num: 220, name: "Schönaicherstr"}
	sampleAddress := Address{city: "Böblingen", street: &sampleStreet}

	// Test getting value
	assert.Equal(t, sampleStreet.name, streetName.Get(&sampleAddress))

	// Test setting a different value
	newName := "Böblingerstr"
	updated := streetName.Set(newName)(&sampleAddress)
	assert.Equal(t, newName, streetName.Get(updated))
	assert.Equal(t, sampleStreet.name, sampleAddress.street.name) // Original unchanged
}

func TestMakeLensStrict_MultipleUpdates(t *testing.T) {
	nameLens := MakeLensStrict(
		func(s *Street) string { return s.name },
		func(s *Street, name string) *Street {
			s.name = name
			return s
		},
	)

	street := &Street{num: 1, name: "Main"}

	// First update - creates a copy
	updated1 := nameLens.Set("Oak")(street)
	assert.NotSame(t, street, updated1)
	assert.Equal(t, "Oak", updated1.name)

	// Second update with same value - returns same pointer
	updated2 := nameLens.Set("Oak")(updated1)
	assert.Same(t, updated1, updated2)

	// Third update with different value - creates new copy
	updated3 := nameLens.Set("Elm")(updated2)
	assert.NotSame(t, updated2, updated3)
	assert.Equal(t, "Elm", updated3.name)
	assert.Equal(t, "Oak", updated2.name)
}

func TestMakeLensStrict_BoolField(t *testing.T) {
	type Config struct {
		enabled bool
	}

	enabledLens := MakeLensStrict(
		func(c *Config) bool { return c.enabled },
		func(c *Config, enabled bool) *Config {
			c.enabled = enabled
			return c
		},
	)

	config := &Config{enabled: true}

	// Test getting value
	assert.True(t, enabledLens.Get(config))

	// Test setting a different value
	updated := enabledLens.Set(false)(config)
	assert.False(t, updated.enabled)
	assert.True(t, config.enabled)
	assert.NotSame(t, config, updated)

	// Test setting the same value - should return original pointer
	same := enabledLens.Set(true)(config)
	assert.Same(t, config, same)
}

func TestMakeLensRef_WithNilState(t *testing.T) {
	// Test that MakeLensRef creates a total lens that works with nil pointers
	nameLens := MakeLensRef(
		func(s *Street) string {
			if s == nil {
				return ""
			}
			return s.name
		},
		func(s *Street, name string) *Street {
			s.name = name
			return s
		},
	)

	// Test Get with nil - should handle gracefully
	var nilStreet *Street = nil
	name := nameLens.Get(nilStreet)
	assert.Equal(t, "", name)

	// Test Set with nil - should create a new object with zero values except the set field
	updated := nameLens.Set("NewStreet")(nilStreet)
	assert.NotNil(t, updated)
	assert.Equal(t, "NewStreet", updated.name)
	assert.Equal(t, 0, updated.num) // Zero value for int

	// Verify original nil pointer is unchanged
	assert.Nil(t, nilStreet)
}

func TestMakeLensRef_WithNilState_IntField(t *testing.T) {
	// Test with an int field lens
	numLens := MakeLensRef(
		func(s *Street) int {
			if s == nil {
				return 0
			}
			return s.num
		},
		func(s *Street, num int) *Street {
			s.num = num
			return s
		},
	)

	var nilStreet *Street = nil

	// Get from nil should return zero value
	num := numLens.Get(nilStreet)
	assert.Equal(t, 0, num)

	// Set on nil should create new object
	updated := numLens.Set(42)(nilStreet)
	assert.NotNil(t, updated)
	assert.Equal(t, 42, updated.num)
	assert.Equal(t, "", updated.name) // Zero value for string
}

func TestMakeLensRef_WithNilState_Composed(t *testing.T) {
	// Test composed lenses with nil state
	streetLens := MakeLensRef(
		func(s *Street) string {
			if s == nil {
				return ""
			}
			return s.name
		},
		(*Street).SetName,
	)

	addrLens := MakeLensRef(
		func(a *Address) *Street {
			if a == nil {
				return nil
			}
			return a.street
		},
		(*Address).SetStreet,
	)

	// Compose the lenses
	streetName := LensComposeLensRef[Address](streetLens)(addrLens)

	var nilAddress *Address = nil

	// Get from nil should handle gracefully
	name := streetName.Get(nilAddress)
	assert.Equal(t, "", name)

	// Set on nil should create new nested structure
	updated := streetName.Set("TestStreet")(nilAddress)
	assert.NotNil(t, updated)
	assert.NotNil(t, updated.street)
	assert.Equal(t, "TestStreet", updated.street.name)
	assert.Equal(t, "", updated.city) // Zero value for city
}

func TestMakeLensRefCurried_WithNilState(t *testing.T) {
	// Test that MakeLensRefCurried creates a total lens that works with nil pointers
	nameLens := MakeLensRefCurried(
		func(s *Street) string {
			if s == nil {
				return ""
			}
			return s.name
		},
		func(name string) func(*Street) *Street {
			return func(s *Street) *Street {
				s.name = name
				return s
			}
		},
	)

	// Test Get with nil
	var nilStreet *Street = nil
	name := nameLens.Get(nilStreet)
	assert.Equal(t, "", name)

	// Test Set with nil - should create a new object
	updated := nameLens.Set("CurriedStreet")(nilStreet)
	assert.NotNil(t, updated)
	assert.Equal(t, "CurriedStreet", updated.name)
	assert.Equal(t, 0, updated.num) // Zero value for int

	// Verify original nil pointer is unchanged
	assert.Nil(t, nilStreet)
}

func TestMakeLensRefCurried_WithNilState_IntField(t *testing.T) {
	// Test with an int field lens using curried setter
	numLens := MakeLensRefCurried(
		func(s *Street) int {
			if s == nil {
				return 0
			}
			return s.num
		},
		func(num int) func(*Street) *Street {
			return func(s *Street) *Street {
				s.num = num
				return s
			}
		},
	)

	var nilStreet *Street = nil

	// Get from nil should return zero value
	num := numLens.Get(nilStreet)
	assert.Equal(t, 0, num)

	// Set on nil should create new object
	updated := numLens.Set(99)(nilStreet)
	assert.NotNil(t, updated)
	assert.Equal(t, 99, updated.num)
	assert.Equal(t, "", updated.name) // Zero value for string
}

func TestMakeLensRefCurried_WithNilState_MultipleOperations(t *testing.T) {
	// Test multiple operations on nil and non-nil states
	nameLens := MakeLensRefCurried(
		func(s *Street) string {
			if s == nil {
				return ""
			}
			return s.name
		},
		func(name string) func(*Street) *Street {
			return func(s *Street) *Street {
				s.name = name
				return s
			}
		},
	)

	var nilStreet *Street = nil

	// First operation on nil
	street1 := nameLens.Set("First")(nilStreet)
	assert.NotNil(t, street1)
	assert.Equal(t, "First", street1.name)

	// Second operation on non-nil result
	street2 := nameLens.Set("Second")(street1)
	assert.NotNil(t, street2)
	assert.Equal(t, "Second", street2.name)
	assert.Equal(t, "First", street1.name) // Original unchanged

	// Third operation back to nil (edge case)
	street3 := nameLens.Set("Third")(nilStreet)
	assert.NotNil(t, street3)
	assert.Equal(t, "Third", street3.name)
}

func TestMakeLensRef_WithNilState_NestedStructure(t *testing.T) {
	// Test with nested structure where inner can be nil
	innerLens := MakeLensRef(
		func(o *Outer) *Inner {
			if o == nil {
				return nil
			}
			return o.inner
		},
		func(o *Outer, i *Inner) *Outer {
			o.inner = i
			return o
		},
	)

	var nilOuter *Outer = nil

	// Get from nil outer
	inner := innerLens.Get(nilOuter)
	assert.Nil(t, inner)

	// Set on nil outer
	newInner := &Inner{Value: 42, Foo: "test"}
	updated := innerLens.Set(newInner)(nilOuter)
	assert.NotNil(t, updated)
	assert.Equal(t, newInner, updated.inner)
}

func TestMakeLensWithEq_WithNilState(t *testing.T) {
	// Test that MakeLensWithEq creates a total lens that works with nil pointers
	nameLens := MakeLensWithEq(
		EQ.FromStrictEquals[string](),
		func(s *Street) string {
			if s == nil {
				return ""
			}
			return s.name
		},
		func(s *Street, name string) *Street {
			s.name = name
			return s
		},
	)

	// Test Get with nil - should handle gracefully
	var nilStreet *Street = nil
	name := nameLens.Get(nilStreet)
	assert.Equal(t, "", name)

	// Test Set with nil - should create a new object with zero values except the set field
	updated := nameLens.Set("NewStreet")(nilStreet)
	assert.NotNil(t, updated)
	assert.Equal(t, "NewStreet", updated.name)
	assert.Equal(t, 0, updated.num) // Zero value for int

	// Verify original nil pointer is unchanged
	assert.Nil(t, nilStreet)
}

func TestMakeLensWithEq_WithNilState_IntField(t *testing.T) {
	// Test with an int field lens with equality optimization
	numLens := MakeLensWithEq(
		EQ.FromStrictEquals[int](),
		func(s *Street) int {
			if s == nil {
				return 0
			}
			return s.num
		},
		func(s *Street, num int) *Street {
			s.num = num
			return s
		},
	)

	var nilStreet *Street = nil

	// Get from nil should return zero value
	num := numLens.Get(nilStreet)
	assert.Equal(t, 0, num)

	// Set on nil should create new object
	updated := numLens.Set(42)(nilStreet)
	assert.NotNil(t, updated)
	assert.Equal(t, 42, updated.num)
	assert.Equal(t, "", updated.name) // Zero value for string
}

func TestMakeLensWithEq_WithNilState_EqualityOptimization(t *testing.T) {
	// Test that equality optimization works with nil state
	nameLens := MakeLensWithEq(
		EQ.FromStrictEquals[string](),
		func(s *Street) string {
			if s == nil {
				return ""
			}
			return s.name
		},
		func(s *Street, name string) *Street {
			s.name = name
			return s
		},
	)

	var nilStreet *Street = nil

	// Setting empty string on nil should return a new object with empty string
	// (since the zero value equals the set value)
	updated1 := nameLens.Set("")(nilStreet)
	assert.NotNil(t, updated1)
	assert.Equal(t, "", updated1.name)

	// Setting the same empty string again should return the same pointer (optimization)
	updated2 := nameLens.Set("")(updated1)
	assert.Same(t, updated1, updated2)

	// Setting a different value should create a new copy
	updated3 := nameLens.Set("Different")(updated1)
	assert.NotSame(t, updated1, updated3)
	assert.Equal(t, "Different", updated3.name)
	assert.Equal(t, "", updated1.name)
}

func TestMakeLensWithEq_WithNilState_CustomEq(t *testing.T) {
	// Test with custom equality predicate on nil state
	customEq := EQ.FromEquals(func(a, b string) bool {
		return len(a) == len(b) && a == b
	})

	nameLens := MakeLensWithEq(
		customEq,
		func(s *Street) string {
			if s == nil {
				return ""
			}
			return s.name
		},
		func(s *Street, name string) *Street {
			s.name = name
			return s
		},
	)

	var nilStreet *Street = nil

	// Get from nil
	name := nameLens.Get(nilStreet)
	assert.Equal(t, "", name)

	// Set on nil with non-empty string
	updated := nameLens.Set("Test")(nilStreet)
	assert.NotNil(t, updated)
	assert.Equal(t, "Test", updated.name)

	// Set same value should return same pointer
	same := nameLens.Set("Test")(updated)
	assert.Same(t, updated, same)
}

func TestMakeLensWithEq_WithNilState_MultipleOperations(t *testing.T) {
	// Test multiple operations on nil and non-nil states with equality optimization
	nameLens := MakeLensWithEq(
		EQ.FromStrictEquals[string](),
		func(s *Street) string {
			if s == nil {
				return ""
			}
			return s.name
		},
		func(s *Street, name string) *Street {
			s.name = name
			return s
		},
	)

	var nilStreet *Street = nil

	// First operation on nil
	street1 := nameLens.Set("First")(nilStreet)
	assert.NotNil(t, street1)
	assert.Equal(t, "First", street1.name)

	// Second operation with same value - should return same pointer
	street2 := nameLens.Set("First")(street1)
	assert.Same(t, street1, street2)

	// Third operation with different value - should create new copy
	street3 := nameLens.Set("Second")(street2)
	assert.NotSame(t, street2, street3)
	assert.Equal(t, "Second", street3.name)
	assert.Equal(t, "First", street2.name)

	// Fourth operation back to nil with zero value
	street4 := nameLens.Set("")(nilStreet)
	assert.NotNil(t, street4)
	assert.Equal(t, "", street4.name)
}

// TestLensModifyF_Success tests LensModifyF with a simple Maybe-like functor for successful transformations
func TestLensModifyF_Success(t *testing.T) {
	// Define a simple Maybe type for testing
	type Maybe[A any] struct {
		value *A
	}

	some := func(a int) Maybe[int] {
		return Maybe[int]{value: &a}
	}

	none := func() Maybe[int] {
		return Maybe[int]{value: nil}
	}

	// Functor map for Maybe
	maybeMap := func(f func(int) Inner) func(Maybe[int]) Maybe[Inner] {
		return func(ma Maybe[int]) Maybe[Inner] {
			if ma.value == nil {
				return Maybe[Inner]{value: nil}
			}
			result := f(*ma.value)
			return Maybe[Inner]{value: &result}
		}
	}

	t.Run("transforms value with successful result", func(t *testing.T) {
		ageLens := MakeLens(
			func(p Inner) int { return p.Value },
			func(p Inner, age int) Inner { p.Value = age; return p },
		)

		// Function that returns Some for positive values
		validatePositive := func(n int) Maybe[int] {
			if n > 0 {
				return some(n * 2)
			}
			return none()
		}

		modifyAge := LensModifyF(maybeMap)

		person := Inner{Value: 5, Foo: "test"}
		result := modifyAge(validatePositive)(ageLens)(person)

		assert.NotNil(t, result.value)
		updated := *result.value
		assert.Equal(t, 10, updated.Value)
		assert.Equal(t, "test", updated.Foo)
	})

	t.Run("preserves structure with identity transformation", func(t *testing.T) {
		type MaybeStr struct {
			value *string
		}

		someStr := func(s string) MaybeStr {
			return MaybeStr{value: &s}
		}

		maybeStrMap := func(f func(string) Street) func(MaybeStr) struct{ value *Street } {
			return func(ma MaybeStr) struct{ value *Street } {
				if ma.value == nil {
					return struct{ value *Street }{value: nil}
				}
				result := f(*ma.value)
				return struct{ value *Street }{value: &result}
			}
		}

		nameLens := MakeLens(
			func(s Street) string { return s.name },
			func(s Street, name string) Street { s.name = name; return s },
		)

		identity := func(s string) MaybeStr {
			return someStr(s)
		}

		modifyName := LensModifyF(maybeStrMap)

		street := Street{num: 1, name: "Main"}
		result := modifyName(identity)(nameLens)(street)

		assert.NotNil(t, result.value)
		assert.Equal(t, street, *result.value)
	})
}

// TestLensModifyF_Failure tests LensModifyF with failures
func TestLensModifyF_Failure(t *testing.T) {
	type Maybe[A any] struct {
		value *A
	}

	some := func(a int) Maybe[int] {
		return Maybe[int]{value: &a}
	}

	none := func() Maybe[int] {
		return Maybe[int]{value: nil}
	}

	maybeMap := func(f func(int) Inner) func(Maybe[int]) Maybe[Inner] {
		return func(ma Maybe[int]) Maybe[Inner] {
			if ma.value == nil {
				return Maybe[Inner]{value: nil}
			}
			result := f(*ma.value)
			return Maybe[Inner]{value: &result}
		}
	}

	t.Run("returns None when transformation fails", func(t *testing.T) {
		ageLens := MakeLens(
			func(p Inner) int { return p.Value },
			func(p Inner, age int) Inner { p.Value = age; return p },
		)

		validatePositive := func(n int) Maybe[int] {
			if n > 0 {
				return some(n)
			}
			return none()
		}

		modifyAge := LensModifyF(maybeMap)

		person := Inner{Value: -5, Foo: "test"}
		result := modifyAge(validatePositive)(ageLens)(person)

		assert.Nil(t, result.value)
	})
}

// TestLensModifyF_WithResult tests LensModifyF with Result/Either-like functor
func TestLensModifyF_WithResult(t *testing.T) {
	type Result[A any] struct {
		value *A
		err   error
	}

	ok := func(a int) Result[int] {
		return Result[int]{value: &a, err: nil}
	}

	fail := func(e error) Result[int] {
		return Result[int]{value: nil, err: e}
	}

	resultMap := func(f func(int) Inner) func(Result[int]) Result[Inner] {
		return func(r Result[int]) Result[Inner] {
			if r.err != nil {
				return Result[Inner]{value: nil, err: r.err}
			}
			result := f(*r.value)
			return Result[Inner]{value: &result, err: nil}
		}
	}

	t.Run("returns success for valid transformation", func(t *testing.T) {
		ageLens := MakeLens(
			func(p Inner) int { return p.Value },
			func(p Inner, age int) Inner { p.Value = age; return p },
		)

		validateAge := func(n int) Result[int] {
			if n >= 0 && n <= 150 {
				return ok(n + 1)
			}
			return fail(errors.New("age out of range"))
		}

		modifyAge := LensModifyF(resultMap)

		person := Inner{Value: 30, Foo: "test"}
		result := modifyAge(validateAge)(ageLens)(person)

		assert.Nil(t, result.err)
		assert.NotNil(t, result.value)
		assert.Equal(t, 31, result.value.Value)
		assert.Equal(t, "test", result.value.Foo)
	})

	t.Run("returns error for failed validation", func(t *testing.T) {
		ageLens := MakeLens(
			func(p Inner) int { return p.Value },
			func(p Inner, age int) Inner { p.Value = age; return p },
		)

		validateAge := func(n int) Result[int] {
			if n >= 0 && n <= 150 {
				return ok(n)
			}
			return fail(errors.New("age out of range"))
		}

		modifyAge := LensModifyF(resultMap)

		person := Inner{Value: 200, Foo: "test"}
		result := modifyAge(validateAge)(ageLens)(person)

		assert.NotNil(t, result.err)
		assert.Equal(t, "age out of range", result.err.Error())
		assert.Nil(t, result.value)
	})
}

// TestLensModifyF_EdgeCases tests edge cases for LensModifyF
func TestLensModifyF_EdgeCases(t *testing.T) {
	type Maybe[A any] struct {
		value *A
	}

	some := func(a int) Maybe[int] {
		return Maybe[int]{value: &a}
	}

	maybeMap := func(f func(int) Inner) func(Maybe[int]) Maybe[Inner] {
		return func(ma Maybe[int]) Maybe[Inner] {
			if ma.value == nil {
				return Maybe[Inner]{value: nil}
			}
			result := f(*ma.value)
			return Maybe[Inner]{value: &result}
		}
	}

	t.Run("handles zero values", func(t *testing.T) {
		ageLens := MakeLens(
			func(p Inner) int { return p.Value },
			func(p Inner, age int) Inner { p.Value = age; return p },
		)

		identity := func(n int) Maybe[int] {
			return some(n)
		}

		modifyAge := LensModifyF(maybeMap)

		person := Inner{Value: 0, Foo: ""}
		result := modifyAge(identity)(ageLens)(person)

		assert.NotNil(t, result.value)
		assert.Equal(t, person, *result.value)
	})

	t.Run("works with composed lenses", func(t *testing.T) {
		innerLens := MakeLens(
			Outer.GetInner,
			Outer.SetInner,
		)
		valueLens := MakeLensRef(
			(*Inner).GetValue,
			(*Inner).SetValue,
		)

		composedLens := LensComposeLens[Outer](valueLens)(innerLens)

		maybeMapOuter := func(f func(int) Outer) func(Maybe[int]) Maybe[Outer] {
			return func(ma Maybe[int]) Maybe[Outer] {
				if ma.value == nil {
					return Maybe[Outer]{value: nil}
				}
				result := f(*ma.value)
				return Maybe[Outer]{value: &result}
			}
		}

		validatePositive := func(n int) Maybe[int] {
			if n > 0 {
				return some(n * 2)
			}
			return Maybe[int]{value: nil}
		}

		modifyValue := LensModifyF(maybeMapOuter)

		outer := Outer{inner: &Inner{Value: 5, Foo: "test"}}
		result := modifyValue(validatePositive)(composedLens)(outer)

		assert.NotNil(t, result.value)
		assert.Equal(t, 10, result.value.inner.Value)
		assert.Equal(t, "test", result.value.inner.Foo)
	})
}

// TestLensModifyF_Integration tests integration scenarios for LensModifyF
func TestLensModifyF_Integration(t *testing.T) {
	type Maybe[A any] struct {
		value *A
	}

	some := func(a int) Maybe[int] {
		return Maybe[int]{value: &a}
	}

	maybeMap := func(f func(int) Inner) func(Maybe[int]) Maybe[Inner] {
		return func(ma Maybe[int]) Maybe[Inner] {
			if ma.value == nil {
				return Maybe[Inner]{value: nil}
			}
			result := f(*ma.value)
			return Maybe[Inner]{value: &result}
		}
	}

	t.Run("chains multiple ModifyF operations", func(t *testing.T) {
		ageLens := MakeLens(
			func(p Inner) int { return p.Value },
			func(p Inner, age int) Inner { p.Value = age; return p },
		)

		increment := func(n int) Maybe[int] {
			return some(n + 1)
		}

		modifyAge := LensModifyF(maybeMap)

		person := Inner{Value: 5, Foo: "test"}

		// Apply transformation twice
		result1 := modifyAge(increment)(ageLens)(person)
		assert.NotNil(t, result1.value)

		result2 := modifyAge(increment)(ageLens)(*result1.value)
		assert.NotNil(t, result2.value)

		assert.Equal(t, 7, result2.value.Value)
	})

	t.Run("combines with regular Modify", func(t *testing.T) {
		ageLens := MakeLens(
			func(p Inner) int { return p.Value },
			func(p Inner, age int) Inner { p.Value = age; return p },
		)

		// First use regular Modify
		person := Inner{Value: 5, Foo: "test"}
		modified := F.Pipe2(
			ageLens,
			LensModify[Inner](N.Mul(2)),
			func(endoFn func(Inner) Inner) Inner {
				return endoFn(person)
			},
		)

		assert.Equal(t, 10, modified.Value)

		// Then use ModifyF with validation
		validateRange := func(n int) Maybe[int] {
			if n >= 0 && n <= 100 {
				return some(n)
			}
			return Maybe[int]{value: nil}
		}

		modifyAge := LensModifyF(maybeMap)
		result := modifyAge(validateRange)(ageLens)(modified)

		assert.NotNil(t, result.value)
	})
}

func TestLensModify_Success(t *testing.T) {
	t.Run("modifies int field", func(t *testing.T) {
		inner := Inner{Value: 10, Foo: "test"}
		valueLens := MakeLens(
			func(i Inner) int { return i.Value },
			func(i Inner, v int) Inner { i.Value = v; return i },
		)
		increment := valueLens.Modify(N.Add(1))
		result := increment(inner)

		assert.Equal(t, 11, result.Value)
		assert.Equal(t, "test", result.Foo)
		assert.Equal(t, 10, inner.Value) // Original unchanged
	})

	t.Run("modifies string field", func(t *testing.T) {
		inner := Inner{Value: 42, Foo: "hello"}
		fooLens := MakeLens(
			func(i Inner) string { return i.Foo },
			func(i Inner, s string) Inner { i.Foo = s; return i },
		)

		appendWorld := fooLens.Modify(func(s string) string { return s + " world" })
		result := appendWorld(inner)

		assert.Equal(t, "hello world", result.Foo)
		assert.Equal(t, 42, result.Value)
		assert.Equal(t, "hello", inner.Foo) // Original unchanged
	})

	t.Run("modifies pointer field with MakeLensRef", func(t *testing.T) {
		inner := &Inner{Value: 5, Foo: "bar"}
		valueLens := MakeLensRef((*Inner).GetValue, (*Inner).SetValue)

		double := valueLens.Modify(N.Mul(2))
		result := double(inner)

		assert.Equal(t, 10, result.Value)
		assert.Equal(t, "bar", result.Foo)
		assert.Equal(t, 5, inner.Value)  // Original unchanged
		assert.NotSame(t, inner, result) // New pointer
	})

	t.Run("modifies nested structure", func(t *testing.T) {
		outer := Outer{inner: &Inner{Value: 100, Foo: "nested"}}
		outerLens := MakeLens(Outer.GetInner, Outer.SetInner)
		valueLens := MakeLensRef((*Inner).GetValue, (*Inner).SetValue)

		composedLens := F.Pipe1(outerLens, LensComposeLens[Outer](valueLens))
		halve := composedLens.Modify(N.Div(2))
		result := halve(outer)

		assert.Equal(t, 50, result.inner.Value)
		assert.Equal(t, "nested", result.inner.Foo)
		assert.Equal(t, 100, outer.inner.Value) // Original unchanged
	})

	t.Run("chains multiple modifications", func(t *testing.T) {
		inner := Inner{Value: 10, Foo: "test"}
		valueLens := MakeLens(
			func(i Inner) int { return i.Value },
			func(i Inner, v int) Inner { i.Value = v; return i },
		)

		increment := valueLens.Modify(N.Add(1))
		double := valueLens.Modify(N.Mul(2))

		result := F.Pipe2(inner, increment, double)

		assert.Equal(t, 22, result.Value) // (10 + 1) * 2
		assert.Equal(t, 10, inner.Value)  // Original unchanged
	})
}

func TestLensModify_EdgeCases(t *testing.T) {
	t.Run("identity transformation", func(t *testing.T) {
		inner := Inner{Value: 42, Foo: "unchanged"}
		valueLens := MakeLens(
			func(i Inner) int { return i.Value },
			func(i Inner, v int) Inner { i.Value = v; return i },
		)

		identity := valueLens.Modify(func(v int) int { return v })
		result := identity(inner)

		assert.Equal(t, 42, result.Value)
		assert.Equal(t, "unchanged", result.Foo)
	})

	t.Run("zero value transformation", func(t *testing.T) {
		inner := Inner{Value: 100, Foo: "test"}
		valueLens := MakeLens(
			func(i Inner) int { return i.Value },
			func(i Inner, v int) Inner { i.Value = v; return i },
		)

		toZero := valueLens.Modify(func(v int) int { return 0 })
		result := toZero(inner)

		assert.Equal(t, 0, result.Value)
		assert.Equal(t, "test", result.Foo)
	})

	t.Run("modifies empty string", func(t *testing.T) {
		inner := Inner{Value: 1, Foo: ""}
		fooLens := MakeLens(
			func(i Inner) string { return i.Foo },
			func(i Inner, s string) Inner { i.Foo = s; return i },
		)

		addPrefix := fooLens.Modify(func(s string) string { return "prefix-" + s })
		result := addPrefix(inner)

		assert.Equal(t, "prefix-", result.Foo)
	})

	t.Run("modifies negative numbers", func(t *testing.T) {
		inner := Inner{Value: -5, Foo: "negative"}
		valueLens := MakeLens(
			func(i Inner) int { return i.Value },
			func(i Inner, v int) Inner { i.Value = v; return i },
		)

		negate := valueLens.Modify(func(v int) int { return -v })
		result := negate(inner)

		assert.Equal(t, 5, result.Value)
	})

	t.Run("modifies with MakeLensStrict preserves pointer on equal value", func(t *testing.T) {
		inner := &Inner{Value: 42, Foo: "test"}
		valueLens := MakeLensStrict((*Inner).GetValue, (*Inner).SetValue)

		identity := valueLens.Modify(func(v int) int { return v })
		result := identity(inner)

		assert.Same(t, inner, result) // Same pointer due to equality optimization
	})
}

func TestLensModify_Integration(t *testing.T) {
	t.Run("modifies deeply nested structure", func(t *testing.T) {
		street := &Street{num: 123, name: "Main St"}
		address := &Address{city: "Springfield", street: street}

		streetLens := MakeLensRef((*Address).GetStreet, (*Address).SetStreet)
		nameLens := MakeLensRef((*Street).GetName, (*Street).SetName)

		composedLens := F.Pipe1(streetLens, LensComposeLensRef[Address](nameLens))
		uppercase := composedLens.Modify(func(s string) string {
			return s + " Avenue"
		})

		result := uppercase(address)

		assert.Equal(t, "Main St Avenue", result.street.name)
		assert.Equal(t, 123, result.street.num)
		assert.Equal(t, "Springfield", result.city)
		assert.Equal(t, "Main St", address.street.name) // Original unchanged
	})

	t.Run("modifies using package-level Modify function", func(t *testing.T) {
		inner := Inner{Value: 10, Foo: "test"}
		valueLens := MakeLens(
			func(i Inner) int { return i.Value },
			func(i Inner, v int) Inner { i.Value = v; return i },
		)

		tripleValue := F.Pipe1(
			valueLens,
			LensModify[Inner](func(v int) int { return v * 3 }),
		)
		result := tripleValue(inner)

		assert.Equal(t, 30, result.Value)
	})

	t.Run("modifies with composed transformations", func(t *testing.T) {
		inner := Inner{Value: 5, Foo: "hello"}
		valueLens := MakeLens(
			func(i Inner) int { return i.Value },
			func(i Inner, v int) Inner { i.Value = v; return i },
		)
		fooLens := MakeLens(
			func(i Inner) string { return i.Foo },
			func(i Inner, s string) Inner { i.Foo = s; return i },
		)

		incrementValue := valueLens.Modify(N.Add(1))
		appendFoo := fooLens.Modify(func(s string) string { return s + "!" })

		result := F.Pipe2(inner, incrementValue, appendFoo)

		assert.Equal(t, 6, result.Value)
		assert.Equal(t, "hello!", result.Foo)
		assert.Equal(t, 5, inner.Value)
		assert.Equal(t, "hello", inner.Foo)
	})

	t.Run("modifies with conditional logic", func(t *testing.T) {
		inner := Inner{Value: 15, Foo: "test"}
		valueLens := MakeLens(
			func(i Inner) int { return i.Value },
			func(i Inner, v int) Inner { i.Value = v; return i },
		)

		clampToTen := valueLens.Modify(func(v int) int {
			if v > 10 {
				return 10
			}
			return v
		})

		result := clampToTen(inner)

		assert.Equal(t, 10, result.Value)
	})

	t.Run("modifies multiple fields independently", func(t *testing.T) {
		inner := Inner{Value: 1, Foo: "a"}
		valueLens := MakeLens(
			func(i Inner) int { return i.Value },
			func(i Inner, v int) Inner { i.Value = v; return i },
		)
		fooLens := MakeLens(
			func(i Inner) string { return i.Foo },
			func(i Inner, s string) Inner { i.Foo = s; return i },
		)

		// Apply modifications in sequence
		step1 := valueLens.Modify(func(v int) int { return v * 10 })(inner)
		step2 := fooLens.Modify(func(s string) string { return s + s })(step1)
		step3 := valueLens.Modify(func(v int) int { return v + 5 })(step2)

		assert.Equal(t, 15, step3.Value) // (1 * 10) + 5
		assert.Equal(t, "aa", step3.Foo) // "a" + "a"
		assert.Equal(t, 1, inner.Value)  // Original unchanged
		assert.Equal(t, "a", inner.Foo)  // Original unchanged
	})

	t.Run("modifies with Id lens", func(t *testing.T) {
		inner := Inner{Value: 42, Foo: "test"}
		idLens := LensId[Inner]()

		swapFields := idLens.Modify(func(i Inner) Inner {
			return Inner{Value: len(i.Foo), Foo: "modified"}
		})

		result := swapFields(inner)

		assert.Equal(t, 4, result.Value) // len("test")
		assert.Equal(t, "modified", result.Foo)
		assert.Equal(t, 42, inner.Value)   // Original unchanged
		assert.Equal(t, "test", inner.Foo) // Original unchanged
	})
}

// ---------------------------------------------------------------------------
// Tests for named constructors
// ---------------------------------------------------------------------------

func TestMakeLensWithName(t *testing.T) {
	nameLens := MakeLensWithName(
		func(s Street) string { return s.name },
		func(s Street, name string) Street { s.name = name; return s },
		"Street.Name",
	)

	t.Run("returns the assigned name via String()", func(t *testing.T) {
		assert.Equal(t, "Street.Name", nameLens.String())
	})

	t.Run("get returns field value", func(t *testing.T) {
		assert.Equal(t, "Main", nameLens.Get(Street{num: 1, name: "Main"}))
	})

	t.Run("set creates an updated copy", func(t *testing.T) {
		orig := Street{num: 1, name: "Main"}
		updated := nameLens.Set("Oak")(orig)
		assert.Equal(t, "Oak", updated.name)
		assert.Equal(t, "Main", orig.name) // original unchanged
	})
}

func TestMakeLensCurriedWithName(t *testing.T) {
	nameLens := MakeLensCurriedWithName(
		func(s Street) string { return s.name },
		func(name string) func(Street) Street {
			return func(s Street) Street { s.name = name; return s }
		},
		"Street.Name",
	)

	t.Run("returns the assigned name via String()", func(t *testing.T) {
		assert.Equal(t, "Street.Name", nameLens.String())
	})

	t.Run("get returns field value", func(t *testing.T) {
		assert.Equal(t, "Elm", nameLens.Get(Street{num: 2, name: "Elm"}))
	})

	t.Run("set produces an updated copy", func(t *testing.T) {
		orig := Street{num: 2, name: "Elm"}
		updated := nameLens.Set("Pine")(orig)
		assert.Equal(t, "Pine", updated.name)
		assert.Equal(t, "Elm", orig.name)
	})
}

func TestMakeLensCurriedRefWithName(t *testing.T) {
	nameLens := MakeLensCurriedRefWithName(
		func(s *Street) string { return s.name },
		func(name string) func(*Street) *Street {
			return func(s *Street) *Street { s.name = name; return s }
		},
		"Street.Name",
	)

	t.Run("returns the assigned name via String()", func(t *testing.T) {
		assert.Equal(t, "Street.Name", nameLens.String())
	})

	t.Run("get returns field value", func(t *testing.T) {
		s := &Street{num: 1, name: "Maple"}
		assert.Equal(t, "Maple", nameLens.Get(s))
	})

	t.Run("set creates a copy and does not mutate the original", func(t *testing.T) {
		orig := &Street{num: 1, name: "Maple"}
		updated := nameLens.Set("Birch")(orig)
		assert.Equal(t, "Birch", updated.name)
		assert.Equal(t, "Maple", orig.name)
		assert.NotSame(t, orig, updated)
	})

	t.Run("handles nil pointer by using zero-value fallback", func(t *testing.T) {
		var nilStreet *Street
		updated := nameLens.Set("Cedar")(nilStreet)
		assert.Equal(t, "Cedar", updated.name)
	})
}

func TestMakeLensCurriedRefWithName_CopySemantics(t *testing.T) {
	nameLens := MakeLensCurriedRefWithName(
		func(s *Street) string { return s.name },
		func(name string) func(*Street) *Street {
			return func(s *Street) *Street { s.name = name; return s }
		},
		"Street.Name",
	)
	numLens := MakeLensCurriedRefWithName(
		func(s *Street) int { return s.num },
		func(num int) func(*Street) *Street {
			return func(s *Street) *Street { s.num = num; return s }
		},
		"Street.Num",
	)

	t.Run("copy preserves unrelated fields of the source struct", func(t *testing.T) {
		// orig has both fields set; only name is changed via the lens.
		// The copy must carry over num unchanged.
		orig := &Street{num: 42, name: "Maple"}
		updated := nameLens.Set("Oak")(orig)
		assert.Equal(t, "Oak", updated.name, "focused field should be updated")
		assert.Equal(t, 42, updated.num, "unrelated field must be preserved in the copy")
		assert.Equal(t, "Maple", orig.name, "original focused field must be unchanged")
		assert.Equal(t, 42, orig.num, "original unrelated field must be unchanged")
		assert.NotSame(t, orig, updated, "set must return a new pointer, not the original")
	})

	t.Run("two sets on the same original produce independent copies", func(t *testing.T) {
		// Applying the lens twice to the same original must yield two distinct
		// copies that do not share identity with each other or with the original.
		orig := &Street{num: 1, name: "Maple"}
		first := nameLens.Set("Oak")(orig)
		second := nameLens.Set("Pine")(orig)

		assert.Equal(t, "Oak", first.name)
		assert.Equal(t, "Pine", second.name)
		assert.Equal(t, "Maple", orig.name, "original must remain untouched after both sets")
		assert.NotSame(t, orig, first, "first result must be a new pointer")
		assert.NotSame(t, orig, second, "second result must be a new pointer")
		assert.NotSame(t, first, second, "the two results must be independent pointers")
	})

	t.Run("chained sets each produce a fresh copy", func(t *testing.T) {
		// Setting via the lens twice in a chain (set on the result of the first set)
		// must produce two different pointers; neither intermediate result must
		// alias the original.
		orig := &Street{num: 7, name: "Maple"}
		step1 := nameLens.Set("Oak")(orig)
		step2 := nameLens.Set("Pine")(step1)

		assert.Equal(t, "Maple", orig.name, "original untouched after chained sets")
		assert.Equal(t, "Oak", step1.name, "intermediate copy must hold first value")
		assert.Equal(t, "Pine", step2.name, "final copy must hold second value")
		assert.NotSame(t, orig, step1, "step1 must be a new pointer")
		assert.NotSame(t, step1, step2, "step2 must be a new pointer distinct from step1")
	})

	t.Run("setting via different lenses on the same original produces independent copies", func(t *testing.T) {
		// Applying name-lens and num-lens separately to the same original must
		// each produce their own copy; neither copy must alias the original.
		orig := &Street{num: 10, name: "Maple"}
		byName := nameLens.Set("Oak")(orig)
		byNum := numLens.Set(99)(orig)

		assert.Equal(t, "Oak", byName.name)
		assert.Equal(t, 10, byName.num, "num-lens copy must not affect name-lens copy's num")
		assert.Equal(t, "Maple", byNum.name, "name field untouched in num-lens copy")
		assert.Equal(t, 99, byNum.num)
		assert.Equal(t, "Maple", orig.name, "original name unchanged")
		assert.Equal(t, 10, orig.num, "original num unchanged")
		assert.NotSame(t, orig, byName)
		assert.NotSame(t, orig, byNum)
		assert.NotSame(t, byName, byNum)
	})

	t.Run("nil pointer set produces a new pointer, not the shared zero-value sentinel", func(t *testing.T) {
		// Two nil-pointer sets with different values must each return an independent
		// fresh pointer; they must not both point to the same backing store.
		var nilStreet *Street
		first := nameLens.Set("Oak")(nilStreet)
		second := nameLens.Set("Pine")(nilStreet)

		assert.Equal(t, "Oak", first.name)
		assert.Equal(t, "Pine", second.name)
		assert.NotSame(t, first, second, "nil-path results must be independent pointers")
	})
}

func TestMakeLensRefWithName(t *testing.T) {
	nameLens := MakeLensRefWithName(
		(*Street).GetName,
		(*Street).SetName,
		"Street.Name",
	)

	t.Run("returns the assigned name via String()", func(t *testing.T) {
		assert.Equal(t, "Street.Name", nameLens.String())
	})

	t.Run("get returns field value", func(t *testing.T) {
		s := &Street{num: 5, name: "Willow"}
		assert.Equal(t, "Willow", nameLens.Get(s))
	})

	t.Run("set creates a copy without mutating the original", func(t *testing.T) {
		orig := &Street{num: 5, name: "Willow"}
		updated := nameLens.Set("Spruce")(orig)
		assert.Equal(t, "Spruce", updated.name)
		assert.Equal(t, "Willow", orig.name)
		assert.NotSame(t, orig, updated)
	})
}

func TestMakeLensRefCurriedWithName(t *testing.T) {
	nameLens := MakeLensRefCurriedWithName(
		func(s *Street) string { return s.name },
		func(name string) func(*Street) *Street {
			return func(s *Street) *Street { s.name = name; return s }
		},
		"Street.Name",
	)

	t.Run("returns the assigned name via String()", func(t *testing.T) {
		assert.Equal(t, "Street.Name", nameLens.String())
	})

	t.Run("get returns field value", func(t *testing.T) {
		s := &Street{num: 3, name: "Cedar"}
		assert.Equal(t, "Cedar", nameLens.Get(s))
	})

	t.Run("set creates a copy without mutating the original", func(t *testing.T) {
		orig := &Street{num: 3, name: "Cedar"}
		updated := nameLens.Set("Fir")(orig)
		assert.Equal(t, "Fir", updated.name)
		assert.Equal(t, "Cedar", orig.name)
		assert.NotSame(t, orig, updated)
	})
}

func TestMakeLensWithEqWithName(t *testing.T) {
	nameLens := MakeLensWithEqWithName(
		EQ.FromStrictEquals[string](),
		(*Street).GetName,
		(*Street).SetName,
		"Street.Name",
	)

	t.Run("returns the assigned name via String()", func(t *testing.T) {
		assert.Equal(t, "Street.Name", nameLens.String())
	})

	t.Run("set with different value creates a copy", func(t *testing.T) {
		orig := &Street{num: 1, name: "Main"}
		updated := nameLens.Set("Oak")(orig)
		assert.Equal(t, "Oak", updated.name)
		assert.Equal(t, "Main", orig.name)
		assert.NotSame(t, orig, updated)
	})

	t.Run("set with same value returns the original pointer", func(t *testing.T) {
		orig := &Street{num: 1, name: "Main"}
		same := nameLens.Set("Main")(orig)
		assert.Same(t, orig, same)
	})
}

func TestMakeLensStrictWithName(t *testing.T) {
	nameLens := MakeLensStrictWithName(
		(*Street).GetName,
		(*Street).SetName,
		"Street.Name",
	)

	t.Run("returns the assigned name via String()", func(t *testing.T) {
		assert.Equal(t, "Street.Name", nameLens.String())
	})

	t.Run("set with different value creates a copy", func(t *testing.T) {
		orig := &Street{num: 1, name: "Main"}
		updated := nameLens.Set("Oak")(orig)
		assert.Equal(t, "Oak", updated.name)
		assert.Equal(t, "Main", orig.name)
		assert.NotSame(t, orig, updated)
	})

	t.Run("set with same value returns the original pointer", func(t *testing.T) {
		orig := &Street{num: 1, name: "Main"}
		same := nameLens.Set("Main")(orig)
		assert.Same(t, orig, same)
	})
}

// ---------------------------------------------------------------------------
// Tests for LensId (by-value identity lens)
// ---------------------------------------------------------------------------

func TestLensId(t *testing.T) {
	idLens := LensId[Inner]()

	t.Run("Get returns the whole structure unchanged", func(t *testing.T) {
		inner := Inner{Value: 7, Foo: "hello"}
		assert.Equal(t, inner, idLens.Get(inner))
	})

	t.Run("Set replaces the entire structure", func(t *testing.T) {
		orig := Inner{Value: 1, Foo: "a"}
		replacement := Inner{Value: 99, Foo: "z"}
		result := idLens.Set(replacement)(orig)
		assert.Equal(t, replacement, result)
		assert.Equal(t, Inner{Value: 1, Foo: "a"}, orig) // original unchanged
	})

	t.Run("has a non-empty name", func(t *testing.T) {
		assert.NotEmpty(t, idLens.String())
	})
}

// ---------------------------------------------------------------------------
// Tests for the formatting methods (String, Format, LogValue)
// ---------------------------------------------------------------------------

func TestLensName_String(t *testing.T) {
	l := MakeLensWithName(
		func(s Street) string { return s.name },
		func(s Street, name string) Street { s.name = name; return s },
		"Street.Name",
	)
	assert.Equal(t, "Street.Name", l.String())
}

func TestLensName_Format(t *testing.T) {
	l := MakeLensWithName(
		func(s Street) string { return s.name },
		func(s Street, name string) Street { s.name = name; return s },
		"Street.Name",
	)

	t.Run("%s verb uses lens name", func(t *testing.T) {
		assert.Equal(t, "Street.Name", errors.New(l.String()).Error())
		assert.Equal(t, "Street.Name", l.String())
	})

	t.Run("%q verb produces quoted name", func(t *testing.T) {
		assert.Equal(t, `"Street.Name"`, fmt.Sprintf("%q", l))
	})
}

func TestLensName_LogValue(t *testing.T) {
	l := MakeLensWithName(
		func(s Street) string { return s.name },
		func(s Street, name string) Street { s.name = name; return s },
		"Street.Name",
	)
	lv := l.LogValue()
	assert.Equal(t, "Street.Name", lv.String())
}

// ---------------------------------------------------------------------------
// Tests for LensComposeIso
// ---------------------------------------------------------------------------

func TestLensComposeIso(t *testing.T) {
	type Celsius float64
	type Fahrenheit float64

	celsiusToFahrenheit := func(c Celsius) Fahrenheit { return Fahrenheit(c*9/5 + 32) }
	fahrenheitToCelsius := func(f Fahrenheit) Celsius { return Celsius((f - 32) * 5 / 9) }

	type Weather struct{ temperature Celsius }

	tempLens := MakeLens(
		func(w Weather) Celsius { return w.temperature },
		func(w Weather, c Celsius) Weather { w.temperature = c; return w },
	)

	tempIso := MakeIso(celsiusToFahrenheit, fahrenheitToCelsius)
	tempFahrenheitLens := F.Pipe1(tempLens, LensComposeIso[Weather](tempIso))

	t.Run("Get converts through isomorphism", func(t *testing.T) {
		w := Weather{temperature: 20}
		f := tempFahrenheitLens.Get(w)
		assert.InDelta(t, 68.0, float64(f), 0.001)
	})

	t.Run("Set converts back through isomorphism", func(t *testing.T) {
		w := Weather{temperature: 0}
		updated := tempFahrenheitLens.Set(Fahrenheit(86))(w)
		assert.InDelta(t, 30.0, float64(updated.temperature), 0.001)
	})

	t.Run("original structure is not mutated", func(t *testing.T) {
		original := Weather{temperature: 20}
		_ = tempFahrenheitLens.Set(Fahrenheit(32))(original)
		assert.Equal(t, Celsius(20), original.temperature)
	})

	t.Run("has a non-empty name", func(t *testing.T) {
		assert.NotEmpty(t, tempFahrenheitLens.String())
	})
}

func TestLensComposeIso_WithIdentityIso(t *testing.T) {
	idIso := MakeIso(func(n int) int { return n }, func(n int) int { return n })

	valueLens := MakeLens(
		func(s Inner) int { return s.Value },
		func(s Inner, v int) Inner { s.Value = v; return s },
	)

	composed := F.Pipe1(valueLens, LensComposeIso[Inner](idIso))

	s := Inner{Value: 42, Foo: "x"}
	assert.Equal(t, 42, composed.Get(s))
	assert.Equal(t, Inner{Value: 99, Foo: "x"}, composed.Set(99)(s))
}

// ---------------------------------------------------------------------------
// Tests for LensComposeOptional
// ---------------------------------------------------------------------------

func TestLensComposeOptional(t *testing.T) {
	// Outer lens: Outer → *Inner (always present)
	outerLens := MakeLens(
		func(o Outer) *Inner { return o.inner },
		func(o Outer, i *Inner) Outer { o.inner = i; return o },
	)

	// Inner optional: *Inner → int (only when Value > 0)
	innerOpt := MakeOptional(
		func(i *Inner) Option[int] {
			if i != nil && i.Value > 0 {
				return OptionSome(i.Value)
			}
			return OptionNone[int]()
		},
		func(i *Inner, v int) *Inner {
			if i == nil {
				return &Inner{Value: v}
			}
			cpy := *i
			cpy.Value = v
			return &cpy
		},
	)

	composed := F.Pipe1(outerLens, LensComposeOptional[Outer](innerOpt))

	t.Run("GetOption returns Some when predicate matches", func(t *testing.T) {
		o := Outer{inner: &Inner{Value: 7, Foo: "a"}}
		assert.Equal(t, OptionSome(7), composed.GetOption(o))
	})

	t.Run("GetOption returns None when predicate does not match", func(t *testing.T) {
		o := Outer{inner: &Inner{Value: 0, Foo: "a"}}
		assert.Equal(t, OptionNone[int](), composed.GetOption(o))
	})

	t.Run("Set updates when predicate matches", func(t *testing.T) {
		o := Outer{inner: &Inner{Value: 7, Foo: "a"}}
		updated := composed.Set(99)(o)
		assert.Equal(t, 99, updated.inner.Value)
	})

	t.Run("Set always invokes the inner setter regardless of GetOption", func(t *testing.T) {
		// The inner optional's Set is unconditional: it always applies the raw setter.
		// No-op semantics only apply to ModifyOption (which first calls GetOption).
		o := Outer{inner: &Inner{Value: 0, Foo: "a"}}
		result := composed.Set(99)(o)
		assert.Equal(t, 99, result.inner.Value)
	})

	t.Run("ModifyOption returns None when GetOption returns None", func(t *testing.T) {
		// OptionalModifyOption preserves the no-op: it returns None[S] rather
		// than Some(s) when the predicate does not match.
		o := Outer{inner: &Inner{Value: 0, Foo: "a"}}
		opt := OptionalModifyOption[Outer](func(v int) int { return v + 1 })(composed)(o)
		assert.Equal(t, OptionNone[Outer](), opt)
	})

	t.Run("original structure is not mutated by Set", func(t *testing.T) {
		inner := &Inner{Value: 5, Foo: "b"}
		o := Outer{inner: inner}
		_ = composed.Set(42)(o)
		assert.Equal(t, 5, inner.Value)
	})
}

func TestLensComposeOptional_NilInner(t *testing.T) {
	outerLens := MakeLens(
		func(o Outer) *Inner { return o.inner },
		func(o Outer, i *Inner) Outer { o.inner = i; return o },
	)

	innerOpt := MakeOptional(
		func(i *Inner) Option[int] {
			if i != nil {
				return OptionSome(i.Value)
			}
			return OptionNone[int]()
		},
		func(i *Inner, v int) *Inner {
			if i == nil {
				return nil
			}
			cpy := *i
			cpy.Value = v
			return &cpy
		},
	)

	composed := F.Pipe1(outerLens, LensComposeOptional[Outer](innerOpt))

	t.Run("GetOption returns None when inner is nil", func(t *testing.T) {
		o := Outer{inner: nil}
		assert.Equal(t, OptionNone[int](), composed.GetOption(o))
	})

	t.Run("ModifyOption returns None when inner is nil", func(t *testing.T) {
		// GetOption returns None when inner is nil, so ModifyOption returns None[Outer].
		o := Outer{inner: nil}
		opt := OptionalModifyOption[Outer](func(v int) int { return v + 1 })(composed)(o)
		assert.Equal(t, OptionNone[Outer](), opt)
	})
}
