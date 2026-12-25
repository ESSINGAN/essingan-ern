// Package main is tabula, the checker and generator of Tabula's public registry (registry/*.yaml).
//
//	tabula check    [-dir registry]   the cross-file rules TAB-01 to TAB-11 and TAB-13, and TAB-12 (generated files up to date)
//	tabula generate [-dir registry]   writes go/registry_gen.go, registry/dist/tabula.json, registry/dist/namespaces.cue
//
// The shape of each file is CUE's job (registry/schema/tabula.cue); the rules that cross files are checked here.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Registry is the whole public registry, read from its six files.
type Registry struct {
	Tabula struct {
		Version string `yaml:"version" json:"version"`
		Status  string `yaml:"status" json:"status"`
	} `yaml:"tabula" json:"tabula"`
	Partitions struct {
		Rule   string `yaml:"rule" json:"rule"`
		Values []struct {
			Name         string `yaml:"name" json:"name"`
			Meaning      string `yaml:"meaning" json:"meaning"`
			IntroducedBy string `yaml:"introduced_by" json:"introduced_by"`
		} `yaml:"values" json:"values"`
		Note string `yaml:"note" json:"note,omitempty"`
	} `yaml:"partitions" json:"partitions"`
	Patterns []struct {
		ID           string `yaml:"id" json:"id"`
		Form         string `yaml:"form" json:"form"`
		UsedFor      string `yaml:"used_for" json:"used_for"`
		IntroducedBy string `yaml:"introduced_by" json:"introduced_by,omitempty"`
	} `yaml:"patterns" json:"patterns"`
	Shapes        []Shape        `yaml:"shapes" json:"shapes"`
	Namespaces    []Namespace    `yaml:"-" json:"namespaces"`
	ResourceTypes []ResourceType `yaml:"-" json:"resource_types"`
	Lifecycle     Lifecycle      `yaml:"-" json:"lifecycle"`
	Exceptions    []Exception    `yaml:"-" json:"prefix_exceptions"`
	AttributeSets []AttributeSet `yaml:"-" json:"attribute_sets"`
}

// AttributeSet is a closed vocabulary several types carry (registry/attributes.yaml), such as the workload profile.
type AttributeSet struct {
	Name         string      `yaml:"name" json:"name"`
	Version      string      `yaml:"version" json:"version"`
	Status       string      `yaml:"status" json:"status"`
	IntroducedBy string      `yaml:"introduced_by" json:"introduced_by"`
	LabelDomain  string      `yaml:"label_domain" json:"label_domain"`
	CarriedBy    []string    `yaml:"carried_by" json:"carried_by"`
	Attributes   []Attribute `yaml:"attributes" json:"attributes"`
	Retired      []Retired   `yaml:"retired" json:"retired,omitempty"`
}

// Attribute is one attribute of a set.
type Attribute struct {
	Name       string   `yaml:"name" json:"name"`
	Type       string   `yaml:"type" json:"type"`
	Values     []string `yaml:"values" json:"values,omitempty"`
	Pattern    string   `yaml:"pattern" json:"pattern,omitempty"`
	Required   bool     `yaml:"required" json:"required,omitempty"`
	Default    string   `yaml:"default" json:"default,omitempty"`
	Label      string   `yaml:"label" json:"label,omitempty"`
	SetBy      string   `yaml:"set_by" json:"set_by"`
	Observable bool     `yaml:"observable" json:"observable,omitempty"`
	Note       string   `yaml:"note" json:"note,omitempty"`
}

// Retired is an attribute of an earlier version: refused with its reason, never reused with another meaning.
type Retired struct {
	Name    string `yaml:"name" json:"name"`
	Version string `yaml:"version" json:"version"`
	Fate    string `yaml:"fate" json:"fate"`
	Into    string `yaml:"into" json:"into,omitempty"`
	Why     string `yaml:"why" json:"why"`
}

// Shape is a resource shape that several namespaces instantiate with one ERI prefix.
type Shape struct {
	Name         string `yaml:"name" json:"name"`
	EriPrefix    string `yaml:"eri_prefix" json:"eri_prefix"`
	Meaning      string `yaml:"meaning" json:"meaning"`
	IntroducedBy string `yaml:"introduced_by" json:"introduced_by"`
}

