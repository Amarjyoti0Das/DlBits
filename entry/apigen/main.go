package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type schemaProp struct {
	Type   string `json:"type"`
	Format string `json:"format"`
}

type schemaDef struct {
	Type       string                `json:"type"`
	Gen        bool                  `json:"x-dlbits-gen"`
	Required   []string              `json:"required"`
	Properties map[string]schemaProp `json:"properties"`
}

type openAPISpec struct {
	OpenAPI string `json:"openapi"`
	Info    struct {
		Title   string `json:"title"`
		Version string `json:"version"`
	} `json:"info"`
	XDLBits struct {
		APIPrefix   string            `json:"api_prefix"`
		Routes      map[string]string `json:"routes"`
		Actions     map[string]string `json:"actions"`
		ClearScopes map[string]string `json:"clear_scopes"`
		SSEEvents   map[string]string `json:"sse_events"`
		Labels      map[string]string `json:"labels"`
		Limits      map[string]int    `json:"limits"`
	} `json:"x-dlbits"`
	Components struct {
		Schemas map[string]schemaDef `json:"schemas"`
	} `json:"components"`
}

func main() {
	checkOnly := flag.Bool("check", false, "verify generated files match openapi.json")
	root := flag.String("root", ".", "repository root")
	flag.Parse()

	specPath := filepath.Join(*root, "openapi.json")
	raw, err := os.ReadFile(specPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %s: %v\n", specPath, err)
		os.Exit(1)
	}

	var spec openAPISpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		fmt.Fprintf(os.Stderr, "parse %s: %v\n", specPath, err)
		os.Exit(1)
	}
	if !strings.HasPrefix(spec.OpenAPI, "3.1") {
		fmt.Fprintf(os.Stderr, "expected openapi 3.1.x, got %q\n", spec.OpenAPI)
		os.Exit(1)
	}

	goOut, err := renderGo(spec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "render go: %v\n", err)
		os.Exit(1)
	}
	dartOut, err := renderDart(spec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "render dart: %v\n", err)
		os.Exit(1)
	}
	jsOut := renderJS(spec)
	kotlinOut, err := renderKotlin(spec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "render kotlin: %v\n", err)
		os.Exit(1)
	}

	outputs := []struct {
		path    string
		content []byte
	}{
		{filepath.Join(*root, "internal", "core", "protocol_gen.go"), goOut},
		{filepath.Join(*root, "flutter", "lib", "core", "protocol_gen.dart"), dartOut},
		{filepath.Join(*root, "internal", "server", "webui", "protocol_gen.js"), jsOut},
		{filepath.Join(*root, "scripts", "bootstrap", "android", "ProtocolGen.kt"), kotlinOut},
	}

	failed := false
	for _, out := range outputs {
		if *checkOnly {
			existing, err := os.ReadFile(out.path)
			if err != nil || !bytes.Equal(existing, out.content) {
				fmt.Fprintf(os.Stderr, "openapi drift: %s is out of date (run make gen-api)\n", out.path)
				failed = true
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(out.path), 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "mkdir %s: %v\n", filepath.Dir(out.path), err)
			os.Exit(1)
		}
		if err := os.WriteFile(out.path, out.content, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", out.path, err)
			os.Exit(1)
		}
	}
	if failed {
		os.Exit(1)
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func toPascal(s string) string {
	parts := strings.Split(s, "_")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		if strings.EqualFold(p, "url") {
			b.WriteString("URL")
			continue
		}
		if strings.EqualFold(p, "api") {
			b.WriteString("API")
			continue
		}
		if strings.EqualFold(p, "rpc") {
			b.WriteString("RPC")
			continue
		}
		if strings.EqualFold(p, "json") {
			b.WriteString("JSON")
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		if len(p) > 1 {
			b.WriteString(p[1:])
		}
	}
	return b.String()
}

func toCamel(s string) string {
	parts := strings.Split(s, "_")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		if b.Len() == 0 {
			b.WriteString(strings.ToLower(p))
			continue
		}
		if strings.EqualFold(p, "url") {
			b.WriteString("URL")
			continue
		}
		if strings.EqualFold(p, "api") {
			b.WriteString("API")
			continue
		}
		if strings.EqualFold(p, "rpc") {
			b.WriteString("RPC")
			continue
		}
		if strings.EqualFold(p, "json") {
			b.WriteString("JSON")
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		if len(p) > 1 {
			b.WriteString(p[1:])
		}
	}
	return b.String()
}

func toDartCamel(s string) string {
	parts := strings.Split(s, "_")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		if b.Len() == 0 {
			b.WriteString(strings.ToLower(p))
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		if len(p) > 1 {
			b.WriteString(strings.ToLower(p[1:]))
		}
	}
	return b.String()
}

func escapeDartSingleQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `'`, `\'`)
	return s
}

