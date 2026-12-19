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

package di

import (
	"errors"
	"fmt"
	"sync/atomic"
	"testing"

	A "github.com/IBM/fp-go/v2/array"
	DIE "github.com/IBM/fp-go/v2/di/erasure"
	F "github.com/IBM/fp-go/v2/function"
	IOR "github.com/IBM/fp-go/v2/ioresult"
	O "github.com/IBM/fp-go/v2/option"
	"github.com/IBM/fp-go/v2/result"
	"github.com/stretchr/testify/assert"
)

// counted returns an IOResult that counts how often it has been executed
func counted[A any](count *atomic.Int32, r Result[A]) IOResult[A] {
	return func() Result[A] {
		count.Add(1)
		return r
	}
}

func TestProviderArity_Success(t *testing.T) {
	one := MakeToken[int]("one")
	cases := []struct {
		n       int
		provide func(InjectionToken[int]) DIE.Provider
		withDef func(string) InjectionToken[int]
	}{
		{1, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider1(tok, one.Identity(), func(a1 int) IOResult[int] { return IOR.Of(a1) })
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault1(name, one.Identity(), func(a1 int) IOResult[int] { return IOR.Of(a1) })
		}},
		{2, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider2(tok, one.Identity(), one.Identity(), func(a1, a2 int) IOResult[int] { return IOR.Of(a1 + a2) })
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault2(name, one.Identity(), one.Identity(), func(a1, a2 int) IOResult[int] { return IOR.Of(a1 + a2) })
		}},
		{3, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider3(tok, one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3 int) IOResult[int] { return IOR.Of(a1 + a2 + a3) })
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault3(name, one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3 int) IOResult[int] { return IOR.Of(a1 + a2 + a3) })
		}},
		{4, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider4(tok, one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4 int) IOResult[int] { return IOR.Of(a1 + a2 + a3 + a4) })
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault4(name, one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4 int) IOResult[int] { return IOR.Of(a1 + a2 + a3 + a4) })
		}},
		{5, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider5(tok, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5 int) IOResult[int] { return IOR.Of(a1 + a2 + a3 + a4 + a5) })
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault5(name, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5 int) IOResult[int] { return IOR.Of(a1 + a2 + a3 + a4 + a5) })
		}},
		{6, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider6(tok, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6 int) IOResult[int] { return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6) })
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault6(name, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6 int) IOResult[int] { return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6) })
		}},
		{7, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider7(tok, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7 int) IOResult[int] { return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7) })
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault7(name, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7 int) IOResult[int] { return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7) })
		}},
		{8, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider8(tok, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8)
			})
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault8(name, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8)
			})
		}},
		{9, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider9(tok, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9)
			})
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault9(name, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9)
			})
		}},
		{10, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider10(tok, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10)
			})
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault10(name, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10)
			})
		}},
		{11, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider11(tok, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10 + a11)
			})
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault11(name, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10 + a11)
			})
		}},
		{12, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider12(tok, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10 + a11 + a12)
			})
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault12(name, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10 + a11 + a12)
			})
		}},
		{13, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider13(tok, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10 + a11 + a12 + a13)
			})
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault13(name, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10 + a11 + a12 + a13)
			})
		}},
		{14, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider14(tok, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10 + a11 + a12 + a13 + a14)
			})
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault14(name, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10 + a11 + a12 + a13 + a14)
			})
		}},
		{15, func(tok InjectionToken[int]) DIE.Provider {
			return MakeProvider15(tok, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10 + a11 + a12 + a13 + a14 + a15)
			})
		}, func(name string) InjectionToken[int] {
			return MakeTokenWithDefault15(name, one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), one.Identity(), func(a1, a2, a3, a4, a5, a6, a7, a8, a9, a10, a11, a12, a13, a14, a15 int) IOResult[int] {
				return IOR.Of(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8 + a9 + a10 + a11 + a12 + a13 + a14 + a15)
			})
		}},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("arity %d", c.n), func(t *testing.T) {
			tok := MakeToken[int](fmt.Sprintf("sum%d", c.n))
			inj := DIE.MakeInjector(A.From(ConstProvider(one, 1), c.provide(tok)))
			assert.Equal(t, result.Of(c.n), Resolve(tok)(inj)())

			def := c.withDef(fmt.Sprintf("default%d", c.n))
			inj = DIE.MakeInjector(A.From(ConstProvider(one, 2)))
			assert.Equal(t, result.Of(2*c.n), Resolve(def)(inj)())
		})
	}
}

