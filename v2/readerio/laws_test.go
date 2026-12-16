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

package readerio

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	EQ "github.com/IBM/fp-go/v2/eq"
	F "github.com/IBM/fp-go/v2/function"
	"github.com/IBM/fp-go/v2/internal/utils"
	"github.com/IBM/fp-go/v2/io"
	N "github.com/IBM/fp-go/v2/number"
	"github.com/IBM/fp-go/v2/reader"
	"github.com/stretchr/testify/assert"
)

// tracer records the reader and IO steps of probe computations in order.
type tracer struct {
	mu    sync.Mutex
	steps []string
}

func (tr *tracer) add(s string) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.steps = append(tr.steps, s)
}

func (tr *tracer) get() []string {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return append([]string(nil), tr.steps...)
}

// probe records "name:r" when the environment is applied and "name:io" when the IO runs.
func probe[A any](tr *tracer, name string, a A) ReaderIO[int, A] {
	return func(r int) IO[A] {
		tr.add(name + ":r")
		return func() A {
			tr.add(name + ":io")
			return a
		}
	}
}

// kprobe is a Kleisli arrow that records its invocation and returns a probe.
func kprobe[A, B any](tr *tracer, name string, f func(A) B) Kleisli[int, A, B] {
	return func(a A) ReaderIO[int, B] {
		tr.add(name + ":f")
		return probe(tr, name, f(a))
	}
}

func eqRIO[A comparable](r int) EQ.Eq[ReaderIO[int, A]] {
	return Eq[int](EQ.FromStrictEquals[A]())(r)
}

func TestMonadMorphism_FromIO(t *testing.T) {
	eq := eqRIO[int](7)
	f := F.Flow2(N.Mul(3), io.Of[int])

	t.Run("preserves Of", func(t *testing.T) {
		for i := range 5 {
			assert.True(t, eq.Equals(FromIO[int](io.Of(i)), Of[int](i)))
		}
	})

	t.Run("preserves Chain", func(t *testing.T) {
		for i := range 5 {
			m := io.Of(i)
			assert.True(t, eq.Equals(
				FromIO[int](io.MonadChain(m, f)),
				MonadChain(FromIO[int](m), F.Flow2(f, FromIO[int, int])),
			))
		}
	})
}

func TestMonadMorphism_FromReader(t *testing.T) {
	eq := eqRIO[int](7)
	f := func(a int) Reader[int, int] { return N.Add(a) }

	t.Run("preserves Of", func(t *testing.T) {
		for i := range 5 {
			assert.True(t, eq.Equals(FromReader(reader.Of[int](i)), Of[int](i)))
		}
	})

	t.Run("preserves Chain", func(t *testing.T) {
		for i := range 5 {
			m := N.Mul(i)
			assert.True(t, eq.Equals(
				FromReader(reader.MonadChain(m, f)),
				MonadChain(FromReader(m), F.Flow2(f, FromReader[int, int])),
			))
		}
	})
}

func TestLaziness_Construction(t *testing.T) {
	tr := &tracer{}
	ma := probe(tr, "a", 1)
	k := kprobe(tr, "k", N.Inc[int])

	_ = MonadMap(ma, N.Inc[int])
	_ = Map[int](N.Inc[int])(ma)
	_ = MonadChain(ma, k)
	_ = Chain(k)(ma)
	_ = MonadChainFirst(ma, k)
	_ = ChainFirst(k)(ma)
	_ = MonadAp(Of[int](N.Inc[int]), ma)
	_ = Ap[int](ma)(Of[int](N.Inc[int]))
	_ = MonadApSeq(Of[int](N.Inc[int]), ma)
	_ = MonadApPar(Of[int](N.Inc[int]), ma)
	_ = ChainIOK[int](io.Of[int])(ma)
	_ = ChainFirstIOK[int](io.Of[int])(ma)
	_ = FromIO[int](func() int { tr.add("io"); return 0 })
	_ = FromReader(func(r int) int { tr.add("reader"); return r })
	_ = Asks(func(r int) int { tr.add("asks"); return r })
	_ = Local[int](func(r int) int { tr.add("local"); return r })(ma)
	_ = Defer(func() ReaderIO[int, int] { tr.add("defer"); return ma })
	_ = Memoize(ma)
	_ = Bind(func(b int) func(int) int { return N.Add(b) }, k)(ma)
	_ = Let[int](func(b int) func(int) int { return N.Add(b) }, N.Inc[int])(ma)
	_ = ApS(func(b int) func(int) int { return N.Add(b) }, ma)(ma)
	_ = SequenceArray([]ReaderIO[int, int]{ma, ma})

	assert.Empty(t, tr.get())

	// TraverseArray applies the Kleisli arrow at construction but runs no reader or IO
	_ = TraverseArray(k)([]int{1, 2})
	assert.Equal(t, []string{"k:f", "k:f"}, tr.get())
}