// Namespace is one service namespace.
type Namespace struct {
	Name         string   `yaml:"name" json:"name"`
	Owner        string   `yaml:"owner" json:"owner"`
	Planes       []string `yaml:"planes" json:"planes"`
	Status       string   `yaml:"status" json:"status"`
	Owns         string   `yaml:"owns" json:"owns"`
	IntroducedBy string   `yaml:"introduced_by" json:"introduced_by"`
}

// Attaches says what an attachment type joins.
type Attaches struct {
	From []string `yaml:"from" json:"from"`
	To   []string `yaml:"to" json:"to"`
}

// ResourceType is one resource type of one namespace.
type ResourceType struct {
	Namespace      string    `yaml:"namespace" json:"namespace"`
	Type           string    `yaml:"type" json:"type"`
	IDForm         string    `yaml:"id_form" json:"id_form"`
	EriPrefix      string    `yaml:"eri_prefix" json:"eri_prefix,omitempty"`
	LegacyPrefixes []string  `yaml:"legacy_prefixes" json:"legacy_prefixes,omitempty"`
	ProposedPrefix string    `yaml:"proposed_prefix" json:"proposed_prefix,omitempty"`
	Shape          string    `yaml:"shape" json:"shape,omitempty"`
	Patterns       []string  `yaml:"patterns" json:"patterns"`
	Parent         string    `yaml:"parent" json:"parent,omitempty"`
	Attaches       *Attaches `yaml:"attaches" json:"attaches,omitempty"`
	Lifecycle      string    `yaml:"lifecycle" json:"lifecycle"`
	Status         string    `yaml:"status" json:"status"`
	IntroducedBy   string    `yaml:"introduced_by" json:"introduced_by"`
	Example        string    `yaml:"example" json:"example,omitempty"`
	KnownIssue     string    `yaml:"known_issue" json:"known_issue,omitempty"`
}

// Ref is the type's reference, <namespace>/<type>.
func (t ResourceType) Ref() string { return t.Namespace + "/" + t.Type }

// Lifecycle is the shared states and the per-type phase profiles.
type Lifecycle struct {
	States   []string  `yaml:"states" json:"states"`
	Profiles []Profile `yaml:"profiles" json:"profiles"`
}

// Profile is a per-type phase profile mapped onto the shared states.
type Profile struct {
	Name         string `yaml:"name" json:"name"`
	Status       string `yaml:"status" json:"status"`
	IntroducedBy string `yaml:"introduced_by" json:"introduced_by"`
	Phases       []struct {
		Phase string `yaml:"phase" json:"phase"`
		State string `yaml:"state" json:"state"`
		Note  string `yaml:"note" json:"note,omitempty"`
	} `yaml:"phases" json:"phases"`
}

// Exception is a known prefix clash, kept until it is settled.
type Exception struct {
	Prefix     string   `yaml:"prefix" json:"prefix"`
	Types      []string `yaml:"types" json:"types"`
	Why        string   `yaml:"why" json:"why"`
	ToSettleBy string   `yaml:"to_settle_by" json:"to_settle_by"`
}

// sharedStates is ADR-0057 D3's vocabulary, in its order.
var sharedStates = []string{"PENDING", "CREATING", "ACTIVE", "UPDATING", "DELETING", "DELETED", "FAILED"}

// strength orders the statuses: an entry is never more decided than the namespace it belongs to.
var strength = map[string]int{"proposed": 1, "provisional": 2, "active": 3, "deprecated": 0}

// Load reads the six files of dir. Unknown fields are refused, so a typo never passes silently.
func Load(dir string) (*Registry, error) {
	r := &Registry{}
	files := []struct {
		name string
		into any
	}{
		{"tabula.yaml", r},
		{"namespaces.yaml", &struct {
			Namespaces *[]Namespace `yaml:"namespaces"`
		}{&r.Namespaces}},
		{"resource-types.yaml", &struct {
			ResourceTypes *[]ResourceType `yaml:"resource_types"`
		}{&r.ResourceTypes}},
		{"lifecycle.yaml", &r.Lifecycle},
		{"prefix-exceptions.yaml", &struct {
			Exceptions *[]Exception `yaml:"exceptions"`
		}{&r.Exceptions}},
		{"attributes.yaml", &struct {
			AttributeSets *[]AttributeSet `yaml:"attribute_sets"`
		}{&r.AttributeSets}},
	}
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(dir, f.name))
		if err != nil {
			return nil, fmt.Errorf("TAB-01 %w", err)
		}
		dec := yaml.NewDecoder(bytes.NewReader(b))
		dec.KnownFields(true)
		if err := dec.Decode(f.into); err != nil {
			return nil, fmt.Errorf("TAB-01 %s: %w", f.name, err)
		}
	}
	return r, nil
}

