package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/necouncil/pkgwatch/internal/output"
	"github.com/necouncil/pkgwatch/internal/pkgbuild"
	"github.com/necouncil/pkgwatch/internal/upstream"
)

func Run(args []string) error {
	jsonMode := false
	var dirs []string

	for _, a := range args {
		if a == "--json" {
			jsonMode = true
		} else {
			dirs = append(dirs, a)
		}
	}

	if len(dirs) == 0 {
		entries, err := os.ReadDir(".")
		if err != nil {
			return err
		}
		for _, e := range entries {
			if e.IsDir() {
				if info, err := os.Stat(filepath.Join(e.Name(), "PKGBUILD")); err == nil && info.Mode().IsRegular() {
					dirs = append(dirs, e.Name())
				}
			}
		}
		if _, err := os.Stat("PKGBUILD"); err == nil {
			dirs = []string{"."}
		}
	}

	if len(dirs) == 0 {
		return errors.New("no PKGBUILDs found")
	}

	results, err := check(dirs, upstream.LatestVersion)
	if jsonMode {
		output.PrintJSON(results)
	} else {
		output.Print(results)
	}

	return err
}

func check(dirs []string, lookup func([]string) (string, error)) ([]output.Result, error) {
	var results []output.Result
	var failures []error

	for _, dir := range dirs {
		path := dir
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			path = filepath.Join(dir, "PKGBUILD")
		}

		pkg, err := pkgbuild.Parse(path)
		if err != nil {
			failures = append(failures, fmt.Errorf("parse %s: %w", path, err))
			continue
		}

		latest, err := lookup(pkg.Source)
		if err != nil {
			failures = append(failures, fmt.Errorf("check %s: %w", path, err))
			continue
		}
		if latest == "" {
			failures = append(failures, fmt.Errorf("check %s: no supported upstream release found", path))
			continue
		}

		if upstream.IsNewer(latest, pkg.Version) {
			results = append(results, output.Result{
				Package: pkg.Name,
				Current: pkg.Version,
				Latest:  latest,
			})
		}
	}

	return results, errors.Join(failures...)
}
