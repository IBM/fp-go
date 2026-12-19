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

package lens_test

import (
	"fmt"
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	I "github.com/IBM/fp-go/v2/identity"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/optics/lens"
	LT "github.com/IBM/fp-go/v2/optics/lens/testing"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/stretchr/testify/assert"
)

type (
	ltAddress struct {
		Street string
		Num    int
	}

	ltPerson struct {
		Name    string
		Address ltAddress
	}
)

var (
	ltPersonName = lens.MakeLens(
		func(p ltPerson) string { return p.Name },
		func(p ltPerson, n string) ltPerson { p.Name = n; return p },
	)
	ltPersonAddress = lens.MakeLensWithName(
		func(p ltPerson) ltAddress { return p.Address },
		func(p ltPerson, a ltAddress) ltPerson { p.Address = a; return p },
		"Person.Address",
	)
	ltAddressStreet = lens.MakeLensCurried(
		func(a ltAddress) string { return a.Street },
		func(s string) func(ltAddress) ltAddress {
			return func(a ltAddress) ltAddress { a.Street = s; return a }
		},
	)
	ltAddressNum = lens.MakeLensCurriedWithName(
		func(a ltAddress) int { return a.Num },
		func(n int) func(ltAddress) ltAddress {
			return func(a ltAddress) ltAddress { a.Num = n; return a }
		},
		"Address.Num",
	)

	ltPersonEq  = EQ.FromStrictEquals[ltPerson]()
	ltAddressEq = EQ.FromStrictEquals[ltAddress]()
	ltPtrEq     = EQ.FromEquals(func(l, r *ltAddress) bool { return *l == *r })

	ltSamplePerson = ltPerson{Name: "Alice", Address: ltAddress{Street: "Main", Num: 1}}
)

func ltAtoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func getNumRef(a *ltAddress) int { return a.Num }

func setNumRef(a *ltAddress, n int) *ltAddress { a.Num = n; return a }

func setNumRefCurried(n int) lens.Endomorphism[*ltAddress] {
	return func(a *ltAddress) *ltAddress { a.Num = n; return a }
}

func TestMakeLens_Success(t *testing.T) {
	t.Run("value lenses get and set", func(t *testing.T) {
		assert.Equal(t, "Alice", ltPersonName.Get(ltSamplePerson))
		assert.Equal(t, "Bob", ltPersonName.Set("Bob")(ltSamplePerson).Name)
		assert.Equal(t, "Alice", ltSamplePerson.Name)
		assert.Equal(t, "Oak", ltAddressStreet.Set("Oak")(ltSamplePerson.Address).Street)
		assert.Equal(t, 7, ltAddressNum.Set(7)(ltSamplePerson.Address).Num)
	})

	t.Run("names", func(t *testing.T) {
		assert.Equal(t, "Lens", ltPersonName.String())
		assert.Equal(t, "Person.Address", ltPersonAddress.String())
		assert.Equal(t, "Lens", ltAddressStreet.String())
		assert.Equal(t, "Address.Num", ltAddressNum.String())
		assert.Equal(t, "Address.Num", fmt.Sprintf("%s", ltAddressNum))
	})

	t.Run("lens laws hold for value lenses", func(t *testing.T) {
		LT.AssertLaws(t, EQ.FromStrictEquals[string](), ltPersonEq)(ltPersonName)(ltSamplePerson, "Bob")
		LT.AssertLaws(t, ltAddressEq, ltPersonEq)(ltPersonAddress)(ltSamplePerson, ltAddress{Street: "Oak", Num: 2})
		LT.AssertLaws(t, EQ.FromStrictEquals[string](), ltAddressEq)(ltAddressStreet)(ltSamplePerson.Address, "Oak")
		LT.AssertLaws(t, EQ.FromStrictEquals[int](), ltAddressEq)(ltAddressNum)(ltSamplePerson.Address, 9)
	})
}