var (
	semverRe    = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
	namespaceRe = regexp.MustCompile(`^[a-z][a-z0-9]{1,30}$`)
	typeRe      = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	prefixRe    = regexp.MustCompile(`^[a-z]{1,4}$`)
	phaseRe     = regexp.MustCompile(`^[A-Z][A-Z_]*$`)
	knownRe     = regexp.MustCompile(`^TAB-F[0-9]{2}: .+`)
	attrNameRe  = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)?$`)
	enumValueRe = regexp.MustCompile(`^([A-Z][A-Z0-9_]*|[a-z][a-z0-9]*)$`)
	labelNameRe = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)
	domainRe    = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)+/$`)
)

// Problems collects the findings of a check, each prefixed with its rule.
type Problems []string

func (p *Problems) add(rule, format string, args ...any) {
	*p = append(*p, rule+" "+fmt.Sprintf(format, args...))
}

// Err returns nil when there is no problem.
func (p Problems) Err() error {
	if len(p) == 0 {
		return nil
	}
	return errors.New(strings.Join(p, "\n"))
}

// Check runs TAB-01 to TAB-11 on a loaded registry.
func (r *Registry) Check() Problems {
	var p Problems

	// TAB-01: the registry declares its version.
	if !semverRe.MatchString(r.Tabula.Version) {
		p.add("TAB-01", "version %q is not MAJOR.MINOR.PATCH", r.Tabula.Version)
	}
	if _, ok := strength[r.Tabula.Status]; !ok {
		p.add("TAB-01", "registry status %q is unknown", r.Tabula.Status)
	}

	// TAB-02: namespaces are unique tokens with a known status and plane.
	ns := map[string]Namespace{}
	for _, n := range r.Namespaces {
		if !namespaceRe.MatchString(n.Name) {
			p.add("TAB-02", "namespace %q is not one lowercase token", n.Name)
		}
		if strings.HasPrefix(n.Name, "essingan") {
			p.add("TAB-02", "namespace %q uses a reserved prefix", n.Name)
		}
		if _, dup := ns[n.Name]; dup {
			p.add("TAB-02", "namespace %q is listed twice", n.Name)
		}
		if _, ok := strength[n.Status]; !ok {
			p.add("TAB-02", "namespace %q: status %q is unknown", n.Name, n.Status)
		}
		if len(n.Planes) == 0 {
			p.add("TAB-02", "namespace %q has no plane", n.Name)
		}
		for _, pl := range n.Planes {
			if pl != "hub" && pl != "spoke" {
				p.add("TAB-02", "namespace %q: plane %q is neither hub nor spoke", n.Name, pl)
			}
		}
		if strings.TrimSpace(n.IntroducedBy) == "" {
			p.add("TAB-02", "namespace %q cites no decision", n.Name)
		}
		ns[n.Name] = n
	}

	patterns := map[string]bool{}
	for _, pt := range r.Patterns {
		patterns[pt.ID] = true
	}
	shapes := map[string]Shape{}
	for _, s := range r.Shapes {
		if !prefixRe.MatchString(s.EriPrefix) {
			p.add("TAB-07", "shape %q: prefix %q is not 1 to 4 lowercase letters", s.Name, s.EriPrefix)
		}
		shapes[s.Name] = s
	}
	profiles := map[string]bool{}
	for _, pr := range r.Lifecycle.Profiles {
		profiles[pr.Name] = true
	}

	// TAB-03, TAB-04, TAB-05, TAB-06, TAB-09, TAB-10, TAB-11: one type at a time.
	types := map[string]ResourceType{}
	for _, t := range r.ResourceTypes {
		ref := t.Ref()
		n, ok := ns[t.Namespace]
		switch {
		case !ok:
			p.add("TAB-03", "%s: namespace %q is not registered", ref, t.Namespace)
		case strength[t.Status] > strength[n.Status] && t.Status != "deprecated":
			p.add("TAB-03", "%s is %s while its namespace is %s", ref, t.Status, n.Status)
		}
		if _, ok := strength[t.Status]; !ok {
			p.add("TAB-03", "%s: status %q is unknown", ref, t.Status)
		}
		if !typeRe.MatchString(t.Type) {
			p.add("TAB-04", "%s: type is not kebab-case", ref)
		}
		if _, dup := types[ref]; dup {
			p.add("TAB-04", "%s is listed twice", ref)
		}
		types[ref] = t

		switch t.IDForm {
		case "eri", "eri-as-name", "none":
			if !prefixRe.MatchString(t.EriPrefix) {
				p.add("TAB-05", "%s: id_form %s needs an ERI prefix of 1 to 4 lowercase letters, got %q", ref, t.IDForm, t.EriPrefix)
			}
		case "name", "account-id", "pending":
			if t.EriPrefix != "" {
				p.add("TAB-05", "%s: id_form %s takes no ERI prefix", ref, t.IDForm)
			}
		default:
			p.add("TAB-05", "%s: id_form %q is unknown", ref, t.IDForm)
		}
		if t.IDForm == "pending" && t.KnownIssue == "" {
			p.add("TAB-05", "%s: a pending prefix is a gap; record it as a known_issue", ref)
		}
		for _, lp := range append(slices.Clone(t.LegacyPrefixes), t.ProposedPrefix) {
			if lp != "" && !prefixRe.MatchString(lp) {
				p.add("TAB-05", "%s: prefix %q is not 1 to 4 lowercase letters", ref, lp)
			}
		}
		if t.Shape != "" {
			s, ok := shapes[t.Shape]
			if !ok {
				p.add("TAB-07", "%s: shape %q is not declared in tabula.yaml", ref, t.Shape)
			} else if s.EriPrefix != t.EriPrefix {
				p.add("TAB-07", "%s: shape %s carries prefix %q, the type says %q", ref, t.Shape, s.EriPrefix, t.EriPrefix)
			}
		}

		for _, pt := range t.Patterns {
			if !patterns[pt] {
				p.add("TAB-06", "%s: pattern %q is not declared in tabula.yaml", ref, pt)
			}
		}
		if slices.Contains(t.Patterns, "E8") && t.Parent == "" {
			p.add("TAB-06", "%s: a sub-resource (E8) names its parent", ref)
		}
		if len(t.Patterns) == 0 && t.IDForm != "none" && t.Example != "" && t.KnownIssue == "" {
			p.add("TAB-06", "%s: an ERN with no pattern is a gap; record it as a known_issue", ref)
		}

		if !profiles[t.Lifecycle] {
			p.add("TAB-09", "%s: lifecycle profile %q is not declared in lifecycle.yaml", ref, t.Lifecycle)
		}
		if t.KnownIssue != "" && !knownRe.MatchString(t.KnownIssue) {
			p.add("TAB-11", "%s: known_issue must start with TAB-Fnn: ", ref)
		}
		checkExample(&p, t)
		if strings.TrimSpace(t.IntroducedBy) == "" {
			p.add("TAB-04", "%s cites no decision", ref)
		}
	}
	for _, t := range r.ResourceTypes {
		if t.Parent != "" {
			if _, ok := types[t.Parent]; !ok {
				p.add("TAB-06", "%s: parent %q is not a registered type", t.Ref(), t.Parent)
			}
		}
		if t.Attaches != nil {
			for _, ref := range append(slices.Clone(t.Attaches.From), t.Attaches.To...) {
				if _, ok := types[ref]; !ok {
					p.add("TAB-10", "%s: attaches %q, which is not a registered type", t.Ref(), ref)
				}
			}
		}
	}

	checkPrefixes(&p, r, shapes)
	checkAttributeSets(&p, r, types)

	// TAB-09: the shared states are ADR-0057 D3's, and each phase maps onto one of them.
	if !slices.Equal(r.Lifecycle.States, sharedStates) {
		p.add("TAB-09", "states %v are not ADR-0057 D3's %v", r.Lifecycle.States, sharedStates)
	}
	seenProfile := map[string]bool{}
	for _, pr := range r.Lifecycle.Profiles {
		if seenProfile[pr.Name] {
			p.add("TAB-09", "profile %q is listed twice", pr.Name)
		}
		seenProfile[pr.Name] = true
		seenPhase := map[string]bool{}
		for _, ph := range pr.Phases {
			if !phaseRe.MatchString(ph.Phase) {
				p.add("TAB-09", "profile %s: phase %q is not UPPER_SNAKE", pr.Name, ph.Phase)
			}
			if seenPhase[ph.Phase] {
				p.add("TAB-09", "profile %s: phase %s is listed twice", pr.Name, ph.Phase)
			}
			seenPhase[ph.Phase] = true
			if !slices.Contains(sharedStates, ph.State) {
				p.add("TAB-09", "profile %s: phase %s maps to %q, not a shared state", pr.Name, ph.Phase, ph.State)
			}
		}
	}
	return p
}

