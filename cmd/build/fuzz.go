package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// fuzzBudget is the time spent per target. Continuous fuzzing here means
// budgeted, not heroic (see the sec-fuzzing skill): a periodic job runs each
// target for this long, while plain `go test ./...` always replays the
// committed corpus for free.
const fuzzBudget = "30s"

// fuzz enumerates every Fuzz* target in every module of the repository
// (repoModules) and runs each for fuzzBudget. Go's fuzzer runs one target at a
// time, so we discover them per package and loop. Each module is listed and
// run from its own directory: ./... does not cross into a nested module, which
// is how the wtextepub targets went unrun while this only looked at the root.
// Any crasher fails the run; commit the saved testdata as a permanent
// regression seed. Like vulncheck, this is not part of `all`.
func fuzz(root string) error {
	total := 0
	for _, mod := range repoModules {
		dir := filepath.Join(root, mod)
		pkgs, err := goListPackages(dir)
		if err != nil {
			return fmt.Errorf("fuzz list %s: %w", mod, err)
		}
		for _, pkg := range pkgs {
			fns, err := fuzzTargets(dir, pkg)
			if err != nil {
				return fmt.Errorf("fuzz list %s: %w", pkg, err)
			}
			for _, fn := range fns {
				fmt.Printf("fuzz %s %s (%s)\n", pkg, fn, fuzzBudget)
				if err := run(dir, nil, "go", "test", pkg, "-run", "^$",
					"-fuzz", "^"+fn+"$", "-fuzztime", fuzzBudget); err != nil {
					return fmt.Errorf("fuzz %s %s: %w", pkg, fn, err)
				}
				total++
			}
		}
	}
	fmt.Printf("fuzz: %d target(s) clean (%s each)\n", total, fuzzBudget)
	return nil
}

// goListPackages returns the import paths of the packages of the module at
// dir that build natively. A module that is js-only yields none.
func goListPackages(dir string) ([]string, error) {
	out, err := runOut(dir, "go", "list", "./...")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	return strings.Split(out, "\n"), nil
}

// fuzzTargets returns the Fuzz* function names defined in pkg, via
// `go test -list`. Packages without fuzz targets yield none.
func fuzzTargets(dir, pkg string) ([]string, error) {
	out, err := runOut(dir, "go", "test", "-list", "^Fuzz", pkg)
	if err != nil {
		return nil, err
	}
	var fns []string
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "Fuzz") {
			fns = append(fns, line)
		}
	}
	return fns, nil
}