func goTypeForSchema(p schemaProp) (string, error) {
	switch p.Type {
	case "string":
		return "string", nil
	case "integer":
		if p.Format == "int64" {
			return "int64", nil
		}
		return "int", nil
	case "number":
		return "float64", nil
	case "boolean":
		return "bool", nil
	default:
		return "", fmt.Errorf("unsupported schema property type %q", p.Type)
	}
}

func dartTypeForSchema(p schemaProp) (string, error) {
	switch p.Type {
	case "string":
		return "String", nil
	case "integer":
		return "int", nil
	case "number":
		return "double", nil
	case "boolean":
		return "bool", nil
	default:
		return "", fmt.Errorf("unsupported schema property type %q", p.Type)
	}
}

func dartDefaultForSchema(p schemaProp) string {
	switch p.Type {
	case "integer":
		return "0"
	case "number":
		return "0.0"
	case "boolean":
		return "false"
	default:
		return "''"
	}
}

func renderGo(spec openAPISpec) ([]byte, error) {
	var b strings.Builder
	b.WriteString("package core\n\n")
	b.WriteString("import \"net/url\"\n\n")
	b.WriteString("const (\n")
	fmt.Fprintf(&b, "\tOpenAPIVersion = %q\n", spec.OpenAPI)
	fmt.Fprintf(&b, "\tAPISpecVersion = %q\n", spec.Info.Version)
	fmt.Fprintf(&b, "\tAPISpecPrefix = %q\n", spec.XDLBits.APIPrefix)
	for _, k := range sortedKeys(spec.XDLBits.Routes) {
		fmt.Fprintf(&b, "\tRoute%s = %q\n", toPascal(k), spec.XDLBits.Routes[k])
	}
	for _, k := range sortedKeys(spec.XDLBits.Actions) {
		fmt.Fprintf(&b, "\tAction%s = %q\n", toPascal(k), spec.XDLBits.Actions[k])
	}
	for _, k := range sortedKeys(spec.XDLBits.ClearScopes) {
		fmt.Fprintf(&b, "\tClearScope%s = %q\n", toPascal(k), spec.XDLBits.ClearScopes[k])
	}
	for _, k := range sortedKeys(spec.XDLBits.SSEEvents) {
		val := spec.XDLBits.SSEEvents[k]
		if k == "snapshot" || k == "notification" {
			fmt.Fprintf(&b, "\tSSEEvent%s = %q\n", toPascal(k), val)
		}
		fmt.Fprintf(&b, "\tSSEEventSpec%s = %q\n", toPascal(k), val)
	}
	for _, k := range sortedKeys(spec.XDLBits.Labels) {
		fmt.Fprintf(&b, "\tLabel%s = %q\n", toPascal(k), spec.XDLBits.Labels[k])
	}
	for _, k := range sortedKeys(spec.XDLBits.Limits) {
		fmt.Fprintf(&b, "\t%s = %d\n", toPascal(k), spec.XDLBits.Limits[k])
	}
	b.WriteString(")\n\n")

	writeGoMap(&b, "APISpecRoutes", spec.XDLBits.Routes)
	writeGoMap(&b, "APISpecActions", spec.XDLBits.Actions)
	writeGoMap(&b, "APISpecClearScopes", spec.XDLBits.ClearScopes)
	writeGoMap(&b, "APISpecSSEEvents", spec.XDLBits.SSEEvents)

	b.WriteString("func RoutePath(route string) string {\n")
	b.WriteString("\treturn \"/\" + route\n")
	b.WriteString("}\n\n")
	b.WriteString("func DownloadActionPath(id, action string) string {\n")
	b.WriteString("\treturn \"/\" + RouteDownloads + \"/\" + url.PathEscape(id) + \"/\" + action\n")
	b.WriteString("}\n\n")

	for _, name := range sortedKeys(spec.Components.Schemas) {
		def := spec.Components.Schemas[name]
		if !def.Gen {
			continue
		}
		reqSet := make(map[string]bool, len(def.Required))
		for _, r := range def.Required {
			reqSet[r] = true
		}
		fmt.Fprintf(&b, "type %s struct {\n", name)
		for _, propName := range sortedKeys(def.Properties) {
			prop := def.Properties[propName]
			goType, err := goTypeForSchema(prop)
			if err != nil {
				return nil, fmt.Errorf("schema %s.%s: %w", name, propName, err)
			}
			tag := propName
			if len(reqSet) > 0 && !reqSet[propName] {
				tag = propName + ",omitempty"
			}
			fmt.Fprintf(&b, "\t%s %s `json:%q`\n", toPascal(propName), goType, tag)
		}
		b.WriteString("}\n\n")
	}

	return format.Source([]byte(b.String()))
}

