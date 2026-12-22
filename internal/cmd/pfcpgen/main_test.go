package main

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gomaja-labs/go-pfcp/internal/spec"
)

func TestGenerate(t *testing.T) {
	c, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	a, err := generate(c)
	if err != nil {
		t.Fatal(err)
	}
	b, err := generate(c)
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 154 || len(b) != len(a) {
		t.Fatalf("got %d and %d generated files", len(a), len(b))
	}
	for _, dir := range []string{"ie", "message"} {
		entries, err := os.ReadDir(filepath.Join("..", "..", "..", dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := dir + "/" + entry.Name()
			if strings.HasSuffix(name, "_gen.go") || strings.HasSuffix(name, "_gen_test.go") {
				if _, ok := a[name]; !ok {
					t.Errorf("stale generated file %s", name)
				}
			}
		}
	}
	for name, src := range a {
		disk, err := os.ReadFile(filepath.Join("..", "..", "..", filepath.FromSlash(name)))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(src, disk) {
			t.Errorf("%s differs from generated output", name)
		}
		if !bytes.Equal(src, b[name]) {
			t.Fatal("nondeterministic", name)
		}
		if !bytes.HasPrefix(src, []byte(banner)) {
			t.Fatal("missing provenance", name)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), name, src, parser.AllErrors); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGenerateGroupedFields(t *testing.T) {
	c, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate(c)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, g := range c.Grouped {
		if seen[g.Type] {
			continue
		}
		seen[g.Type] = true
		src := string(files["ie/"+fileName(g.GoName+"Fields")])
		for _, part := range []string{"type " + g.GoName + "Fields struct", "func New" + g.GoName + "(", "func Parse" + g.GoName + "Fields(", "OtherIEs []*IE"} {
			if !strings.Contains(src, part) {
				t.Errorf("%s missing %q", g.GoName, part)
			}
		}
	}
}

// TS 29.244 V20.2.0 Table 8.1.2-1 allocates no IE semantics to these kinds.
func TestGenerateAssignedTypes(t *testing.T) {
	c, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate(c)
	if err != nil {
		t.Fatal(err)
	}
	src := string(files["ie/types_gen.go"])
	for _, e := range c.IETypes {
		if e.Kind == "reserved" || e.Kind == "spare" || e.Kind == "can-be-used" {
			if strings.Contains(src, e.GoName+" IEType =") {
				t.Errorf("unassigned constant %s", e.GoName)
			}
			if e.ExistingGoName != nil && strings.Contains(src, *e.ExistingGoName+" IEType =") {
				t.Errorf("historical unassigned constant for type %d", e.Type)
			}
		}
	}
	// The current catalogue name takes precedence over the historical surface.
	for j := range c.IETypes {
		if c.IETypes[j].Type == 19 {
			c.IETypes[j].GoName = "CurrentName"
		}
	}
	files, err = generate(c)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(files["ie/types_gen.go"]), "CurrentName IEType = 19") {
		t.Fatal("historical name overrides current name")
	}
}

func TestAssignedRegistryBounds(t *testing.T) {
	end := 0x7fff
	if !assigned(spec.IEType{Type: 0x7fff, Kind: "fixed"}) {
		t.Fatal("last standard type excluded")
	}
	for _, e := range []spec.IEType{
		{Type: 0, Kind: "fixed"},
		{Type: 0x8000, Kind: "variable"},
		{Type: 414, TypeEnd: &end, Kind: "extendable"},
	} {
		if assigned(e) {
			t.Fatalf("invalid assignment: %+v", e)
		}
	}
}

func TestGroupedUnionOrder(t *testing.T) {
	c, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate(c)
	if err != nil {
		t.Fatal(err)
	}
	src := string(files["ie/session-report-fields_gen.go"])
	access := strings.Index(src, "AccessAvailabilityReport *IE")
	qos := strings.Index(src, "QoSMonitoringReport []*IE")
	if access < 0 || qos < 0 || access > qos {
		t.Fatal("union violates Table 7.5.8.6-1 order")
	}
}

func TestGeneratedFieldDocumentation(t *testing.T) {
	c, err := spec.Load()
	if err != nil {
		t.Fatal(err)
	}
	files, err := generate(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"message/types_gen.go", "message/session-set-modification-response_gen.go"} {
		if strings.Contains(string(files[name]), "Modifcation") {
			t.Errorf("%s contains the uncorrected Table 7.3-1 message name", name)
		}
	}
	for _, name := range []string{"ie/create-pdr-fields_gen.go", "message/session-establishment-request_gen.go"} {
		src := string(files[name])
		if strings.Contains(src, "// PDRID:") || strings.Contains(src, "// CreatePDR:") {
			t.Errorf("%s repeats table context or uses label comments", name)
		}
	}
	if !strings.Contains(string(files["ie/create-pdr-fields_gen.go"]), "// PDRID is the PDR ID IE [M].") {
		t.Error("missing concise field documentation")
	}
	ordinary := string(files["ie/create-pdr-fields_gen.go"])
	if strings.Contains(ordinary, "Context:") {
		t.Error("ordinary fields repeat their struct context")
	}
	shared := string(files["message/session-establishment-request_gen.go"])
	if strings.Count(shared, "Context:") != 1 {
		t.Error("shared-type roles must share one field context")
	}
	for _, name := range []string{"ie/session-report-fields_gen.go", "ie/direct-reporting-information-fields_gen.go"} {
		if !strings.Contains(string(files[name]), "Context:") {
			t.Errorf("%s lost union row context", name)
		}
	}
}
