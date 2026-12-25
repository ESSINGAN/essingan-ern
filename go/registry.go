package ern

import "slices"

// ResourceType is one entry of Tabula's registry (registry/resource-types.yaml, ADR-0088): a resource type of a
// service namespace, its ERI prefix and the ERN patterns it is named with. The table is generated; the registry is
// its only source.
type ResourceType struct {
	Namespace      string    // the service namespace that owns the type
	Type           string    // the type segment of the resource path
	IDForm         string    // eri, eri-as-name, name, account-id, none or pending
	Prefix         string    // the current ERI prefix, empty for name, account-id and pending
	LegacyPrefixes []string  // prefixes still found in data or examples, never minted again
	ProposedPrefix string    // a prefix proposed to replace Prefix, not minted until decided
	Patterns       []Pattern // the Doc 73-01 §4 patterns the type is named with
	Parent         string    // the parent type of a sub-resource (E8), as <namespace>/<type>
	Lifecycle      string    // the phase profile of registry/lifecycle.yaml
	Status         string    // active, provisional, proposed or deprecated
	Example        string    // an example ERN
	KnownIssue     string    // a TAB-Fnn finding the type carries, if any
}

// Ref returns the type's reference, <namespace>/<type>.
func (t ResourceType) Ref() string { return t.Namespace + "/" + t.Type }

// ResourceTypes returns a copy of the registered resource types, in the registry's order.
func ResourceTypes() []ResourceType {
	out := make([]ResourceType, len(resourceTypes))
	for i, t := range resourceTypes {
		t.LegacyPrefixes = slices.Clone(t.LegacyPrefixes)
		t.Patterns = slices.Clone(t.Patterns)
		out[i] = t
	}
	return out
}

// LookupResourceType returns the registered type typ of namespace ns.
func LookupResourceType(ns, typ string) (ResourceType, bool) {
	for _, t := range resourceTypes {
		if t.Namespace == ns && t.Type == typ {
			t.LegacyPrefixes = slices.Clone(t.LegacyPrefixes)
			t.Patterns = slices.Clone(t.Patterns)
			return t, true
		}
	}
	return ResourceType{}, false
}