func writeGoMap(b *strings.Builder, name string, m map[string]string) {
	fmt.Fprintf(b, "var %s = map[string]string{\n", name)
	for _, k := range sortedKeys(m) {
		fmt.Fprintf(b, "\t%q: %q,\n", k, m[k])
	}
	b.WriteString("}\n\n")
}

func renderDart(spec openAPISpec) ([]byte, error) {
	var b strings.Builder
	b.WriteString("abstract final class DlBitsApiSpec {\n")
	fmt.Fprintf(&b, "  static const String openApiVersion = '%s';\n", escapeDartSingleQuote(spec.OpenAPI))
	fmt.Fprintf(&b, "  static const String specVersion = '%s';\n", escapeDartSingleQuote(spec.Info.Version))
	fmt.Fprintf(&b, "  static const String apiPrefix = '%s';\n", escapeDartSingleQuote(spec.XDLBits.APIPrefix))
	for _, k := range sortedKeys(spec.XDLBits.Routes) {
		fmt.Fprintf(&b, "  static const String route%s = '%s';\n", toPascal(k), escapeDartSingleQuote(spec.XDLBits.Routes[k]))
	}
	for _, k := range sortedKeys(spec.XDLBits.Actions) {
		fmt.Fprintf(&b, "  static const String action%s = '%s';\n", toPascal(k), escapeDartSingleQuote(spec.XDLBits.Actions[k]))
	}
	for _, k := range sortedKeys(spec.XDLBits.ClearScopes) {
		fmt.Fprintf(&b, "  static const String clearScope%s = '%s';\n", toPascal(k), escapeDartSingleQuote(spec.XDLBits.ClearScopes[k]))
	}
	for _, k := range sortedKeys(spec.XDLBits.SSEEvents) {
		fmt.Fprintf(&b, "  static const String sseEvent%s = '%s';\n", toPascal(k), escapeDartSingleQuote(spec.XDLBits.SSEEvents[k]))
	}
	b.WriteString("\n")
	writeDartMap(&b, "routes", spec.XDLBits.Routes)
	writeDartMap(&b, "actions", spec.XDLBits.Actions)
	writeDartMap(&b, "clearScopes", spec.XDLBits.ClearScopes)
	writeDartMap(&b, "sseEvents", spec.XDLBits.SSEEvents)
	b.WriteString("\n")
	b.WriteString("  static String downloadActionPath(String id, String action) =>\n")
	b.WriteString("      '$routeDownloads/${Uri.encodeComponent(id)}/$action';\n")
	b.WriteString("}\n")

	if len(spec.XDLBits.Labels) > 0 {
		b.WriteString("\nabstract final class DlBitsLabels {\n")
		for _, k := range sortedKeys(spec.XDLBits.Labels) {
			fmt.Fprintf(&b, "  static const String %s = '%s';\n", toDartCamel(k), escapeDartSingleQuote(spec.XDLBits.Labels[k]))
		}
		b.WriteString("}\n")
	}
	if len(spec.XDLBits.Limits) > 0 {
		b.WriteString("\nabstract final class DlBitsLimits {\n")
		for _, k := range sortedKeys(spec.XDLBits.Limits) {
			fmt.Fprintf(&b, "  static const int %s = %d;\n", toDartCamel(k), spec.XDLBits.Limits[k])
		}
		b.WriteString("}\n")
	}

	for _, name := range sortedKeys(spec.Components.Schemas) {
		def := spec.Components.Schemas[name]
		if !def.Gen {
			continue
		}
		b.WriteString("\n")
		fmt.Fprintf(&b, "class %s {\n", name)
		propNames := sortedKeys(def.Properties)
		fmt.Fprintf(&b, "  const %s({\n", name)
		for _, propName := range propNames {
			fmt.Fprintf(&b, "    required this.%s,\n", toCamel(propName))
		}
		b.WriteString("  });\n\n")
		for _, propName := range propNames {
			prop := def.Properties[propName]
			dartType, err := dartTypeForSchema(prop)
			if err != nil {
				return nil, fmt.Errorf("schema %s.%s: %w", name, propName, err)
			}
			fmt.Fprintf(&b, "  final %s %s;\n", dartType, toCamel(propName))
		}
		b.WriteString("\n")
		fmt.Fprintf(&b, "  factory %s.fromJson(Map<String, dynamic> json) {\n", name)
		fmt.Fprintf(&b, "    return %s(\n", name)
		for _, propName := range propNames {
			prop := def.Properties[propName]
			camel := toCamel(propName)
			escName := escapeDartSingleQuote(propName)
			switch prop.Type {
			case "integer":
				fmt.Fprintf(&b, "      %s: (json['%s'] as num?)?.toInt() ?? %s,\n", camel, escName, dartDefaultForSchema(prop))
			case "number":
				fmt.Fprintf(&b, "      %s: (json['%s'] as num?)?.toDouble() ?? %s,\n", camel, escName, dartDefaultForSchema(prop))
			case "boolean":
				fmt.Fprintf(&b, "      %s: json['%s'] as bool? ?? %s,\n", camel, escName, dartDefaultForSchema(prop))
			default:
				fmt.Fprintf(&b, "      %s: json['%s'] as String? ?? %s,\n", camel, escName, dartDefaultForSchema(prop))
			}
		}
		b.WriteString("    );\n")
		b.WriteString("  }\n\n")
		b.WriteString("  Map<String, dynamic> toJson() => <String, dynamic>{\n")
		for _, propName := range propNames {
			fmt.Fprintf(&b, "        '%s': %s,\n", escapeDartSingleQuote(propName), toCamel(propName))
		}
		b.WriteString("      };\n")
		b.WriteString("}\n")
	}

	return []byte(b.String()), nil
}