func TestLaziness_ReaderOnly(t *testing.T) {
	t.Run("Map runs the reader but neither f nor the IO", func(t *testing.T) {
		tr := &tracer{}
		_ = Map[int](func(a int) int { tr.add("f"); return a })(probe(tr, "a", 1))(0)
		assert.Equal(t, []string{"a:r"}, tr.get())
	})

	t.Run("Chain runs the first reader but neither k nor the IO", func(t *testing.T) {
		tr := &tracer{}
		_ = Chain(kprobe(tr, "k", N.Inc[int]))(probe(tr, "a", 1))(0)
		assert.Equal(t, []string{"a:r"}, tr.get())
	})

	t.Run("ChainFirst runs the first reader but neither k nor the IO", func(t *testing.T) {
		tr := &tracer{}
		_ = ChainFirst(kprobe(tr, "k", N.Inc[int]))(probe(tr, "a", 1))(0)
		assert.Equal(t, []string{"a:r"}, tr.get())
	})

	t.Run("MonadAp runs fab reader then fa reader", func(t *testing.T) {
		tr := &tracer{}
		_ = MonadApSeq(probe(tr, "fab", N.Inc[int]), probe(tr, "fa", 1))(0)
		_ = Ap[int](probe(tr, "fa", 1))(probe(tr, "fab", N.Inc[int]))(0)
		assert.Equal(t, []string{"fab:r", "fa:r", "fab:r", "fa:r"}, tr.get())
	})

	t.Run("FromIO does not run the IO", func(t *testing.T) {
		tr := &tracer{}
		_ = FromIO[int](func() int { tr.add("io"); return 0 })(0)
		assert.Empty(t, tr.get())
	})

	t.Run("FromReader and Asks run the reader", func(t *testing.T) {
		tr := &tracer{}
		_ = FromReader(func(r int) int { tr.add("reader"); return r })(0)
		_ = Asks(func(r int) int { tr.add("asks"); return r })(0)
		assert.Equal(t, []string{"reader", "asks"}, tr.get())
	})

	t.Run("Local runs f and the reader but not the IO", func(t *testing.T) {
		tr := &tracer{}
		_ = Local[int](func(r int) int { tr.add("local"); return r })(probe(tr, "a", 1))(0)
		assert.Equal(t, []string{"local", "a:r"}, tr.get())
	})

	t.Run("Defer and Memoize run nothing", func(t *testing.T) {
		tr := &tracer{}
		_ = Defer(func() ReaderIO[int, int] { tr.add("defer"); return probe(tr, "a", 1) })(0)
		_ = Memoize(probe(tr, "m", 1))(0)
		assert.Empty(t, tr.get())
	})
}

