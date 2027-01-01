package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type classifierSetPair struct {
	label    string
	goVar    string
	dartName string
}

var (
	dartSetItemRe         = regexp.MustCompile(`'([^']+)'`)
	classifierParityPairs = []classifierSetPair{
		{label: "direct file extensions", goVar: "directFileExtensions", dartName: "_directFileExts"},
		{label: "streaming manifest extensions", goVar: "streamingManifestExtensions", dartName: "_streamingManifestExts"},
		{label: "media domains", goVar: "mediaDomains", dartName: "_mediaDomains"},
	}
)

func checkClassifierParity(root string) []string {
	goRel := "internal/core/classify.go"
	dartRel := "flutter/lib/core/source_classifier.dart"
	goBytes, goErr := os.ReadFile(filepath.Join(root, filepath.FromSlash(goRel)))
	if os.IsNotExist(goErr) {
		return nil
	}
	if goErr != nil {
		return []string{fmt.Sprintf("%s: read error: %v", goRel, goErr)}
	}
	dartBytes, dartErr := os.ReadFile(filepath.Join(root, filepath.FromSlash(dartRel)))
	if os.IsNotExist(dartErr) {
		return nil
	}
	if dartErr != nil {
		return []string{fmt.Sprintf("%s: read error: %v", dartRel, dartErr)}
	}

	goSets, err := extractGoMapKeySets(goRel, goBytes)
	if err != nil {
		return []string{fmt.Sprintf("%s: parse error: %v", goRel, err)}
	}
	dartSrc := string(dartBytes)

	var findings []string
	for _, pair := range classifierParityPairs {
		goSet, ok := goSets[pair.goVar]
		if !ok {
			findings = append(findings, fmt.Sprintf("%s: missing map %s", goRel, pair.goVar))
			continue
		}
		dartSet, ok := extractDartStringSet(dartSrc, pair.dartName)
		if !ok {
			findings = append(findings, fmt.Sprintf("%s: missing set %s", dartRel, pair.dartName))
			continue
		}
		if diff := diffStringSets(goSet, dartSet); diff != "" {
			findings = append(findings, fmt.Sprintf("%s <-> %s: %s mismatch: %s", goRel, dartRel, pair.label, diff))
		}
	}
	return findings
}

func extractGoMapKeySets(rel string, src []byte) (map[string]map[string]struct{}, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, rel, src, 0)
	if err != nil {
		return nil, err
	}
	out := make(map[string]map[string]struct{})
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range vs.Names {
				if i >= len(vs.Values) {
					continue
				}
				lit, ok := vs.Values[i].(*ast.CompositeLit)
				if !ok {
					continue
				}
				keys := make(map[string]struct{})
				for _, elt := range lit.Elts {
					kv, ok := elt.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					bl, ok := kv.Key.(*ast.BasicLit)
					if !ok || bl.Kind != token.STRING {
						continue
					}
					val, err := strconv.Unquote(bl.Value)
					if err == nil {
						keys[val] = struct{}{}
					}
				}
				out[name.Name] = keys
			}
		}
	}
	return out, nil
}

func extractDartStringSet(src, varName string) (map[string]struct{}, bool) {
	pattern := regexp.MustCompile(`const\s+Set<String>\s+` + regexp.QuoteMeta(varName) + `\s*=\s*<String>\{([^}]*)\}`)
	match := pattern.FindStringSubmatch(src)
	if match == nil {
		return nil, false
	}
	out := make(map[string]struct{})
	for _, m := range dartSetItemRe.FindAllStringSubmatch(match[1], -1) {
		out[m[1]] = struct{}{}
	}
	return out, true
}

func diffStringSets(goSet, dartSet map[string]struct{}) string {
	var missingInDart []string
	for k := range goSet {
		if _, ok := dartSet[k]; !ok {
			missingInDart = append(missingInDart, k)
		}
	}
	var missingInGo []string
	for k := range dartSet {
		if _, ok := goSet[k]; !ok {
			missingInGo = append(missingInGo, k)
		}
	}
	sort.Strings(missingInDart)
	sort.Strings(missingInGo)
	var parts []string
	if len(missingInDart) > 0 {
		parts = append(parts, "missing in dart: "+strings.Join(missingInDart, ", "))
	}
	if len(missingInGo) > 0 {
		parts = append(parts, "missing in go: "+strings.Join(missingInGo, ", "))
	}
	return strings.Join(parts, "; ")
}
