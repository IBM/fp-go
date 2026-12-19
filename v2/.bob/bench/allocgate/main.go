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

// Command allocgate compares the allocs/op and B/op columns of two benchmark
// files written by .bob/bench/run.sh and fails if any benchmark allocates more
// in the new file than in the old one.
//
// Allocation counts do not depend on the machine, so the old file may come
// from a different machine (for example the checked-in reference.txt). The
// GOMAXPROCS suffix of the benchmark names is ignored. Each benchmark is
// reduced to the median of its repetitions.
//
// Usage (from v2/):
//
//	go run .bob/bench/allocgate/main.go [flags] old.txt new.txt
//
// The tool lives in a directory that starts with a dot, so ./... never builds
// it; run it by file name as shown above.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type key struct{ pkg, name string }

type sample struct{ bytes, allocs []float64 }

type stat struct {
	bytes, allocs float64
	hasB, hasA    bool
}

var procSuffix = regexp.MustCompile(`-\d+$`)

func load(path string) (map[key]stat, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw := map[key]*sample{}
	pkg := ""
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if p, ok := strings.CutPrefix(line, "pkg: "); ok {
			pkg = strings.TrimSpace(p)
			continue
		}
		if !strings.HasPrefix(line, "Benchmark") {
			continue
		}
		fs := strings.Fields(line)
		k := key{pkg, procSuffix.ReplaceAllString(fs[0], "")}
		s := raw[k]
		if s == nil {
			s = &sample{}
			raw[k] = s
		}
		for i := 1; i < len(fs); i++ {
			v, err := strconv.ParseFloat(fs[i-1], 64)
			if err != nil {
				continue
			}
			switch fs[i] {
			case "B/op":
				s.bytes = append(s.bytes, v)
			case "allocs/op":
				s.allocs = append(s.allocs, v)
			}
		}
	}
	out := make(map[key]stat, len(raw))
	for k, s := range raw {
		out[k] = stat{median(s.bytes), median(s.allocs), len(s.bytes) > 0, len(s.allocs) > 0}
	}
	return out, sc.Err()
}

func median(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	sort.Float64s(xs)
	return xs[len(xs)/2]
}

func main() {
	btol := flag.Float64("btol", 0.05, "relative B/op tolerance for benchmarks that allocate (maps, goroutines and timers vary slightly)")
	only := flag.String("only", "", "only check benchmarks whose \"pkg name\" matches this regexp")
	// Not deterministic, so not gated by default: HeterogeneousHttpRequests makes
	// network calls, the isPrime and isEven samples draw their data from a
	// time-seeded random source (the size of the filtered result varies), and
	// LoggingCallbacks_Logging writes into an unbounded bytes.Buffer whose
	// amortised growth depends on b.N.
	ignore := flag.String("ignore", `BenchmarkHeterogeneousHttpRequests|_isPrime$|_isEven$|BenchmarkLoggingCallbacks_Logging$`,
		"skip benchmarks whose \"pkg name\" matches this regexp")
	flag.Parse()
	if flag.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run .bob/bench/allocgate/main.go [flags] old.txt new.txt")
		os.Exit(2)
	}
	oldS, err := load(flag.Arg(0))
	check(err)
	newS, err := load(flag.Arg(1))
	check(err)
	onlyRe, err := regexp.Compile(*only)
	check(err)
	ignoreRe, err := regexp.Compile(*ignore)
	check(err)

	var keys []key
	for k := range newS {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].pkg != keys[j].pkg {
			return keys[i].pkg < keys[j].pkg
		}
		return keys[i].name < keys[j].name
	})

	var compared, worse, better, missing, newZero, oldZero int
	for _, k := range keys {
		id := k.pkg + " " + k.name
		if (*only != "" && !onlyRe.MatchString(id)) || (*ignore != "" && ignoreRe.MatchString(id)) {
			continue
		}
		n := newS[k]
		o, ok := oldS[k]
		if !ok || !o.hasA || !n.hasA {
			missing++
			continue
		}
		compared++
		if o.allocs == 0 {
			oldZero++
		}
		if n.allocs == 0 {
			newZero++
		}
		// a benchmark that allocates nothing must stay at exactly 0 B/op
		bLimit := o.bytes
		if o.allocs > 0 {
			bLimit = o.bytes * (1 + *btol)
		}
		switch {
		case n.allocs > o.allocs || (o.hasB && n.hasB && n.bytes > bLimit):
			worse++
			fmt.Printf("WORSE  %s: allocs %g -> %g, B/op %g -> %g\n", id, o.allocs, n.allocs, o.bytes, n.bytes)
		case n.allocs < o.allocs:
			better++
		}
	}
	fmt.Printf("compared %d benchmarks (%d not in both files): %d allocate more, %d fewer; 0 allocs/op: %d -> %d\n",
		compared, missing, worse, better, oldZero, newZero)
	if worse > 0 {
		os.Exit(1)
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
