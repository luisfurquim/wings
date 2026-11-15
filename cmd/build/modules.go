package main

import "path/filepath"

// repoModules lists every Go module in the repository, as a directory
// relative to the root: the root module and the nested ones, each with its own
// go.mod.
//
// It is ONE list on purpose. A pattern like ./... stops at a nested module's
// go.mod, so any step that should cover the whole repository has to walk the
// modules itself — and when each step kept a list of its own, wtextepub was
// missing from all of them: its fuzz targets never ran, it was never scanned
// for vulnerabilities, and its tests stopped compiling without anyone seeing.
//
// The list cannot be read off go.work: that file is local to a development
// checkout and does not exist in CI or in a published module.
// TestRepoModulesMatchesTree fails when a go.mod appears that is not here.
var repoModules = []string{
	".",
	"example",
	filepath.Join("helpers", "wlate"),
	"live-demo",
	"wtextepub",
}
