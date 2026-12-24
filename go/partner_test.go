package ern

import (
	"strings"
	"testing"
)

// partnerShapes is where each partner prefix lives (ADR-0086 D9 and its review).
var partnerShapes = map[string]struct{ service, resourceType string }{
	PrefixPartnerProfile:   {"partner", "profile"},
	PrefixPartnerLink:      {"partner", "link"},
	PrefixChannelLink:      {"partner", "channel-link"},
	PrefixDealRegistration: {"partner", "deal"},
	PrefixResalePriceList:  {"partner", "price-list"},
	PrefixStatement:        {"billing", "statement"},
	PrefixPayout:           {"billing", "payout"},
	PrefixOrderProposal:    {"scu", "order-proposal"},
	PrefixProgramChange:    {"partnerprogram", "change"},
}

// takenPrefixes are the ERI prefixes the Hub API contract, the other API
// descriptions and Doc 73-01 already use.
var takenPrefixes = []string{
	"o", "p", "u", "sa", "ag", "g", "r", "pol", "idp", "ivt", "att", "mfa", "cred", "sub", "pm", "inv",
	"est", "ord", "cap", "rep", "spk", "op", "evt", "pln", "mnt", "ldb", "dbr", "db", "bnd", "bk", "pg",
	"ses", "apr", "mpt", "lgo", "lz", "tg", "tgt", "rm", "q", "vm", "s", "crg", "repo",
}

func TestNewNamespaces(t *testing.T) {
	for _, s := range []string{"partner", "partnerprogram", "clavis", "officina"} {
		if !IsService(s) {
			t.Errorf("IsService(%q) = false", s)
		}
	}
	for _, s := range []string{"partners", "norma", "x-acme-scan"} {
		if IsService(s) {
			t.Errorf("IsService(%q) = true", s)
		}
	}
}

func TestPartnerPrefixes(t *testing.T) {
	list := PartnerPrefixes()
	if len(list) != len(partnerShapes) {
		t.Fatalf("PartnerPrefixes() = %v, want %d prefixes", list, len(partnerShapes))
	}
	seen := map[string]bool{}
	for _, p := range takenPrefixes {
		seen[p] = true
	}
	for _, p := range list {
		if !eriPrefixRe.MatchString(p) {
			t.Errorf("prefix %q does not fit %s", p, eriPrefixRe)
		}
		if seen[p] {
			t.Errorf("prefix %q is already taken", p)
		}
		seen[p] = true
		id, err := NewERI(p)
		if err != nil || !IsERIOf(p, id) {
			t.Errorf("NewERI(%q) = %q, %v", p, id, err)
		}
	}
}

// Every partner resource builds and parses as E2 in its namespace, and the
// shared vectors hold one valid name for each.
func TestPartnerShapes(t *testing.T) {
	valid := loadVectors(t).Valid
	for prefix, shape := range partnerShapes {
		id, err := NewERI(prefix)
		if err != nil {
			t.Fatal(err)
		}
		e, err := NewAccountResource(shape.service, acct, shape.resourceType, id)
		if err != nil {
			t.Errorf("NewAccountResource(%s, %s, %s): %v", shape.service, shape.resourceType, id, err)
			continue
		}
		if got, err := Parse(e.String()); err != nil || got.Pattern() != E2 {
			t.Errorf("Parse(%q) = %v, %v; want E2", e, got.Pattern(), err)
		}
		found := false
		for _, c := range valid {
			if c.Pattern == E2 && strings.Contains(c.ERN, ":"+shape.service+"::") &&
				strings.Contains(c.ERN, ":"+shape.resourceType+"/"+prefix+"-") {
				found = true
			}
		}
		if !found {
			t.Errorf("no valid vector for %s:%s/%s-…", shape.service, shape.resourceType, prefix)
		}
	}
	if _, err := NewManaged("partner", "price-list", "wholesale"); err != nil {
		t.Errorf("the wholesale price list: %v", err)
	}
}