// checkExample is TAB-11: an example ERN names the type's namespace and ends on the type and its identifier.
// The library's tests parse every example (go/registry_test.go); this check needs no library.
func checkExample(p *Problems, t ResourceType) {
	ref := t.Ref()
	if t.Example == "" {
		if t.IDForm != "none" && t.IDForm != "pending" && t.KnownIssue == "" && len(t.Patterns) > 0 {
			p.add("TAB-11", "%s has no example", ref)
		}
		return
	}
	parts := strings.SplitN(t.Example, ":", 6)
	if len(parts) != 6 || parts[0] != "ern" {
		p.add("TAB-11", "%s: example %q is not an ERN", ref, t.Example)
		return
	}
	if parts[2] != t.Namespace {
		p.add("TAB-11", "%s: example %q names namespace %q", ref, t.Example, parts[2])
	}
	segs := strings.Split(parts[5], "/")
	if t.IDForm == "account-id" || t.IDForm == "name" {
		if !slices.Contains(segs, t.Type) {
			p.add("TAB-11", "%s: example %q does not carry the type segment", ref, t.Example)
		}
		return
	}
	n := len(segs)
	if n < 2 || segs[n-2] != t.Type || !strings.HasPrefix(segs[n-1], t.EriPrefix+"-") {
		p.add("TAB-11", "%s: example %q does not end on %s/%s-…", ref, t.Example, t.Type, t.EriPrefix)
	}
}