func TestEffects_RunOnceInOrder(t *testing.T) {
	t.Run("Chain", func(t *testing.T) {
		tr := &tracer{}
		res := Chain(kprobe(tr, "k", N.Inc[int]))(probe(tr, "a", 1))(0)()
		assert.Equal(t, 2, res)
		assert.Equal(t, []string{"a:r", "a:io", "k:f", "k:r", "k:io"}, tr.get())
	})

	t.Run("ChainFirst keeps the first value", func(t *testing.T) {
		tr := &tracer{}
		res := ChainFirst(kprobe(tr, "k", strconv.Itoa))(probe(tr, "a", 1))(0)()
		assert.Equal(t, 1, res)
		assert.Equal(t, []string{"a:r", "a:io", "k:f", "k:r", "k:io"}, tr.get())
	})

	t.Run("ChainIOK and ChainFirstIOK", func(t *testing.T) {
		tr := &tracer{}
		iok := func(a int) IO[int] { return func() int { tr.add("iok"); return a * 10 } }
		assert.Equal(t, 10, ChainIOK[int](iok)(probe(tr, "a", 1))(0)())
		assert.Equal(t, 1, ChainFirstIOK[int](iok)(probe(tr, "b", 1))(0)())
		assert.Equal(t, []string{"a:r", "a:io", "iok", "b:r", "b:io", "iok"}, tr.get())
	})

	t.Run("ApSeq runs fab before fa", func(t *testing.T) {
		tr := &tracer{}
		res := MonadApSeq(probe(tr, "fab", N.Inc[int]), probe(tr, "fa", 1))(0)()
		assert.Equal(t, 2, res)
		assert.Equal(t, []string{"fab:r", "fa:r", "fab:io", "fa:io"}, tr.get())
	})

	t.Run("Ap and ApPar run each effect once", func(t *testing.T) {
		for _, ap := range []func(ReaderIO[int, func(int) int], ReaderIO[int, int]) ReaderIO[int, int]{
			MonadAp[int, int, int], MonadApPar[int, int, int],
		} {
			tr := &tracer{}
			res := ap(probe(tr, "fab", N.Inc[int]), probe(tr, "fa", 1))(0)()
			assert.Equal(t, 2, res)
			assert.ElementsMatch(t, []string{"fab:r", "fa:r", "fab:io", "fa:io"}, tr.get())
			assert.Equal(t, []string{"fab:r", "fa:r"}, tr.get()[:2])
		}
	})

	t.Run("IO reruns on every execution", func(t *testing.T) {
		tr := &tracer{}
		rio := Map[int](N.Inc[int])(probe(tr, "a", 1))(0)
		rio()
		rio()
		assert.Equal(t, []string{"a:r", "a:io", "a:io"}, tr.get())
	})

	t.Run("Defer creates a fresh computation per execution", func(t *testing.T) {
		tr := &tracer{}
		rio := Defer(func() ReaderIO[int, int] { tr.add("gen"); return probe(tr, "a", 1) })(0)
		rio()
		rio()
		assert.Equal(t, []string{"gen", "a:r", "a:io", "gen", "a:r", "a:io"}, tr.get())
	})

	t.Run("Memoize runs reader and IO exactly once", func(t *testing.T) {
		tr := &tracer{}
		m := Memoize(probe(tr, "a", 1))
		assert.Equal(t, 1, m(0)())
		assert.Equal(t, 1, m(1)())
		assert.Equal(t, []string{"a:r", "a:io"}, tr.get())
	})
}

func TestLocalAsks_Laws(t *testing.T) {
	eq := eqRIO[int](5)
	ma := Asks(N.Mul(3))
	f := N.Add(2)
	g := N.Mul(4)

	t.Run("Local identity", func(t *testing.T) {
		assert.True(t, eq.Equals(Local[int](F.Identity[int])(ma), ma))
	})

	t.Run("Local composition", func(t *testing.T) {
		assert.True(t, eq.Equals(
			Local[int](f)(Local[int](g)(ma)),
			Local[int](F.Flow2(f, g))(ma),
		))
	})

	t.Run("Asks is Map over Ask", func(t *testing.T) {
		assert.True(t, eq.Equals(Asks(f), Map[int](f)(Ask[int]())))
	})

	t.Run("Local over Ask is Asks", func(t *testing.T) {
		assert.True(t, eq.Equals(Local[int](f)(Ask[int]()), Asks(f)))
	})

	t.Run("Asks of Identity is Ask", func(t *testing.T) {
		assert.True(t, eq.Equals(Asks(F.Identity[int]), Ask[int]()))
	})
}