func writeDartMap(b *strings.Builder, name string, m map[string]string) {
	fmt.Fprintf(b, "  static const Map<String, String> %s = <String, String>{\n", name)
	for _, k := range sortedKeys(m) {
		fmt.Fprintf(b, "    '%s': '%s',\n", toCamel(k), escapeDartSingleQuote(m[k]))
	}
	b.WriteString("  };\n")
}

func renderJS(spec openAPISpec) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "export const API_PREFIX = %q;\n\n", spec.XDLBits.APIPrefix)
	writeJSObject(&b, "ROUTES", spec.XDLBits.Routes)
	writeJSObject(&b, "ACTIONS", spec.XDLBits.Actions)
	writeJSObject(&b, "CLEAR_SCOPES", spec.XDLBits.ClearScopes)
	writeJSObject(&b, "SSE_EVENTS", spec.XDLBits.SSEEvents)
	b.WriteString("export function downloadActionPath(id, action) {\n")
	b.WriteString("  return `/${ROUTES.downloads}/${encodeURIComponent(id)}/${action}`;\n")
	b.WriteString("}\n")
	return []byte(b.String())
}

func writeJSObject(b *strings.Builder, name string, m map[string]string) {
	fmt.Fprintf(b, "export const %s = Object.freeze({\n", name)
	for _, k := range sortedKeys(m) {
		fmt.Fprintf(b, "  %s: %q,\n", toCamel(k), m[k])
	}
	b.WriteString("});\n\n")
}

