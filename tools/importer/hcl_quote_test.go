package main

import (
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

func parseHCLString(t *testing.T, literal string) string {
	t.Helper()
	expr, diags := hclsyntax.ParseExpression([]byte(literal), "test.hcl", hcl.InitialPos)
	if diags.HasErrors() {
		t.Fatalf("literal %s does not parse: %s", literal, diags.Error())
	}
	if refs := expr.Variables(); len(refs) != 0 {
		t.Fatalf("literal %s contains %d variable reference(s)", literal, len(refs))
	}
	value, diags := expr.Value(nil)
	if diags.HasErrors() {
		t.Fatalf("literal %s does not evaluate: %s", literal, diags.Error())
	}
	return value.AsString()
}

func TestHCLQuoteRoundTrips(t *testing.T) {
	cases := []string{
		"",
		"plain",
		"Books ${year}",
		"100%{x}",
		"$${already escaped}",
		"%%{already escaped}",
		"$$${triple}",
		"trailing $",
		"trailing %",
		"lone $ and % and { }",
		"{Author Name}/{Book Title}",
		`C:\Books\new "quoted"`,
		"line1\nline2\r\n\ttab",
		"bell\a back\b feed\f vtab\v",
		"ctl\x01\x1f del\x7f",
		"nbsp\u00a0 zwsp\u200b bom\ufeff",
		"unicode café 日本 📚",
		"private \U000F0000 plane",
		`(?i)\b(x264|h\.264)\b$`,
	}
	for _, input := range cases {
		literal := hclQuote(input)
		if got := parseHCLString(t, literal); got != input {
			t.Errorf("hclQuote(%q) = %s parses as %q", input, literal, got)
		}
	}
}

func TestHCLQuoteReplacesInvalidUTF8(t *testing.T) {
	literal := hclQuote("bad\xffbyte")
	if got := parseHCLString(t, literal); got != "bad\uFFFDbyte" {
		t.Errorf("hclQuote(invalid UTF-8) = %s parses as %q", literal, got)
	}
}

func TestGenerateHCLEscapesTemplateSequences(t *testing.T) {
	resources := []DiscoveredResource{{
		ResourceType: "chaptarr_tag",
		ResourceName: "templated",
		Attributes: map[string]any{
			"label": "release ${year} 100%{x}",
			"list":  []string{"${a}", "ctl\x01"},
			"set":   stringSet{"%{if}"},
			"obj":   nestedObject{Attrs: map[string]any{"key with space": "v${x}"}},
		},
	}}
	out := GenerateHCL(resources, nil, false)
	file, diags := hclsyntax.ParseConfig([]byte(out), "main.tf", hcl.InitialPos)
	if diags.HasErrors() {
		t.Fatalf("generated HCL does not parse: %s\n%s", diags.Error(), out)
	}
	body := file.Body.(*hclsyntax.Body)
	attrs := body.Blocks[0].Body.Attributes
	for name, attr := range attrs {
		if refs := attr.Expr.Variables(); len(refs) != 0 {
			t.Errorf("attribute %s has variable references in:\n%s", name, out)
		}
	}
	label, diags := attrs["label"].Expr.Value(nil)
	if diags.HasErrors() || label.AsString() != "release ${year} 100%{x}" {
		t.Errorf("label round-trip failed: %v %s", label, diags.Error())
	}
	if strings.Contains(out, `\x01`) {
		t.Errorf("generated HCL contains a Go-only escape:\n%s", out)
	}
}