func TestMakeLensRef_Success(t *testing.T) {
	ref := map[string]lens.Lens[*ltAddress, int]{
		"MakeLensRef":                 lens.MakeLensRef(getNumRef, setNumRef),
		"MakeLensRefWithName":         lens.MakeLensRefWithName(getNumRef, setNumRef, "Num"),
		"MakeLensRefCurried":          lens.MakeLensRefCurried(getNumRef, setNumRefCurried),
		"MakeLensRefCurriedWithName":  lens.MakeLensRefCurriedWithName(getNumRef, setNumRefCurried, "Num"),
		"MakeLensCurriedRefWithName":  lens.MakeLensCurriedRefWithName(getNumRef, setNumRefCurried, "Num"),
		"MakeLensWithEq":              lens.MakeLensWithEq(EQ.FromStrictEquals[int](), getNumRef, setNumRef),
		"MakeLensWithEqWithName":      lens.MakeLensWithEqWithName(EQ.FromStrictEquals[int](), getNumRef, setNumRef, "Num"),
		"MakeLensStrict":              lens.MakeLensStrict(getNumRef, setNumRef),
		"MakeLensStrictWithName":      lens.MakeLensStrictWithName(getNumRef, setNumRef, "Num"),
		"Compose(Id) of MakeLensRef":  F.Pipe1(lens.IdRef[ltAddress](), lens.Compose[*ltAddress](lens.MakeLensRef(getNumRef, setNumRef))),
		"ComposeRef(Id) of MakeLensR": F.Pipe1(lens.IdRef[ltAddress](), lens.ComposeRef[ltAddress](lens.MakeLensRef(getNumRef, setNumRef))),
	}
	for name, l := range ref {
		t.Run(name, func(t *testing.T) {
			orig := &ltAddress{Street: "Main", Num: 1}
			updated := l.Set(5)(orig)
			assert.Equal(t, 5, updated.Num)
			assert.Equal(t, "Main", updated.Street)
			// copy on write: the original is never mutated
			assert.Equal(t, 1, orig.Num)
			assert.NotSame(t, orig, updated)
			assert.Equal(t, 1, l.Get(orig))
			LT.AssertLaws(t, EQ.FromStrictEquals[int](), ltPtrEq)(l)(orig, 3)
		})
	}
}

func TestMakeLensRef_EdgeCases(t *testing.T) {
	t.Run("nil pointer falls back to the empty value", func(t *testing.T) {
		for _, l := range []lens.Lens[*ltAddress, int]{
			lens.MakeLensRef(getNumRef, setNumRef),
			lens.MakeLensRefCurried(getNumRef, setNumRefCurried),
			lens.MakeLensStrict(getNumRef, setNumRef),
		} {
			updated := l.Set(4)(nil)
			assert.Equal(t, &ltAddress{Num: 4}, updated)
		}
	})

	t.Run("eq lenses return the same pointer for equal values", func(t *testing.T) {
		orig := &ltAddress{Street: "Main", Num: 1}
		assert.Same(t, orig, lens.MakeLensStrict(getNumRef, setNumRef).Set(1)(orig))
		assert.Same(t, orig, lens.MakeLensWithEq(EQ.FromStrictEquals[int](), getNumRef, setNumRef).Set(1)(orig))
		assert.Same(t, orig, lens.MakeLensStrictWithName(getNumRef, setNumRef, "Num").Set(1)(orig))
		assert.NotSame(t, orig, lens.MakeLensRef(getNumRef, setNumRef).Set(1)(orig))
	})

	t.Run("names of pointer lenses", func(t *testing.T) {
		assert.Equal(t, "Num", lens.MakeLensStrictWithName(getNumRef, setNumRef, "Num").String())
		assert.Equal(t, "Lens", lens.MakeLensRef(getNumRef, setNumRef).String())
	})
}

func TestId_Success(t *testing.T) {
	t.Run("Id", func(t *testing.T) {
		id := lens.Id[ltPerson]()
		assert.Equal(t, ltSamplePerson, id.Get(ltSamplePerson))
		other := ltPerson{Name: "Bob"}
		assert.Equal(t, other, id.Set(other)(ltSamplePerson))
		assert.Equal(t, "LensIdentity", id.String())
		LT.AssertLaws(t, ltPersonEq, ltPersonEq)(id)(ltSamplePerson, other)
	})

	t.Run("IdRef", func(t *testing.T) {
		id := lens.IdRef[ltAddress]()
		orig := &ltAddress{Street: "Main", Num: 1}
		assert.Same(t, orig, id.Get(orig))
		other := &ltAddress{Street: "Oak", Num: 2}
		assert.Equal(t, other, id.Set(other)(orig))
		assert.Equal(t, &ltAddress{Street: "Main", Num: 1}, orig)
		LT.AssertLaws(t, ltPtrEq, ltPtrEq)(id)(orig, other)
	})
}

func TestCompose_Success(t *testing.T) {
	street := F.Pipe1(ltPersonAddress, lens.Compose[ltPerson](ltAddressStreet))

	t.Run("get and set through the composition", func(t *testing.T) {
		assert.Equal(t, "Main", street.Get(ltSamplePerson))
		updated := street.Set("Oak")(ltSamplePerson)
		assert.Equal(t, ltPerson{Name: "Alice", Address: ltAddress{Street: "Oak", Num: 1}}, updated)
		assert.Equal(t, "Main", ltSamplePerson.Address.Street)
	})

	t.Run("name of the composition", func(t *testing.T) {
		assert.Equal(t, "LensCompose[Person.Address -> Lens]", street.String())
	})

	t.Run("lens laws hold for the composition", func(t *testing.T) {
		LT.AssertLaws(t, EQ.FromStrictEquals[string](), ltPersonEq)(street)(ltSamplePerson, "Oak")
	})
}

