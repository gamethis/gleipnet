// Command covercheck enforces the total statement coverage gate.
//
//	covercheck -profile coverage/cover.out -min 95 -ignore .coverignore
//
// The profile may list a block more than once (one entry per test binary
// when -coverpkg is used); a block counts as covered if any entry covered
// it. Files matching a prefix in the ignore file are left out.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

type block struct {
	stmts   int
	covered bool
}

func main() {
	profile := flag.String("profile", "coverage/cover.out", "coverage profile")
	minPct := flag.Float64("min", 95, "minimum total coverage percent")
	ignore := flag.String("ignore", ".coverignore", "file of path prefixes to leave out")
	verbose := flag.Bool("v", false, "print per-file coverage")
	flag.Parse()
	os.Exit(run(*profile, *ignore, *minPct, *verbose, os.Stdout))
}

func run(profile, ignoreFile string, minPct float64, verbose bool, out io.Writer) int {
	prefixes, err := readIgnore(ignoreFile)
	if err != nil {
		fmt.Fprintln(out, "covercheck:", err)
		return 2
	}
	f, err := os.Open(profile)
	if err != nil {
		fmt.Fprintln(out, "covercheck:", err)
		return 2
	}
	defer f.Close()
	blocks := map[string]*block{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "mode:") || line == "" {
			continue
		}
		// name.go:l.c,l.c stmts count
		fields := strings.Fields(line)
		if len(fields) != 3 {
			fmt.Fprintln(out, "covercheck: bad line:", line)
			return 2
		}
		file := fields[0][:strings.LastIndex(fields[0], ":")]
		if ignored(file, prefixes) {
			continue
		}
		stmts, _ := strconv.Atoi(fields[1])
		count, _ := strconv.Atoi(fields[2])
		b := blocks[fields[0]]
		if b == nil {
			b = &block{stmts: stmts}
			blocks[fields[0]] = b
		}
		b.covered = b.covered || count > 0
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(out, "covercheck:", err)
		return 2
	}
	type tally struct{ total, covered int }
	files := map[string]*tally{}
	var all tally
	for key, b := range blocks {
		file := key[:strings.LastIndex(key, ":")]
		t := files[file]
		if t == nil {
			t = &tally{}
			files[file] = t
		}
		t.total += b.stmts
		all.total += b.stmts
		if b.covered {
			t.covered += b.stmts
			all.covered += b.stmts
		}
	}
	if all.total == 0 {
		fmt.Fprintln(out, "covercheck: no statements in profile")
		return 2
	}
	if verbose {
		names := make([]string, 0, len(files))
		for n := range files {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			t := files[n]
			fmt.Fprintf(out, "%6.1f%%  %s\n", 100*float64(t.covered)/float64(t.total), n)
		}
	}
	pct := 100 * float64(all.covered) / float64(all.total)
	fmt.Fprintf(out, "total coverage: %.1f%% of %d statements (gate %.1f%%)\n", pct, all.total, minPct)
	if pct < minPct {
		fmt.Fprintln(out, "FAIL: coverage below gate")
		return 1
	}
	return 0
}

func readIgnore(path string) ([]string, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out, nil
}

func ignored(file string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(file, p) {
			return true
		}
	}
	return false
}