// checkPrefixes is TAB-07 and TAB-08: a current prefix belongs to one type, or to one shared shape; every clash
// is a listed exception, and every listed exception still clashes. A proposed prefix is free.
func checkPrefixes(p *Problems, r *Registry, shapes map[string]Shape) {
	holders := map[string][]ResourceType{}
	for _, t := range r.ResourceTypes {
		if t.EriPrefix != "" {
			holders[t.EriPrefix] = append(holders[t.EriPrefix], t)
		}
	}
	shapeOf := map[string]string{}
	for _, s := range shapes {
		if other, dup := shapeOf[s.EriPrefix]; dup {
			p.add("TAB-07", "shapes %s and %s share prefix %q", other, s.Name, s.EriPrefix)
		}
		shapeOf[s.EriPrefix] = s.Name
	}
	excepted := map[string][]string{}
	for _, e := range r.Exceptions {
		refs := slices.Clone(e.Types)
		sort.Strings(refs)
		excepted[e.Prefix] = refs
	}

	clashes := map[string][]string{}
	for prefix, ts := range holders {
		shape, isShape := shapeOf[prefix]
		var foreign []string
		for _, t := range ts {
			if isShape && t.Shape == shape {
				continue
			}
			foreign = append(foreign, t.Ref())
		}
		if isShape && len(foreign) > 0 {
			p.add("TAB-07", "prefix %q is shape %s's; %v take it without the shape", prefix, shape, foreign)
			continue
		}
		if !isShape && len(ts) > 1 {
			refs := make([]string, 0, len(ts))
			for _, t := range ts {
				refs = append(refs, t.Ref())
			}
			sort.Strings(refs)
			clashes[prefix] = refs
		}
	}
	for prefix, refs := range clashes {
		want, ok := excepted[prefix]
		switch {
		case !ok:
			p.add("TAB-07", "prefix %q is held by %v: one prefix, one type", prefix, refs)
		case !slices.Equal(want, refs):
			p.add("TAB-08", "prefix %q is held by %v; the exception lists %v", prefix, refs, want)
		}
	}
	for prefix := range excepted {
		if _, still := clashes[prefix]; !still {
			p.add("TAB-08", "exception %q no longer clashes: remove it", prefix)
		}
	}

	// A proposed prefix must be free of every current, legacy and shape prefix.
	taken := map[string]string{}
	for _, t := range r.ResourceTypes {
		if t.EriPrefix != "" {
			taken[t.EriPrefix] = t.Ref()
		}
		for _, lp := range t.LegacyPrefixes {
			taken[lp] = t.Ref() + " (legacy)"
		}
	}
	for _, t := range r.ResourceTypes {
		if t.ProposedPrefix == "" {
			continue
		}
		if who, ok := taken[t.ProposedPrefix]; ok {
			p.add("TAB-07", "%s: proposed prefix %q is already %s's", t.Ref(), t.ProposedPrefix, who)
		}
		if s, ok := shapeOf[t.ProposedPrefix]; ok {
			p.add("TAB-07", "%s: proposed prefix %q is shape %s's", t.Ref(), t.ProposedPrefix, s)
		}
	}
	// A legacy prefix never names another type's current prefix, except inside a listed exception.
	for _, t := range r.ResourceTypes {
		for _, lp := range t.LegacyPrefixes {
			for _, h := range holders[lp] {
				if h.Ref() == t.Ref() {
					continue
				}
				if refs, ok := excepted[lp]; ok && slices.Contains(refs, t.Ref()) {
					continue
				}
				p.add("TAB-07", "%s: legacy prefix %q is %s's current prefix", t.Ref(), lp, h.Ref())
			}
		}
	}
}