func TestProvider_Memoised(t *testing.T) {
	t.Run("a shared dependency is resolved exactly once", func(t *testing.T) {
		var calls atomic.Int32
		base := MakeToken[int]("base")
		left := MakeToken[int]("left")
		right := MakeToken[int]("right")
		top := MakeToken[int]("top")

		inj := DIE.MakeInjector(A.From(
			MakeProvider0(base, counted(&calls, result.Of(10))),
			MakeProvider1(left, base.Identity(), F.Flow2(F.Identity[int], IOR.Of[int])),
			MakeProvider1(right, base.Identity(), F.Flow2(F.Identity[int], IOR.Of[int])),
			MakeProvider2(top, left.Identity(), right.Identity(), func(l, r int) IOResult[int] { return IOR.Of(l + r) }),
		))

		for range 5 {
			assert.Equal(t, result.Of(20), Resolve(top)(inj)())
			assert.Equal(t, result.Of(10), Resolve(base)(inj)())
		}
		assert.Equal(t, int32(1), calls.Load())
	})

	t.Run("nothing is resolved before the resolver is executed", func(t *testing.T) {
		var calls atomic.Int32
		tok := MakeToken[int]("lazy")
		inj := DIE.MakeInjector(A.From(MakeProvider0(tok, counted(&calls, result.Of(1)))))
		io := Resolve(tok)(inj)
		assert.Equal(t, int32(0), calls.Load())
		assert.Equal(t, result.Of(1), io())
		assert.Equal(t, result.Of(1), io())
		assert.Equal(t, int32(1), calls.Load())
	})

	t.Run("a lazy dependency is executed once on demand", func(t *testing.T) {
		var calls atomic.Int32
		dep := MakeToken[int]("dep")
		tok := MakeToken[IOResult[int]]("holder")
		inj := DIE.MakeInjector(A.From(
			MakeProvider0(dep, counted(&calls, result.Of(3))),
			MakeProvider1(tok, dep.IOEither(), IOR.Of[IOResult[int]]),
		))
		lazy := F.Pipe1(Resolve(tok)(inj)(), result.GetOrElse(func(err error) IOResult[int] { t.Fatal(err); return nil }))
		assert.Equal(t, int32(0), calls.Load())
		assert.Equal(t, result.Of(3), lazy())
		assert.Equal(t, result.Of(3), lazy())
		assert.Equal(t, int32(1), calls.Load())
	})
}

func TestProvider_Failure(t *testing.T) {
	cause := errors.New("cause")
	dep := MakeToken[int]("failing")
	failing := MakeProvider0(dep, IOR.Left[int](cause))

	t.Run("a required dependency error is propagated", func(t *testing.T) {
		var calls atomic.Int32
		tok := MakeToken[int]("dependant")
		inj := DIE.MakeInjector(A.From(failing, MakeProvider1(tok, dep.Identity(), func(i int) IOResult[int] {
			return counted(&calls, result.Of(i))
		})))
		err := F.Pipe1(Resolve(tok)(inj)(), result.Fold(F.Identity[error], func(int) error { t.Fatal("expected failure"); return nil }))
		assert.ErrorIs(t, err, cause)
		assert.Equal(t, int32(0), calls.Load())
	})

	t.Run("an optional dependency error yields None", func(t *testing.T) {
		tok := MakeToken[Option[int]]("optional")
		inj := DIE.MakeInjector(A.From(failing, MakeProvider1(tok, dep.Option(), IOR.Of[Option[int]])))
		assert.Equal(t, result.Of(O.None[int]()), Resolve(tok)(inj)())
	})

	t.Run("a lazy dependency error surfaces when executed", func(t *testing.T) {
		tok := MakeToken[IOResult[int]]("lazy")
		inj := DIE.MakeInjector(A.From(failing, MakeProvider1(tok, dep.IOEither(), IOR.Of[IOResult[int]])))
		lazy := F.Pipe1(Resolve(tok)(inj)(), result.GetOrElse(func(err error) IOResult[int] { t.Fatal(err); return nil }))
		assert.Equal(t, result.Left[int](cause), lazy())
	})

	t.Run("a lazy optional dependency error yields None when executed", func(t *testing.T) {
		tok := MakeToken[IOOption[int]]("lazyopt")
		inj := DIE.MakeInjector(A.From(failing, MakeProvider1(tok, dep.IOOption(), IOR.Of[IOOption[int]])))
		lazy := F.Pipe1(Resolve(tok)(inj)(), result.GetOrElse(func(err error) IOOption[int] { t.Fatal(err); return nil }))
		assert.Equal(t, O.None[int](), lazy())
	})

	t.Run("RunMain propagates the error", func(t *testing.T) {
		assert.ErrorIs(t, RunMain(A.From(MakeProvider0(InjMain, IOR.Left[any](cause))))(), cause)
		assert.NoError(t, RunMain(A.From(ConstProvider[any](InjMain, 1)))())
	})

	t.Run("a wrongly typed value is rejected", func(t *testing.T) {
		tok := MakeToken[int]("typed")
		inj := DIE.MakeInjector(A.From(DIE.MakeProvider(tok, MakeProviderFactory0(IOR.Of("not an int")))))
		assert.True(t, result.IsLeft(Resolve(tok)(inj)()))
	})
}