func kotlinTypeForSchema(p schemaProp) (string, error) {
	switch p.Type {
	case "string":
		return "String", nil
	case "integer":
		if p.Format == "int64" {
			return "Long", nil
		}
		return "Int", nil
	case "number":
		return "Double", nil
	case "boolean":
		return "Boolean", nil
	default:
		return "", fmt.Errorf("unsupported schema property type %q", p.Type)
	}
}

func toUpperSnake(s string) string {
	return strings.ToUpper(strings.ReplaceAll(s, "-", "_"))
}

func renderKotlin(spec openAPISpec) ([]byte, error) {
	var b strings.Builder
	b.WriteString("package dev.amarjyoti.dlbits\n\n")
	b.WriteString("import org.json.JSONObject\n\n")
	b.WriteString("internal object DlBitsApiSpec {\n")
	fmt.Fprintf(&b, "    const val OPENAPI_VERSION = %q\n", spec.OpenAPI)
	fmt.Fprintf(&b, "    const val SPEC_VERSION = %q\n", spec.Info.Version)
	fmt.Fprintf(&b, "    const val API_PREFIX = %q\n", spec.XDLBits.APIPrefix)
	for _, k := range sortedKeys(spec.XDLBits.Routes) {
		fmt.Fprintf(&b, "    const val ROUTE_%s = %q\n", toUpperSnake(k), spec.XDLBits.Routes[k])
	}
	for _, k := range sortedKeys(spec.XDLBits.Actions) {
		fmt.Fprintf(&b, "    const val ACTION_%s = %q\n", toUpperSnake(k), spec.XDLBits.Actions[k])
	}
	for _, k := range sortedKeys(spec.XDLBits.ClearScopes) {
		fmt.Fprintf(&b, "    const val CLEAR_SCOPE_%s = %q\n", toUpperSnake(k), spec.XDLBits.ClearScopes[k])
	}
	for _, k := range sortedKeys(spec.XDLBits.SSEEvents) {
		fmt.Fprintf(&b, "    const val SSE_EVENT_%s = %q\n", toUpperSnake(k), spec.XDLBits.SSEEvents[k])
	}
	b.WriteString("}\n")

	for _, name := range sortedKeys(spec.Components.Schemas) {
		def := spec.Components.Schemas[name]
		if !def.Gen {
			continue
		}
		propNames := sortedKeys(def.Properties)
		b.WriteString("\n")
		fmt.Fprintf(&b, "internal data class %s(\n", name)
		for idx, propName := range propNames {
			prop := def.Properties[propName]
			ktType, err := kotlinTypeForSchema(prop)
			if err != nil {
				return nil, fmt.Errorf("schema %s.%s: %w", name, propName, err)
			}
			comma := ","
			if idx == len(propNames)-1 {
				comma = ""
			}
			fmt.Fprintf(&b, "    val %s: %s%s\n", toDartCamel(propName), ktType, comma)
		}
		b.WriteString(") {\n")
		b.WriteString("    companion object {\n")
		fmt.Fprintf(&b, "        fun fromJson(json: JSONObject): %s = %s(\n", name, name)
		for idx, propName := range propNames {
			prop := def.Properties[propName]
			comma := ","
			if idx == len(propNames)-1 {
				comma = ""
			}
			var expr string
			switch prop.Type {
			case "integer":
				if prop.Format == "int64" {
					expr = fmt.Sprintf("json.optLong(%q, 0L)", propName)
				} else {
					expr = fmt.Sprintf("json.optInt(%q, 0)", propName)
				}
			case "number":
				expr = fmt.Sprintf("json.optDouble(%q, 0.0)", propName)
			case "boolean":
				expr = fmt.Sprintf("json.optBoolean(%q, false)", propName)
			default:
				expr = fmt.Sprintf("json.optString(%q, \"\")", propName)
			}
			fmt.Fprintf(&b, "            %s = %s%s\n", toDartCamel(propName), expr, comma)
		}
		b.WriteString("        )\n")
		b.WriteString("    }\n")
		b.WriteString("}\n")
	}

	return []byte(b.String()), nil
}