func TestCompose_Laws(t *testing.T) {
	t.Run("composition laws", func(t *testing.T) {
		LT.AssertComposeLaws(t, ltAddressEq, EQ.FromStrictEquals[int](), ltPersonEq)(ltPersonAddress, ltAddressNum)(
			ltSamplePerson,
			ltAddress{Street: "Oak", Num: 2},
			42,
		)
	})

	t.Run("associativity", func(t *testing.T) {
		digits := lens.IMap[int](strconv.Itoa, ltAtoi)(lens.Id[int]())
		left := F.Pipe2(ltPersonAddress, lens.Compose[ltPerson](ltAddressNum), lens.Compose[ltPerson](digits))
		right := F.Pipe1(ltPersonAddress, lens.Compose[ltPerson](F.Pipe1(ltAddressNum, lens.Compose[ltAddress](digits))))
		assert.Equal(t, left.Get(ltSamplePerson), right.Get(ltSamplePerson))
		for i := range 5 {
			s := strconv.Itoa(i * 11)
			assert.Equal(t, left.Set(s)(ltSamplePerson), right.Set(s)(ltSamplePerson))
		}
	})
}

func TestModify_Success(t *testing.T) {
	t.Run("Modify applies the function to the focus", func(t *testing.T) {
		updated := F.Pipe2(
			F.Pipe1(ltPersonAddress, lens.Compose[ltPerson](ltAddressNum)),
			lens.Modify[ltPerson](N.Add(10)),
			I.Ap[ltPerson](ltSamplePerson),
		)
		assert.Equal(t, 11, updated.Address.Num)
		assert.Equal(t, 1, ltSamplePerson.Address.Num)
	})

	t.Run("Modify with identity is identity", func(t *testing.T) {
		assert.Equal(t, ltSamplePerson, lens.Modify[ltPerson](F.Identity[string])(ltPersonName)(ltSamplePerson))
	})

	t.Run("Set sets a constant", func(t *testing.T) {
		assert.Equal(t, "Carol", lens.Set[ltPerson]("Carol")(ltPersonName)(ltSamplePerson).Name)
	})

	t.Run("Modify equals Set of the modified Get", func(t *testing.T) {
		f := N.Mul(3)
		assert.Equal(t,
			ltAddressNum.Set(f(ltAddressNum.Get(ltSamplePerson.Address)))(ltSamplePerson.Address),
			lens.Modify[ltAddress](f)(ltAddressNum)(ltSamplePerson.Address),
		)
	})
}

func TestModifyF_Success(t *testing.T) {
	modify := lens.ModifyF[ltAddress, int](O.Map[int, ltAddress])

	t.Run("Some updates the structure", func(t *testing.T) {
		assert.Equal(t,
			O.Some(ltAddress{Street: "Main", Num: 2}),
			modify(F.Flow2(N.Add(1), O.Some[int]))(ltAddressNum)(ltSamplePerson.Address),
		)
	})

	t.Run("ModifyF with Some is Modify", func(t *testing.T) {
		for i := range 4 {
			a := ltAddress{Num: i}
			assert.Equal(t, O.Some(lens.Modify[ltAddress](N.Mul(2))(ltAddressNum)(a)), modify(F.Flow2(N.Mul(2), O.Some[int]))(ltAddressNum)(a))
		}
	})
}

func TestModifyF_Failure(t *testing.T) {
	modify := lens.ModifyF[ltAddress, int](O.Map[int, ltAddress])
	assert.Equal(t, O.None[ltAddress](), modify(F.Constant1[int](O.None[int]()))(ltAddressNum)(ltSamplePerson.Address))
}

func TestIMap_Success(t *testing.T) {
	asString := F.Pipe1(ltAddressNum, lens.IMap[ltAddress](strconv.Itoa, ltAtoi))

	t.Run("get and set", func(t *testing.T) {
		assert.Equal(t, "1", asString.Get(ltSamplePerson.Address))
		assert.Equal(t, 12, asString.Set("12")(ltSamplePerson.Address).Num)
	})

	t.Run("name", func(t *testing.T) {
		assert.Equal(t, "IMap[Address.Num]", asString.String())
	})

	t.Run("lens laws", func(t *testing.T) {
		LT.AssertLaws(t, EQ.FromStrictEquals[string](), ltAddressEq)(asString)(ltSamplePerson.Address, "7")
	})

	t.Run("IMap with identities behaves like the original lens", func(t *testing.T) {
		same := lens.IMap[ltAddress](F.Identity[int], F.Identity[int])(ltAddressNum)
		for i := range 3 {
			assert.Equal(t, ltAddressNum.Set(i)(ltSamplePerson.Address), same.Set(i)(ltSamplePerson.Address))
		}
		assert.Equal(t, ltAddressNum.Get(ltSamplePerson.Address), same.Get(ltSamplePerson.Address))
	})
}
