package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"strconv"
	"strings"
)

func checkGoFile(modPath, rel, fullPath string, data []byte, deps *depsManifest) []string {
	var findings []string
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, fullPath, data, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return []string{fmt.Sprintf("%s: go parse error: %v", rel, err)}
	}

	for _, group := range file.Comments {
		for _, comment := range group.List {
			if strings.HasPrefix(comment.Text, "//go:") {
				continue
			}
			pos := fset.Position(comment.Pos())
			findings = append(findings, fmt.Sprintf("%s:%d: go comment not allowed", rel, pos.Line))
		}
	}

	if !strings.HasSuffix(rel, "_test.go") {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Recv == nil && fn.Name.Name == "init" {
				pos := fset.Position(fn.Pos())
				findings = append(findings, fmt.Sprintf("%s:%d: init function not allowed", rel, pos.Line))
			}
		}
	}

	for _, spec := range file.Imports {
		imp, unqErr := strconv.Unquote(spec.Path.Value)
		if unqErr != nil {
			findings = append(findings, fmt.Sprintf("%s: invalid import literal %s", rel, spec.Path.Value))
			continue
		}
		if msg := checkImport(modPath, rel, imp, deps); msg != "" {
			findings = append(findings, msg)
		}
	}
	return findings
}

type layerRule struct {
	pkg          string
	exact        bool
	allowStd     bool
	forbidCore   bool
	allowDeps    bool
	allowed      []string
	allowedExact []string
	reason       string
}

var layerRules = []layerRule{
	{
		pkg:        "internal/core",
		allowStd:   true,
		forbidCore: true,
		reason:     "internal/core allows pure stdlib only",
	},
	{
		pkg:      "internal/fsutil",
		allowStd: true,
		reason:   "internal/fsutil may import only stdlib",
	},
	{
		pkg:      "internal/engine/procutil",
		allowStd: true,
		allowed:  []string{"internal/core", "internal/fsutil"},
		reason:   "engine/procutil may import only stdlib, internal/core, and internal/fsutil",
	},
	{
		pkg:          "internal/engine",
		allowStd:     true,
		allowed:      []string{"internal/core", "internal/fsutil", "internal/engine/procutil"},
		allowedExact: []string{"internal/engine"},
		reason:       "engine may import only stdlib, internal/core, internal/fsutil, internal/engine, and internal/engine/procutil",
	},
	{
		pkg:       "internal/storage",
		allowStd:  true,
		allowDeps: true,
		allowed:   []string{"internal/core", "internal/fsutil"},
		reason:    "storage may import only stdlib, internal/core, internal/fsutil, and approved deps",
	},
	{
		pkg:      "internal/app",
		exact:    true,
		allowStd: true,
		allowed:  []string{"internal/core", "internal/fsutil", "internal/engine", "internal/storage"},
		reason:   "internal/app may import only stdlib, core, fsutil, engine, and storage",
	},
	{
		pkg:       "internal/tui",
		exact:     true,
		allowStd:  true,
		allowDeps: true,
		allowed:   []string{"internal/core", "internal/app"},
		reason:    "internal/tui may import only stdlib, core, app, and approved deps",
	},
	{
		pkg:      "internal/server",
		allowStd: true,
		allowed:  []string{"internal/core", "internal/app"},
		reason:   "internal/server may import only stdlib, core, and app",
	},
	{
		pkg:      "internal/daemon",
		allowStd: true,
		allowed:  []string{"internal/core", "internal/fsutil", "internal/app", "internal/storage"},
		reason:   "internal/daemon may import only stdlib, core, fsutil, app, and storage",
	},
	{
		pkg:       "internal/cli",
		allowStd:  true,
		allowDeps: true,
		allowed:   []string{"internal/core", "internal/app", "internal/engine", "internal/storage", "internal/tui", "internal/server", "internal/daemon"},
		reason:    "internal/cli may import only stdlib, internal layers, and approved deps",
	},
	{
		pkg:      "entry/dlbits",
		allowStd: true,
		allowed:  []string{"internal/cli"},
		reason:   "entrypoints may import only stdlib and internal/cli",
	},
	{
		pkg:      "entry/hygiene",
		allowStd: true,
		reason:   "entry/hygiene may import only stdlib",
	},
	{
		pkg:      "entry/apigen",
		allowStd: true,
		reason:   "entry/apigen may import only stdlib",
	},
}

func checkImport(modPath, rel, imp string, deps *depsManifest) string {
	pkgDir := path.Dir(rel)
	isTest := strings.HasSuffix(rel, "_test.go")
	selfPkg := modPath + "/" + pkgDir

	if isSubtree(pkgDir, "internal") || isSubtree(pkgDir, "entry/dlbits") {
		if isSubtree(imp, modPath+"/entry/hygiene") {
			return fmt.Sprintf("%s: forbidden import %q (cannot import entry/hygiene)", rel, imp)
		}
	}

	for _, rule := range layerRules {
		matched := pkgDir == rule.pkg
		if !rule.exact {
			matched = isSubtree(pkgDir, rule.pkg)
		}
		if !matched {
			continue
		}
		if isTest && imp == selfPkg {
			return ""
		}
		if rule.allowStd && isStdlib(imp) {
			if rule.forbidCore && isForbiddenCoreStdlib(imp) {
				return fmt.Sprintf("%s: forbidden import %q (I/O package forbidden in %s)", rel, imp, rule.pkg)
			}
			return ""
		}
		if rule.allowDeps && isApprovedDep(imp, deps) {
			return ""
		}
		for _, allowed := range rule.allowed {
			if isSubtree(imp, modPath+"/"+allowed) {
				return ""
			}
		}
		for _, allowed := range rule.allowedExact {
			if imp == modPath+"/"+allowed {
				return ""
			}
		}
		return fmt.Sprintf("%s: forbidden import %q (%s)", rel, imp, rule.reason)
	}

	if isSubtree(pkgDir, "internal") || isSubtree(pkgDir, "entry") {
		return fmt.Sprintf("%s: unscoped package location %q", rel, pkgDir)
	}
	return ""
}

func isApprovedDep(imp string, deps *depsManifest) bool {
	if deps == nil {
		return false
	}
	for dep := range deps.approved {
		if isSubtree(imp, dep) {
			return true
		}
	}
	return false
}

func isSubtree(p, prefix string) bool {
	return p == prefix || strings.HasPrefix(p, prefix+"/")
}

func isStdlib(imp string) bool {
	if imp == "" || strings.HasPrefix(imp, ".") {
		return false
	}
	first := imp
	if idx := strings.IndexByte(imp, '/'); idx >= 0 {
		first = imp[:idx]
	}
	if first == "internal" || first == "entry" {
		return false
	}
	return !strings.ContainsRune(first, '.')
}

func isForbiddenCoreStdlib(imp string) bool {
	if isSubtree(imp, "os") || isSubtree(imp, "io/fs") || isSubtree(imp, "syscall") || isSubtree(imp, "plugin") || isSubtree(imp, "unsafe") || isSubtree(imp, "runtime/cgo") || isSubtree(imp, "log") || isSubtree(imp, "database/sql") || imp == "C" {
		return true
	}
	return isSubtree(imp, "net") && imp != "net/url" && imp != "net/netip"
}
