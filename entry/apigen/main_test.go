package main

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestToPascalAndToCamel(t *testing.T) {
	cases := []struct {
		in     string
		pascal string
		camel  string
	}{
		{"", "", ""},
		{"health", "Health", "health"},
		{"retry_all", "RetryAll", "retryAll"},
		{"__job__updated__", "JobUpdated", "jobUpdated"},
	}
	for _, tc := range cases {
		if got := toPascal(tc.in); got != tc.pascal {
			t.Fatalf("toPascal(%q) = %q, want %q", tc.in, got, tc.pascal)
		}
		if got := toCamel(tc.in); got != tc.camel {
			t.Fatalf("toCamel(%q) = %q, want %q", tc.in, got, tc.camel)
		}
	}
}

func sampleOpenAPISpec() openAPISpec {
	var spec openAPISpec
	spec.OpenAPI = "3.1.0"
	spec.Info.Title = "DlBits"
	spec.Info.Version = "1.0.0"
	spec.XDLBits.APIPrefix = "/api/v1"
	spec.XDLBits.Routes = map[string]string{
		"health":    "health",
		"retry_all": "retry-all",
	}
	spec.XDLBits.Actions = map[string]string{
		"pause": "pause",
	}
	spec.XDLBits.ClearScopes = map[string]string{
		"all": "all",
	}
	spec.XDLBits.SSEEvents = map[string]string{
		"job_updated": "job_updated",
	}
	spec.Components.Schemas = map[string]schemaDef{
		"SampleDTO": {
			Type: "object",
			Gen:  true,
			Properties: map[string]schemaProp{
				"count":   {Type: "integer"},
				"ratio":   {Type: "number"},
				"enabled": {Type: "boolean"},
				"name":    {Type: "string"},
			},
		},
		"IgnoredDTO": {
			Type: "object",
			Gen:  false,
			Properties: map[string]schemaProp{
				"secret": {Type: "string"},
			},
		},
	}
	return spec
}

func TestRenderGoProducesValidFormattedCode(t *testing.T) {
	out, err := renderGo(sampleOpenAPISpec())
	if err != nil {
		t.Fatalf("renderGo: %v", err)
	}
	src := string(out)
	if _, err := parser.ParseFile(token.NewFileSet(), "protocol_gen.go", src, 0); err != nil {
		t.Fatalf("generated Go failed to parse: %v\n%s", err, src)
	}
	for _, want := range []string{
		`OpenAPIVersion         = "3.1.0"`,
		`RouteHealth            = "health"`,
		`RouteRetryAll          = "retry-all"`,
		`ActionPause            = "pause"`,
		`ClearScopeAll          = "all"`,
		`SSEEventSpecJobUpdated = "job_updated"`,
		"type SampleDTO struct",
		"Count   int",
		"Ratio   float64",
		"Enabled bool",
		"Name    string",
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("renderGo missing %q in:\n%s", want, src)
		}
	}
	if strings.Contains(src, "IgnoredDTO") {
		t.Fatalf("renderGo emitted non-gen schema IgnoredDTO")
	}
}

func TestRenderDartProducesExpectedSpecAndDTO(t *testing.T) {
	raw, err := renderDart(sampleOpenAPISpec())
	if err != nil {
		t.Fatalf("renderDart failed: %v", err)
	}
	src := string(raw)
	for _, want := range []string{
		"abstract final class DlBitsApiSpec",
		"static const String openApiVersion = '3.1.0';",
		"static const String routeHealth = 'health';",
		"static const String routeRetryAll = 'retry-all';",
		"static const String actionPause = 'pause';",
		"static const String clearScopeAll = 'all';",
		"static const String sseEventJobUpdated = 'job_updated';",
		"'retryAll': 'retry-all',",
		"class SampleDTO {",
		"final int count;",
		"final double ratio;",
		"final bool enabled;",
		"final String name;",
		"factory SampleDTO.fromJson(Map<String, dynamic> json)",
		"Map<String, dynamic> toJson()",
	} {
		if !strings.Contains(src, want) {
			t.Fatalf("renderDart missing %q in:\n%s", want, src)
		}
	}
	if strings.Contains(src, "IgnoredDTO") {
		t.Fatalf("renderDart emitted non-gen schema IgnoredDTO")
	}
}