// Accepted returns the namespaces the ERN library accepts: active and provisional, sorted.
func (r *Registry) Accepted() []string {
	var out []string
	for _, n := range r.Namespaces {
		if n.Status == "active" || n.Status == "provisional" {
			out = append(out, n.Name)
		}
	}
	sort.Strings(out)
	return out
}

var attrTypes = map[string]bool{"enum": true, "boolean": true, "integer": true, "code": true, "ern": true,
	"list-of-enum": true, "object": true}
var setBy = map[string]bool{"owner": true, "person": true, "landing-zone": true}
var fates = map[string]bool{"merged": true, "observed": true, "dropped": true}

// LabelValue is how a contract value is written in a label: lower-kebab-case.
func LabelValue(v string) string { return strings.ReplaceAll(strings.ToLower(v), "_", "-") }

// checkAttributeSets is TAB-13: an attribute set is named and versioned, carried by registered types; its attributes
// are unique, typed, with closed values that fit a label; its labels are unique, under its domain, valid Kubernetes
// label keys; a retired attribute is never an attribute again, and a merged one names where it went.
func checkAttributeSets(p *Problems, r *Registry, types map[string]ResourceType) {
	seenSet := map[string]bool{}
	for _, set := range r.AttributeSets {
		name := set.Name
		if !typeRe.MatchString(name) {
			p.add("TAB-13", "attribute set %q is not kebab-case", name)
		}
		if seenSet[name] {
			p.add("TAB-13", "attribute set %q is listed twice", name)
		}
		seenSet[name] = true
		if !semverRe.MatchString(set.Version) {
			p.add("TAB-13", "%s: version %q is not MAJOR.MINOR.PATCH", name, set.Version)
		}
		if _, ok := strength[set.Status]; !ok {
			p.add("TAB-13", "%s: status %q is unknown", name, set.Status)
		}
		if strings.TrimSpace(set.IntroducedBy) == "" {
			p.add("TAB-13", "%s cites no decision", name)
		}
		if !domainRe.MatchString(set.LabelDomain) {
			p.add("TAB-13", "%s: label domain %q is not a DNS name ending in /", name, set.LabelDomain)
		}
		if len(set.CarriedBy) == 0 {
			p.add("TAB-13", "%s is carried by no type", name)
		}
		for _, ref := range set.CarriedBy {
			if _, ok := types[ref]; !ok {
				p.add("TAB-13", "%s: carried by %q, which is not a registered type", name, ref)
			}
		}
		attrs := map[string]Attribute{}
		labels := map[string]string{}
		for _, a := range set.Attributes {
			ref := name + "." + a.Name
			if !attrNameRe.MatchString(a.Name) {
				p.add("TAB-13", "%s: name is not snake_case", ref)
			}
			if _, dup := attrs[a.Name]; dup {
				p.add("TAB-13", "%s is listed twice", ref)
			}
			attrs[a.Name] = a
			if !attrTypes[a.Type] {
				p.add("TAB-13", "%s: type %q is unknown", ref, a.Type)
			}
			if !setBy[a.SetBy] {
				p.add("TAB-13", "%s: set_by %q is not owner, person or landing-zone", ref, a.SetBy)
			}
			enum := a.Type == "enum" || a.Type == "list-of-enum"
			if enum && len(a.Values) == 0 {
				p.add("TAB-13", "%s: an enum has closed values", ref)
			}
			if !enum && len(a.Values) > 0 {
				p.add("TAB-13", "%s: only an enum lists values", ref)
			}
			if (a.Type == "code" || a.Type == "ern") && a.Pattern == "" {
				p.add("TAB-13", "%s: a %s has a pattern", ref, a.Type)
			}
			if a.Pattern != "" {
				if _, err := regexp.Compile(a.Pattern); err != nil {
					p.add("TAB-13", "%s: pattern does not compile: %v", ref, err)
				}
			}
			seenValue := map[string]bool{}
			for _, v := range a.Values {
				if !enumValueRe.MatchString(v) {
					p.add("TAB-13", "%s: value %q is neither UPPER_SNAKE nor a lowercase token", ref, v)
				}
				if seenValue[v] {
					p.add("TAB-13", "%s: value %q is listed twice", ref, v)
				}
				seenValue[v] = true
				if a.Label != "" && len(LabelValue(v)) > 63 {
					p.add("TAB-13", "%s: value %q is longer than a label value", ref, v)
				}
			}
			if a.Default != "" && enum && !seenValue[a.Default] {
				p.add("TAB-13", "%s: default %q is not one of its values", ref, a.Default)
			}
			if a.Label != "" {
				key, ok := strings.CutPrefix(a.Label, set.LabelDomain)
				switch {
				case !ok:
					p.add("TAB-13", "%s: label %q is not under %s", ref, a.Label, set.LabelDomain)
				case len(key) > 63 || !labelNameRe.MatchString(key):
					p.add("TAB-13", "%s: label %q is not a valid label name", ref, a.Label)
				}
				if other, dup := labels[a.Label]; dup {
					p.add("TAB-13", "%s: label %q is already %s's", ref, a.Label, other)
				}
				labels[a.Label] = a.Name
			}
		}
		for _, a := range set.Attributes {
			if parent, _, dotted := strings.Cut(a.Name, "."); dotted {
				if pa, ok := attrs[parent]; !ok || pa.Type != "object" {
					p.add("TAB-13", "%s.%s: its parent %q is not an object attribute", name, a.Name, parent)
				}
			}
		}
		for _, rt := range set.Retired {
			ref := name + "." + rt.Name
			if _, back := attrs[rt.Name]; back {
				p.add("TAB-13", "%s is retired and listed as an attribute: a retired name is never reused", ref)
			}
			if !fates[rt.Fate] {
				p.add("TAB-13", "%s: fate %q is not merged, observed or dropped", ref, rt.Fate)
			}
			if rt.Fate == "merged" {
				if _, ok := attrs[rt.Into]; !ok {
					p.add("TAB-13", "%s: merged into %q, which is not an attribute", ref, rt.Into)
				}
			}
			if strings.TrimSpace(rt.Why) == "" || !semverRe.MatchString(rt.Version) {
				p.add("TAB-13", "%s: a retirement gives its version and its reason", ref)
			}
		}
	}
}