func TestProviderResolutionOrder_Characterisation(t *testing.T) {
	t.Run("the last provider registered for a token wins", func(t *testing.T) {
		tok := MakeToken[int]("dup")
		inj := DIE.MakeInjector(A.From(ConstProvider(tok, 1), ConstProvider(tok, 2)))
		assert.Equal(t, result.Of(2), Resolve(tok)(inj)())
	})

	t.Run("item providers are collected in registration order", func(t *testing.T) {
		multi := MakeMultiToken[int]("items")
		inj := DIE.MakeInjector(A.From(
			ConstProvider(multi.Item(), 3),
			ConstProvider(multi.Item(), 1),
			ConstProvider(multi.Item(), 2),
		))
		assert.Equal(t, result.Of([]int{3, 1, 2}), Resolve(multi.Container())(inj)())
	})

	t.Run("dependencies are resolved before the provider runs", func(t *testing.T) {
		var order []string
		dep := MakeToken[int]("first")
		tok := MakeToken[int]("second")
		inj := DIE.MakeInjector(A.From(
			MakeProvider0(dep, func() Result[int] { order = append(order, "first"); return result.Of(1) }),
			MakeProvider1(tok, dep.Identity(), func(i int) IOResult[int] {
				return func() Result[int] { order = append(order, "second"); return result.Of(i + 1) }
			}),
		))
		assert.Equal(t, result.Of(2), Resolve(tok)(inj)())
		assert.Equal(t, []string{"first", "second"}, order)
	})

	t.Run("a missing provider names the dependency", func(t *testing.T) {
		tok := MakeToken[int]("absent")
		assert.Equal(t, result.Left[int](errors.New("no provider for dependency [absent]")), Resolve(tok)(DIE.MakeInjector(DIE.Empty))())
	})
}

func TestTokenFlags_Characterisation(t *testing.T) {
	flags := func(tok InjectionToken[int]) []int {
		return []int{tok.Identity().Flag(), tok.Option().Flag(), tok.IOEither().Flag(), tok.IOOption().Flag()}
	}
	names := func(tok InjectionToken[int]) []string {
		return []string{tok.String(), tok.Option().String(), tok.IOEither().String(), tok.IOOption().String()}
	}
	ids := func(tok InjectionToken[int]) []string {
		return []string{tok.Id(), tok.Option().Id(), tok.IOEither().Id(), tok.IOOption().Id()}
	}

	t.Run("plain token", func(t *testing.T) {
		tok := MakeToken[int]("T")
		assert.Equal(t, []int{DIE.IDENTITY, DIE.OPTION, DIE.IOEITHER, DIE.IOOPTION}, flags(tok))
		assert.Equal(t, []string{"T", "Option[T]", "IOEither[T]", "IOOption[T]"}, names(tok))
		assert.Equal(t, []string{tok.Id(), tok.Id(), tok.Id(), tok.Id()}, ids(tok))
		assert.True(t, O.IsNone(tok.Option().ProviderFactory()))
	})

	t.Run("token with default shares the provider factory", func(t *testing.T) {
		tok := MakeTokenWithDefault0("D", IOR.Of(1))
		assert.True(t, O.IsSome(tok.ProviderFactory()))
		assert.True(t, O.IsSome(tok.Option().ProviderFactory()))
		assert.True(t, O.IsSome(tok.IOEither().ProviderFactory()))
		assert.True(t, O.IsSome(tok.IOOption().ProviderFactory()))
	})

	t.Run("multi token", func(t *testing.T) {
		multi := MakeMultiToken[int]("M")
		item := multi.Item()
		assert.Equal(t, []int{DIE.ITEM | DIE.IDENTITY, DIE.ITEM | DIE.OPTION, DIE.ITEM | DIE.IOEITHER, DIE.ITEM | DIE.IOOPTION}, flags(item))
		assert.Equal(t, []string{"Item[M]", "Option[Item[M]]", "IOEither[Item[M]]", "IOOption[Item[M]]"}, names(item))

		container := multi.Container()
		assert.Equal(t, []int{
			DIE.MULTI | DIE.IDENTITY,
			DIE.MULTI | DIE.OPTION,
			DIE.OPTION | DIE.IOEITHER,
			DIE.OPTION | DIE.IOOPTION,
		}, []int{container.Identity().Flag(), container.Option().Flag(), container.IOEither().Flag(), container.IOOption().Flag()})
		assert.Equal(t, []string{"Container[M]", "Option[Container[M]]", "IOEither[Container[M]]", "IOOption[Container[M]]"},
			[]string{container.String(), container.Option().String(), container.IOEither().String(), container.IOOption().String()})
		assert.Equal(t, item.Id(), container.Id())
		assert.Equal(t, container.Id(), container.IOOption().Id())
		assert.True(t, O.IsNone(container.ProviderFactory()))
	})
}
