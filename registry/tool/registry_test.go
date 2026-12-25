package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func load(t *testing.T) *Registry {
	t.Helper()
	r, err := Load("..")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRegistryIsClean(t *testing.T) {
	if err := load(t).Check().Err(); err != nil {
		t.Fatal(err)
	}
}

func TestGeneratedFilesAreUpToDate(t *testing.T) {
	outs, err := Generate(load(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := Stale("../..", outs).Err(); err != nil {
		t.Fatal(err)
	}
}

func find(r *Registry, ref string) *ResourceType {
	for i := range r.ResourceTypes {
		if r.ResourceTypes[i].Ref() == ref {
			return &r.ResourceTypes[i]
		}
	}
	return nil
}

// Each case breaks a clean registry in one way and expects that rule to fire (a break may trip a second rule too).
func TestRulesFire(t *testing.T) {
	cases := []struct {
		rule   string
		mutate func(*Registry)
	}{
		{"TAB-01", func(r *Registry) { r.Tabula.Version = "0.1" }},
		{"TAB-02", func(r *Registry) { r.Namespaces = append(r.Namespaces, r.Namespaces[0]) }},
		{"TAB-02", func(r *Registry) { r.Namespaces[0].Planes = []string{"edge"} }},
		{"TAB-03", func(r *Registry) { find(r, "account/project").Namespace = "nowhere" }},
		{"TAB-03", func(r *Registry) { find(r, "partner/profile").Status = "active" }},
		{"TAB-04", func(r *Registry) { r.ResourceTypes = append(r.ResourceTypes, *find(r, "iam/role")) }},
		{"TAB-05", func(r *Registry) { find(r, "iam/role").EriPrefix = "" }},
		{"TAB-05", func(r *Registry) { find(r, "iam/role").IDForm = "uuid" }},
		{"TAB-06", func(r *Registry) { find(r, "iam/role").Patterns = []string{"E12"} }},
		{"TAB-06", func(r *Registry) { find(r, "arca/approval").Parent = "arca/nothing" }},
		{"TAB-07", func(r *Registry) { find(r, "iam/role").EriPrefix = "p" }},
		{"TAB-07", func(r *Registry) { find(r, "iam/role").ProposedPrefix = "u" }},
		{"TAB-07", func(r *Registry) { find(r, "iam/role").Shape = "operation" }},
		{"TAB-08", func(r *Registry) { r.Exceptions[0].Types = r.Exceptions[0].Types[:2] }},
		{"TAB-08", func(r *Registry) {
			r.Exceptions = append(r.Exceptions, Exception{Prefix: "zz", Types: []string{"a/b", "c/d"}})
		}},
		{"TAB-09", func(r *Registry) { find(r, "iam/role").Lifecycle = "nothing" }},
		{"TAB-09", func(r *Registry) { r.Lifecycle.Profiles[1].Phases[0].State = "SUSPENDED" }},
		{"TAB-09", func(r *Registry) { r.Lifecycle.States = r.Lifecycle.States[1:] }},
		{"TAB-10", func(r *Registry) { find(r, "spoke/capacity-attachment").Attaches.To = []string{"spoke/nothing"} }},
		{"TAB-11", func(r *Registry) {
			find(r, "iam/role").Example = strings.Replace(find(r, "iam/role").Example, ":iam:", ":sts:", 1)
		}},
		{"TAB-11", func(r *Registry) { find(r, "iam/role").KnownIssue = "something is off" }},
		{"TAB-13", func(r *Registry) { r.AttributeSets[0].CarriedBy = []string{"veloce/nothing"} }},
		{"TAB-13", func(r *Registry) { r.AttributeSets[0].Version = "0.2" }},
		{"TAB-13", func(r *Registry) { r.AttributeSets[0].Attributes[0].Values = nil }},
		{"TAB-13", func(r *Registry) { r.AttributeSets[0].Attributes[1].Default = "SOMETIMES" }},
		{"TAB-13", func(r *Registry) { r.AttributeSets[0].Attributes[0].Label = "essingan.io/workload-kind" }},
		{"TAB-13", func(r *Registry) { r.AttributeSets[0].Attributes[1].Label = r.AttributeSets[0].Attributes[0].Label }},
		{"TAB-13", func(r *Registry) {
			r.AttributeSets[0].Attributes = append(r.AttributeSets[0].Attributes, Attribute{Name: "role", Type: "boolean", SetBy: "owner"})
		}},
		{"TAB-13", func(r *Registry) { r.AttributeSets[0].Retired[0].Into = "nothing" }},
		{"TAB-13", func(r *Registry) {
			r.AttributeSets[0].Attributes = append(r.AttributeSets[0].Attributes, Attribute{Name: "missing.depth", Type: "integer", SetBy: "owner"})
		}},
		{"TAB-13", func(r *Registry) {
			r.AttributeSets[0].Attributes = append(r.AttributeSets[0].Attributes, Attribute{Name: "region", Type: "code", SetBy: "owner"})
		}},
	}
	for _, c := range cases {
		r := load(t)
		c.mutate(r)
		got := r.Check()
		fired := false
		for _, p := range got {
			fired = fired || strings.HasPrefix(p, c.rule+" ")
		}
		if !fired {
			t.Errorf("%s did not fire; findings: %v", c.rule, got)
		}
	}
}

func TestLoadRefusesUnknownFields(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"tabula.yaml", "namespaces.yaml", "resource-types.yaml", "lifecycle.yaml", "prefix-exceptions.yaml"} {
		b, err := os.ReadFile(filepath.Join("..", f))
		if err != nil {
			t.Fatal(err)
		}
		if f == "namespaces.yaml" {
			b = []byte(strings.Replace(string(b), "    owner: iam\n", "    owner: iam\n    ownr: iam\n", 1))
		}
		if err := os.WriteFile(filepath.Join(dir, f), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Load(dir); err == nil || !strings.HasPrefix(err.Error(), "TAB-01 ") {
		t.Fatalf("Load accepted an unknown field: %v", err)
	}
}

func TestStaleSeesAChange(t *testing.T) {
	root := t.TempDir()
	outs, err := Generate(load(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := Write(root, outs); err != nil {
		t.Fatal(err)
	}
	if err := Stale(root, outs).Err(); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, "registry/dist/namespaces.cue")
	if err := os.WriteFile(p, []byte("edited by hand\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Stale(root, outs); len(got) != 1 || !strings.HasPrefix(got[0], "TAB-12 ") {
		t.Fatalf("Stale = %v", got)
	}
}

func TestAcceptedLeavesProposedOut(t *testing.T) {
	r := load(t)
	r.Namespaces = append(r.Namespaces, Namespace{Name: "nextbrick", Owner: "nextbrick", Planes: []string{"hub"},
		Status: "proposed", Owns: "x", IntroducedBy: "x"})
	acc := " " + strings.Join(r.Accepted(), " ") + " "
	if strings.Contains(acc, " nextbrick ") {
		t.Error("a proposed namespace is accepted")
	}
	for _, n := range []string{"partnerprogram", "limen", "custos", "statio", "sce"} {
		if !strings.Contains(acc, " "+n+" ") {
			t.Errorf("namespace %s is not accepted", n)
		}
	}
}