func TestDoNotation_VsManual(t *testing.T) {
	eq := eqRIO[utils.WithLastName](3)
	start := Of[int](utils.Empty)
	last := func(s utils.Initial) ReaderIO[int, string] {
		return Asks(F.Flow2(strconv.Itoa, F.Constant1[string]("Doe")))
	}

	t.Run("Bind equals Chain and Map", func(t *testing.T) {
		manual := MonadChain(start, func(s utils.Initial) ReaderIO[int, utils.WithLastName] {
			return MonadMap(last(s), func(t string) utils.WithLastName { return utils.SetLastName(t)(s) })
		})
		assert.True(t, eq.Equals(
			Bind(utils.SetLastName, last)(start),
			manual,
		))
	})

	t.Run("Let equals Map", func(t *testing.T) {
		name := func(utils.Initial) string { return "Doe" }
		manual := MonadMap(start, func(s utils.Initial) utils.WithLastName { return utils.SetLastName(name(s))(s) })
		assert.True(t, eq.Equals(
			Let[int](utils.SetLastName, name)(start),
			manual,
		))
	})

	t.Run("ApS equals Bind with a constant computation", func(t *testing.T) {
		fa := last(utils.Empty)
		assert.True(t, eq.Equals(
			ApS(utils.SetLastName, fa)(start),
			Bind(utils.SetLastName, F.Constant1[utils.Initial](fa))(start),
		))
	})

	t.Run("BindTo equals Map", func(t *testing.T) {
		eqi := eqRIO[int](3)
		assert.True(t, eqi.Equals(BindTo[int](N.Inc[int])(Ask[int]()), Map[int](N.Inc[int])(Ask[int]())))
	})
}

func TestTraverseSequence_Laws(t *testing.T) {
	eq := Eq[int](EQ.FromEquals(func(l, r []int) bool { return assert.ObjectsAreEqual(l, r) }))(2)
	data := []int{1, 2, 3}

	t.Run("traverse with Of is Of", func(t *testing.T) {
		assert.True(t, eq.Equals(TraverseArray(Of[int, int])(data), Of[int](data)))
	})

	t.Run("sequence is traverse with identity", func(t *testing.T) {
		rios := []ReaderIO[int, int]{Asks(N.Add(1)), Of[int](5), Asks(N.Mul(3))}
		assert.True(t, eq.Equals(SequenceArray(rios), TraverseArray(F.Identity[ReaderIO[int, int]])(rios)))
	})
}

func TestMonad_DerivedLaws(t *testing.T) {
	eq := eqRIO[int](4)
	ma := Asks(N.Mul(3))
	f := N.Add(5)

	t.Run("Map equals Chain with Of", func(t *testing.T) {
		assert.True(t, eq.Equals(Map[int](f)(ma), Chain(F.Flow2(f, Of[int, int]))(ma)))
	})

	t.Run("Ap is consistent with Chain", func(t *testing.T) {
		fab := Asks(N.Add[int])
		for _, ap := range []func(ReaderIO[int, func(int) int], ReaderIO[int, int]) ReaderIO[int, int]{
			MonadAp[int, int, int], MonadApSeq[int, int, int], MonadApPar[int, int, int],
		} {
			assert.True(t, eq.Equals(
				ap(fab, ma),
				MonadChain(fab, F.Bind1st(MonadMap[int, int, int], ma)),
			))
		}
	})

	t.Run("Flatten equals Chain with Identity", func(t *testing.T) {
		mma := Of[int](ma)
		assert.True(t, eq.Equals(Flatten(mma), Chain(F.Identity[ReaderIO[int, int]])(mma)))
	})

	t.Run("Flap equals Map with application", func(t *testing.T) {
		fab := Asks(N.Add[int])
		assert.True(t, eq.Equals(Flap[int, int](2)(fab), Map[int](func(g func(int) int) int { return g(2) })(fab)))
	})
}

