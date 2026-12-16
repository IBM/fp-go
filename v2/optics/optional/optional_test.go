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

package optional

import (
	"fmt"
	"strconv"
	"testing"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/identity"
	N "github.com/IBM/fp-go/v2/number"
	OT "github.com/IBM/fp-go/v2/optics/optional/testing"
	O "github.com/IBM/fp-go/v2/option"
	R "github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

type (
	person struct {
		name string
		age  int
	}

	wrapper struct {
		inner *person
	}
)

var (
	eqPerson = EQ.FromStrictEquals[person]()
	eqInt    = EQ.FromStrictEquals[int]()
	eqString = EQ.FromStrictEquals[string]()

	// nameOptional focuses on non empty names; Set is a no-op otherwise
	nameOptional = FromPredicate[person](func(s string) bool { return s != "" })(
		func(p person) string { return p.name },
		func(p person, name string) person {
			p.name = name
			return p
		},
	)

	agePtrOptional = FromPredicateRef[person](N.MoreThan(0))(
		func(p *person) int { return p.age },
		func(p *person, age int) *person {
			p.age = age
			return p
		},
	)

	innerOptional = MakeOptional(
		func(w wrapper) O.Option[*person] { return O.FromNillable(w.inner) },
		func(w wrapper, p *person) wrapper {
			w.inner = p
			return w
		},
	)
)

func TestMakeOptional_Success(t *testing.T) {
	t.Run("MakeOptional", func(t *testing.T) {
		w := wrapper{inner: &person{name: "a"}}
		assert.Equal(t, O.Of(w.inner), innerOptional.GetOption(w))
		p := &person{name: "b"}
		assert.Equal(t, p, innerOptional.Set(p)(w).inner)
		assert.Equal(t, "GenericOptional", fmt.Sprint(innerOptional))
	})

	t.Run("MakeOptionalCurried", func(t *testing.T) {
		o := MakeOptionalCurried(
			func(p person) O.Option[int] { return O.Of(p.age) },
			func(a int) func(person) person {
				return func(p person) person {
					p.age = a
					return p
				}
			},
		)
		assert.Equal(t, O.Of(3), o.GetOption(person{age: 3}))
		assert.Equal(t, person{age: 4}, o.Set(4)(person{age: 3}))
		assert.Equal(t, "GenericOptional", fmt.Sprint(o))
	})

	t.Run("MakeOptionalWithName", func(t *testing.T) {
		o := MakeOptionalWithName(
			func(p person) O.Option[int] { return O.Of(p.age) },
			func(p person, a int) person {
				p.age = a
				return p
			},
			"age",
		)
		assert.Equal(t, person{age: 4}, o.Set(4)(person{age: 3}))
		assert.Equal(t, "age", fmt.Sprint(o))
	})

	t.Run("MakeOptionalCurriedWithName", func(t *testing.T) {
		o := MakeOptionalCurriedWithName(
			func(p person) O.Option[int] { return O.Of(p.age) },
			func(a int) func(person) person {
				return func(p person) person {
					p.age = a
					return p
				}
			},
			"age",
		)
		assert.Equal(t, person{age: 4}, o.Set(4)(person{age: 3}))
		assert.Equal(t, "age", fmt.Sprint(o))
	})
}

func TestMakeOptionalRef_Success(t *testing.T) {
	setAge := func(p *person, a int) *person {
		p.age = a
		return p
	}
	getAge := func(p *person) O.Option[int] { return O.Of(p.age) }

	t.Run("MakeOptionalRef copies before set", func(t *testing.T) {
		o := MakeOptionalRef(getAge, setAge)
		p := &person{age: 1}
		q := o.Set(2)(p)
		assert.Equal(t, 1, p.age)
		assert.Equal(t, 2, q.age)
		assert.Equal(t, O.Of(1), o.GetOption(p))
	})

	t.Run("MakeOptionalRefWithName", func(t *testing.T) {
		o := MakeOptionalRefWithName(getAge, setAge, "age")
		p := &person{age: 1}
		assert.Equal(t, 2, o.Set(2)(p).age)
		assert.Equal(t, 1, p.age)
		assert.Equal(t, "age", fmt.Sprint(o))
	})

	t.Run("MakeOptionalRefCurriedWithName", func(t *testing.T) {
		o := MakeOptionalRefCurriedWithName(getAge, F.Bind2of2(setAge), "age")
		p := &person{age: 1}
		assert.Equal(t, 2, o.Set(2)(p).age)
		assert.Equal(t, 1, p.age)
		assert.Equal(t, "age", fmt.Sprint(o))
	})
}

func TestMakeOptionalRef_EdgeCases(t *testing.T) {
	o := MakeOptionalRef(
		func(p *person) O.Option[int] { return O.Of(p.age) },
		func(p *person, a int) *person {
			p.age = a
			return p
		},
	)
	t.Run("nil pointer yields None", func(t *testing.T) {
		assert.Equal(t, O.None[int](), o.GetOption(nil))
	})
	t.Run("nil pointer set is a no-op", func(t *testing.T) {
		assert.Nil(t, o.Set(1)(nil))
	})
}

func TestId_Success(t *testing.T) {
	t.Run("Id", func(t *testing.T) {
		o := Id[int]()
		assert.Equal(t, O.Of(1), o.GetOption(1))
		assert.Equal(t, 2, o.Set(2)(1))
		assert.Equal(t, "Identity", fmt.Sprint(o))
	})
	t.Run("IdRef", func(t *testing.T) {
		o := IdRef[person]()
		p := &person{age: 1}
		q := &person{age: 2}
		assert.Equal(t, O.Of(p), o.GetOption(p))
		assert.Equal(t, O.None[*person](), o.GetOption(nil))
		assert.Equal(t, q, o.Set(q)(p))
	})
}

func TestFromPredicate_Success(t *testing.T) {
	t.Run("matches", func(t *testing.T) {
		assert.Equal(t, O.Of("a"), nameOptional.GetOption(person{name: "a"}))
		assert.Equal(t, person{name: "b"}, nameOptional.Set("b")(person{name: "a"}))
	})
	t.Run("ref matches and copies", func(t *testing.T) {
		p := &person{age: 1}
		assert.Equal(t, O.Of(1), agePtrOptional.GetOption(p))
		assert.Equal(t, 5, agePtrOptional.Set(5)(p).age)
		assert.Equal(t, 1, p.age)
	})
}

func TestFromPredicate_Failure(t *testing.T) {
	t.Run("no match is None and Set is a no-op", func(t *testing.T) {
		p := person{age: 3}
		assert.Equal(t, O.None[string](), nameOptional.GetOption(p))
		assert.Equal(t, p, nameOptional.Set("b")(p))
	})
	t.Run("ref no match", func(t *testing.T) {
		p := &person{age: 0}
		assert.Equal(t, O.None[int](), agePtrOptional.GetOption(p))
		assert.Equal(t, p, agePtrOptional.Set(5)(p))
	})
}

func TestCompose_Success(t *testing.T) {
	t.Run("Compose", func(t *testing.T) {
		withAge := MakeOptional(
			func(p *person) O.Option[int] { return O.Of(p.age) },
			func(p *person, a int) *person { return &person{name: p.name, age: a} },
		)
		o := F.Pipe1(innerOptional, Compose[wrapper](withAge))
		w := wrapper{inner: &person{name: "x", age: 1}}
		assert.Equal(t, O.Of(1), o.GetOption(w))
		assert.Equal(t, person{name: "x", age: 2}, *o.Set(2)(w).inner)
		assert.Equal(t, 1, w.inner.age)
	})
	t.Run("ComposeRef", func(t *testing.T) {
		outer := MakeOptionalRef(
			func(p *person) O.Option[person] { return O.Of(*p) },
			func(p *person, q person) *person {
				*p = q
				return p
			},
		)
		o := F.Pipe1(outer, ComposeRef[person](nameOptional))
		p := &person{name: "a"}
		assert.Equal(t, O.Of("a"), o.GetOption(p))
		assert.Equal(t, "b", o.Set("b")(p).name)
		assert.Equal(t, "a", p.name)
	})
}

func TestCompose_Failure(t *testing.T) {
	withAge := MakeOptional(
		func(p *person) O.Option[int] { return O.Of(p.age) },
		func(p *person, a int) *person { return &person{name: p.name, age: a} },
	)
	o := F.Pipe1(innerOptional, Compose[wrapper](withAge))
	w := wrapper{}
	assert.Equal(t, O.None[int](), o.GetOption(w))
	assert.Equal(t, w, o.Set(2)(w))
}

func TestIMap_Success(t *testing.T) {
	o := F.Pipe1(nameOptional, IMap[person](func(s string) []byte { return []byte(s) }, func(b []byte) string { return string(b) }))
	assert.Equal(t, O.Of([]byte("a")), o.GetOption(person{name: "a"}))
	assert.Equal(t, person{name: "b"}, o.Set([]byte("b"))(person{name: "a"}))
	assert.Equal(t, O.None[[]byte](), o.GetOption(person{}))
	assert.Equal(t, person{}, o.Set([]byte("b"))(person{}))
}

func TestIChain_Success(t *testing.T) {
	atoi := F.Flow2(R.Eitherize1(strconv.Atoi), R.ToOption[int])
	o := F.Pipe1(nameOptional, IChain[person](atoi, F.Flow2(strconv.Itoa, O.Of[string])))
	assert.Equal(t, O.Of(12), o.GetOption(person{name: "12"}))
	assert.Equal(t, O.None[int](), o.GetOption(person{name: "x"}))
	assert.Equal(t, person{name: "13"}, o.Set(13)(person{name: "12"}))
}

func TestIChain_Failure(t *testing.T) {
	t.Run("reverse mapping None keeps source", func(t *testing.T) {
		o := F.Pipe1(nameOptional, IChain[person](O.Of[string], F.Constant1[string](O.None[string]())))
		assert.Equal(t, person{name: "a"}, o.Set("b")(person{name: "a"}))
	})
}

func TestIChainAny_Success(t *testing.T) {
	o := F.Pipe1(Id[any](), IChainAny[any, int]())
	t.Run("matching type", func(t *testing.T) {
		assert.Equal(t, O.Of(1), o.GetOption(any(1)))
		assert.Equal(t, any(2), o.Set(2)(any(1)))
	})
	t.Run("non matching type", func(t *testing.T) {
		assert.Equal(t, O.None[int](), o.GetOption(any("a")))
		assert.Equal(t, any(2), o.Set(2)(any("a")))
	})
}

func TestModifyOption_Success(t *testing.T) {
	t.Run("ModifyOption on match", func(t *testing.T) {
		assert.Equal(t, O.Of(person{name: "aa"}), ModifyOption[person](func(s string) string { return s + s })(nameOptional)(person{name: "a"}))
	})
	t.Run("SetOption on match", func(t *testing.T) {
		assert.Equal(t, O.Of(person{name: "b"}), SetOption[person]("b")(nameOptional)(person{name: "a"}))
	})
}

func TestModifyOption_Failure(t *testing.T) {
	assert.Equal(t, O.None[person](), ModifyOption[person](F.Identity[string])(nameOptional)(person{}))
	assert.Equal(t, O.None[person](), SetOption[person]("b")(nameOptional)(person{}))
}

func TestAsTraversal_Success(t *testing.T) {
	tr := AsTraversal[func(func(string) string) func(person) person](identity.Of[person], identity.Map[string, person])(nameOptional)
	assert.Equal(t, person{name: "ab"}, tr(func(s string) string { return s + "b" })(person{name: "a"}))
	assert.Equal(t, person{age: 1}, tr(func(s string) string { return s + "b" })(person{age: 1}))
}

func TestOptional_Laws(t *testing.T) {
	t.Run("FromPredicate", func(t *testing.T) {
		laws := OT.AssertStrictLaws(t, eqString, eqPerson)(nameOptional)
		for _, p := range []person{{}, {name: "a"}, {name: "b", age: 2}} {
			assert.True(t, laws(p, "x", "y"))
		}
	})
	t.Run("Id", func(t *testing.T) {
		laws := OT.AssertStrictLaws(t, eqInt, eqInt)(Id[int]())
		for i := range 5 {
			assert.True(t, laws(i, i+1, i+2))
		}
	})
	t.Run("IMap", func(t *testing.T) {
		o := F.Pipe1(Id[int](), IMap[int](N.Add(1), N.Sub(1)))
		laws := OT.AssertStrictLaws(t, eqInt, eqInt)(o)
		for i := range 5 {
			assert.True(t, laws(i, i*2, i*3))
		}
	})
	t.Run("Compose", func(t *testing.T) {
		eqWrapper := EQ.FromEquals(func(l, r wrapper) bool {
			return (l.inner == nil && r.inner == nil) || (l.inner != nil && r.inner != nil && *l.inner == *r.inner)
		})
		withName := MakeOptional(
			func(p *person) O.Option[string] { return O.Of(p.name) },
			func(p *person, n string) *person { return &person{name: n, age: p.age} },
		)
		laws := OT.AssertStrictLaws(t, eqString, eqWrapper)(F.Pipe1(innerOptional, Compose[wrapper](withName)))
		for _, w := range []wrapper{{}, {inner: &person{name: "a"}}} {
			assert.True(t, laws(w, "x", "y"))
		}
	})
}
