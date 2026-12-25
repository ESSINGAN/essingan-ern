package ern

import "testing"

// A Spoke is E11: its home is its location, for life (ADR-0075 D2, ADR-0051 D14).
func TestNewSpoke(t *testing.T) {
	const spk = "spk-01jes2w4y6a8c3d5"
	for _, c := range []struct {
		location, account, want string
	}{
		{"scaleway-fr-par", acct, "ern:essingan:spoke:scaleway-fr-par:" + acct + ":spoke/" + spk},
		{"lithos-s-01jd2v8k4m7q9x3a", acct, "ern:essingan:spoke:lithos-s-01jd2v8k4m7q9x3a:" + acct + ":spoke/" + spk},
		{"scaleway-fr-par", "", "ern:essingan:spoke:scaleway-fr-par::spoke/" + spk}, // the managed Platform's form
	} {
		e, err := NewSpoke(c.location, c.account, spk)
		if err != nil || e.String() != c.want || e.Pattern() != E11 {
			t.Errorf("NewSpoke(%q, %q) = %q (%s), %v; want %q", c.location, c.account, e, e.Pattern(), err, c.want)
		}
	}
	for _, c := range []struct{ location, account, id string }{
		{"", acct, spk},         // no home
		{"scaleway", acct, spk}, // not <provider>-<region>
		{"scaleway-fr-par", acct, "p-01jes2w4y6a8c3d5"}, // not a Spoke ERI
		{"scaleway-fr-par", "12", spk},                  // bad account
	} {
		if e, err := NewSpoke(c.location, c.account, c.id); err == nil {
			t.Errorf("NewSpoke(%q, %q, %q) = %q, want an error", c.location, c.account, c.id, e)
		}
	}
}

// The account-level builder no longer makes a Spoke without its home.
func TestNewAccountResourceRefusesASpoke(t *testing.T) {
	if e, err := NewAccountResource("spoke", acct, "spoke", "spk-01jes2w4y6a8c3d5"); err == nil {
		t.Errorf("NewAccountResource(spoke) = %q, want an error", e)
	}
	if _, err := NewAccountResource("spoke", acct, "managed-platform-tenancy", "mpt-01jex6a8c2e4g7h9"); err != nil {
		t.Errorf("other spoke resources stay E2: %v", err)
	}
}

func TestSpokeSubResource(t *testing.T) {
	s, err := NewSpoke("scaleway-fr-par", acct, "spk-01jes2w4y6a8c3d5")
	if err != nil {
		t.Fatal(err)
	}
	sub, err := s.Sub("capacity-attachment", "cat-01jf4x2n5r8t2y6c")
	if err != nil || sub.Pattern() != E8 || sub.Location != "scaleway-fr-par" {
		t.Errorf("Sub = %q (%s), %v", sub, sub.Pattern(), err)
	}
}

func TestMatchSpokesByHome(t *testing.T) {
	name := "ern:essingan:spoke:scaleway-fr-par:" + acct + ":spoke/spk-01jes2w4y6a8c3d5"
	for pattern, want := range map[string]bool{
		"ern:essingan:spoke:scaleway-fr-*:" + acct + ":spoke/*": true,
		"ern:essingan:spoke:hetzner-*:" + acct + ":spoke/*":     false,
		"ern:essingan:spoke::" + acct + ":spoke/*":              false, // the empty location of the v0.1 pattern
	} {
		if got, err := Match(pattern, name); err != nil || got != want {
			t.Errorf("Match(%q) = %v, %v; want %v", pattern, got, err, want)
		}
	}
}
