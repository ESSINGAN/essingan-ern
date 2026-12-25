package ern

import (
	"slices"
	"strings"
	"testing"
)

// The generated tables (registry_gen.go) and the library agree: every example of the registry parses, in its
// namespace and with one of its patterns, and the shared vectors only use registered types and prefixes.

func TestRegistryExamplesParse(t *testing.T) {
	for _, rt := range ResourceTypes() {
		if rt.Example == "" || rt.KnownIssue != "" {
			continue
		}
		e, err := Parse(rt.Example)
		if err != nil {
			t.Errorf("%s: example %q: %v", rt.Ref(), rt.Example, err)
			continue
		}
		if e.Service != rt.Namespace {
			t.Errorf("%s: example %q is in namespace %q", rt.Ref(), rt.Example, e.Service)
		}
		if p := e.Pattern(); !slices.Contains(rt.Patterns, p) {
			t.Errorf("%s: example %q is %s, the registry says %v", rt.Ref(), rt.Example, p, rt.Patterns)
		}
	}
}

func TestRegistryNamespacesAccepted(t *testing.T) {
	for _, rt := range ResourceTypes() {
		if rt.Status == "proposed" {
			continue // its namespace may be proposed too, and refused until decided
		}
		if !IsService(rt.Namespace) {
			t.Errorf("%s is %s but the library refuses its namespace", rt.Ref(), rt.Status)
		}
	}
}

// vectorFindings are the vectors' types the registry does not name, each a TAB-Fnn finding a registered type carries.
var vectorFindings = map[string]string{
	"lithos/vm": "TAB-F04", // the contract proposal names it virtual-machine
}

func TestRegistryVectorsUseRegisteredTypes(t *testing.T) {
	carried := map[string]bool{}
	for _, rt := range ResourceTypes() {
		if id, _, ok := strings.Cut(rt.KnownIssue, ":"); ok {
			carried[id] = true
		}
	}
	for ref, finding := range vectorFindings {
		if !carried[finding] {
			t.Errorf("vector type %s is excused by %s, which no registered type carries any more", ref, finding)
		}
	}
	for _, c := range loadVectors(t).Valid {
		e, err := Parse(c.ERN)
		if err != nil {
			continue // TestVectorsValid reports it
		}
		switch c.Pattern {
		case E1, E3, E5, E9, E10:
			continue // the account, organization and project, named objects, role sessions
		}
		segs := strings.Split(e.Path, "/")
		typ, id := segs[len(segs)-2], segs[len(segs)-1]
		rt, ok := LookupResourceType(e.Service, typ)
		if !ok && vectorFindings[e.Service+"/"+typ] != "" {
			continue
		}
		if !ok {
			t.Errorf("vector %q: type %s/%s is not registered", c.ERN, e.Service, typ)
			continue
		}
		prefix, _, _ := strings.Cut(id, "-")
		if prefix != rt.Prefix && !slices.Contains(rt.LegacyPrefixes, prefix) {
			t.Errorf("vector %q: prefix %q is not %s's (%q, legacy %v)", c.ERN, prefix, rt.Ref(), rt.Prefix, rt.LegacyPrefixes)
		}
	}
}

func TestRegistryPartnerPrefixes(t *testing.T) {
	registered := map[string]bool{}
	for _, rt := range ResourceTypes() {
		registered[rt.Prefix] = true
	}
	for _, p := range PartnerPrefixes() {
		if !registered[p] {
			t.Errorf("partner prefix %q is not in the registry", p)
		}
	}
}

func TestLookupResourceTypeReturnsACopy(t *testing.T) {
	rt, ok := LookupResourceType("account", "project")
	if !ok {
		t.Fatal("account/project is not registered")
	}
	rt.Patterns[0] = "E0"
	again, _ := LookupResourceType("account", "project")
	if again.Patterns[0] == "E0" {
		t.Fatal("LookupResourceType returned the table's own slice")
	}
	if _, ok := LookupResourceType("account", "nothing"); ok {
		t.Fatal("an unregistered type was found")
	}
	if RegistryVersion == "" {
		t.Fatal("RegistryVersion is empty")
	}
}