func TestLocalIOK_Laziness(t *testing.T) {
	t.Run("construction runs nothing", func(t *testing.T) {
		tr := &tracer{}
		f := func(r int) IO[int] { tr.add("f"); return func() int { tr.add("f:io"); return r + 1 } }
		_ = LocalIOK[int](f)(probe(tr, "a", 1))
		assert.Empty(t, tr.get())
	})

	t.Run("applying the environment runs only f", func(t *testing.T) {
		tr := &tracer{}
		f := func(r int) IO[int] { tr.add("f"); return func() int { tr.add("f:io"); return r + 1 } }
		_ = LocalIOK[int](f)(probe(tr, "a", 1))(0)
		assert.Equal(t, []string{"f"}, tr.get())
	})

	t.Run("effects run once in order and the environment is transformed", func(t *testing.T) {
		tr := &tracer{}
		f := func(r int) IO[int] { tr.add("f"); return func() int { tr.add("f:io"); return r + 1 } }
		res := LocalIOK[int](f)(func(r int) IO[int] { tr.add("a:r"); return func() int { tr.add("a:io"); return r * 10 } })(4)()
		assert.Equal(t, 50, res)
		assert.Equal(t, []string{"f", "f:io", "a:r", "a:io"}, tr.get())
	})
}

func TestIOOperators_Laziness(t *testing.T) {
	ops := map[string]Operator[int, int, int]{
		"Delay":    Delay[int, int](0),
		"After":    After[int, int](time.Time{}),
		"WithLock": WithLock[int, int](func() context.CancelFunc { return func() {} }),
	}
	for name, op := range ops {
		t.Run(name, func(t *testing.T) {
			tr := &tracer{}
			rio := op(probe(tr, "a", 1))
			assert.Empty(t, tr.get())
			io := rio(0)
			assert.Equal(t, []string{"a:r"}, tr.get())
			assert.Equal(t, 1, io())
			assert.Equal(t, []string{"a:r", "a:io"}, tr.get())
		})
	}
}

func TestLogging_Output(t *testing.T) {
	var buf strings.Builder
	flags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	defer func() {
		log.SetOutput(os.Stderr)
		log.SetFlags(flags)
	}()

	t.Run("LogGo formats the template and returns the original value", func(t *testing.T) {
		buf.Reset()
		l := LogGo[TestConfig, int]("[{{.R.AppName}}] {{.A}}")(42)
		assert.Empty(t, buf.String())
		assert.Equal(t, 42, l(TestConfig{AppName: "app"})())
		assert.Equal(t, "[app] 42\n", buf.String())
	})

	t.Run("LogGo with a parse error logs the error and a fallback", func(t *testing.T) {
		buf.Reset()
		assert.Equal(t, 7, LogGo[int, int]("{{.A")(7)(3)())
		lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
		assert.Len(t, lines, 2)
		assert.Contains(t, lines[0], "template")
		assert.Equal(t, "3: 7", lines[1])
	})

	t.Run("LogGo with an execution error logs the error and a fallback", func(t *testing.T) {
		buf.Reset()
		assert.Equal(t, 7, LogGo[int, int]("{{.A.Missing}}")(7)(3)())
		lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
		assert.Len(t, lines, 2)
		assert.Contains(t, lines[0], "Missing")
		assert.Equal(t, "3: 7", lines[1])
	})

	t.Run("Logf formats context and value", func(t *testing.T) {
		buf.Reset()
		assert.Equal(t, "x", Logf[int, string]("%d-%s")("x")(3)())
		assert.Equal(t, "3-x\n", buf.String())
	})

	t.Run("the template is compiled once and reused", func(t *testing.T) {
		buf.Reset()
		l := LogGo[int, int]("{{.R}}/{{.A}}")
		l(1)(2)()
		l(3)(4)()
		assert.Equal(t, "2/1\n4/3\n", buf.String())
	})
}
