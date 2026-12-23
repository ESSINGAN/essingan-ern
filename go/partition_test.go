package ern

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"strings"
	"testing"
)

// resetPartition clears the configured partition and the fallback warning,
// and does it again when the test ends, so no test leaks state to another.
func resetPartition(t *testing.T) {
	t.Helper()
	reset := func() {
		configured.Store(nil)
		fallbackWarned.Store(false)
	}
	reset()
	t.Cleanup(reset)
}

// captureLog sends the default slog logger to a buffer until the test ends.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &buf
}

func TestConfigure(t *testing.T) {
	cases := []struct {
		partition string
		ok        bool
	}{
		{"essingan", true},
		{"essingan-test", true},
		{"essingan-acme01", true},
		{"", false},
		{"ESSINGAN", false},
		{"essingan-", false},
		{"aws", false},
		{"essingan-a-b", false},
	}
	for _, c := range cases {
		resetPartition(t)
		err := Configure(c.partition)
		if c.ok {
			if err != nil {
				t.Errorf("Configure(%q): %v", c.partition, err)
			} else if got := Partition(); got != c.partition {
				t.Errorf("after Configure(%q), Partition() = %q", c.partition, got)
			}
			continue
		}
		if !errors.Is(err, ErrInvalid) {
			t.Errorf("Configure(%q): %v, want ErrInvalid", c.partition, err)
		}
		if configured.Load() != nil {
			t.Errorf("Configure(%q) failed but stored a partition", c.partition)
		}
	}
}

func TestConfigureAgainReplaces(t *testing.T) {
	resetPartition(t)
	if err := Configure("essingan-one"); err != nil {
		t.Fatal(err)
	}
	if err := Configure("essingan-two"); err != nil {
		t.Fatal(err)
	}
	if got := Partition(); got != "essingan-two" {
		t.Errorf("Partition() = %q, want essingan-two", got)
	}
	// A refused value keeps the one already configured.
	if err := Configure("aws"); err == nil {
		t.Fatal("Configure(aws) accepted")
	}
	if got := Partition(); got != "essingan-two" {
		t.Errorf("after a refused Configure, Partition() = %q, want essingan-two", got)
	}
}

func TestFromEnv(t *testing.T) {
	cases := []struct {
		name  string
		set   bool
		value string
		want  string // "" when FromEnv must fail
	}{
		{"unset", false, "", ""},
		{"empty", true, "", ""},
		{"valid", true, "essingan-test", "essingan-test"},
		{"global", true, "essingan", "essingan"},
		{"upper case", true, "ESSINGAN", ""},
		{"trailing dash", true, "essingan-", ""},
		{"other vendor", true, "aws", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resetPartition(t)
			// t.Setenv restores the variable at the end; set it empty first so
			// that unsetting it below is restored too.
			t.Setenv(PartitionEnv, "")
			if c.set {
				t.Setenv(PartitionEnv, c.value)
			} else {
				unsetenv(t, PartitionEnv)
			}
			err := FromEnv()
			if c.want == "" {
				if err == nil {
					t.Fatalf("FromEnv() accepted %q", c.value)
				}
				if !strings.Contains(err.Error(), PartitionEnv) {
					t.Errorf("FromEnv() error %q does not name %s", err, PartitionEnv)
				}
				if configured.Load() != nil {
					t.Errorf("FromEnv() failed but stored a partition")
				}
				return
			}
			if err != nil {
				t.Fatalf("FromEnv(): %v", err)
			}
			if got := Partition(); got != c.want {
				t.Errorf("Partition() = %q, want %q", got, c.want)
			}
		})
	}
}

func TestBuildersUseConfiguredPartition(t *testing.T) {
	resetPartition(t)
	buf := captureLog(t)
	if err := Configure("essingan-test"); err != nil {
		t.Fatal(err)
	}
	built := map[string]func() (ERN, error){
		"E1": func() (ERN, error) { return NewAccount(acct) },
		"E2": func() (ERN, error) { return NewAccountResource("iam", acct, "user", "u-01jcz7k2m9q4x8n2") },
		"E3": func() (ERN, error) { return NewOrganization(acct, org) },
		"E4": func() (ERN, error) { return NewOrganizationResource("iam", acct, org, "group", "g-01je5k7m9p3r6t8d") },
		"E5": func() (ERN, error) { return NewProject(acct, org, proj) },
		"E6": func() (ERN, error) {
			return NewProjectResource("arca", "scaleway-fr-par", acct, org, proj, "instance", "db-01jf4x2n5r8t2y6c")
		},
		"E7": func() (ERN, error) {
			return NewProjectResource("scu", "", acct, org, proj, "capacity", "cap-01jeq8t2w4y6a9b3")
		},
		"E9":  func() (ERN, error) { return NewManaged("iam", "policy", "AdministratorAccess") },
		"E10": func() (ERN, error) { return NewRoleSession(acct, "Deployer", "ci-run-7731") },
		"E11": func() (ERN, error) { return NewSpoke("scaleway-fr-par", acct, "spk-01jes2w4y6a8c3d5") },
	}
	for name, f := range built {
		e, err := f()
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !strings.HasPrefix(e.String(), "ern:essingan-test:") {
			t.Errorf("%s: %q is not in the configured partition", name, e)
		}
	}
	instance, err := NewProjectResource("arca", "scaleway-fr-par", acct, org, proj, "instance", "db-01jf4x2n5r8t2y6c")
	if err != nil {
		t.Fatal(err)
	}
	// Sub keeps the parent's partition, whatever is configured later.
	if err := Configure("essingan-other"); err != nil {
		t.Fatal(err)
	}
	sub, err := instance.Sub("database", "ldb-01jf4x2n5r8t2y6d")
	if err != nil {
		t.Fatal(err)
	}
	if sub.Partition != "essingan-test" {
		t.Errorf("Sub: partition %q, want the parent's essingan-test", sub.Partition)
	}
	if buf.Len() != 0 {
		t.Errorf("a configured partition must not warn, got %q", buf.String())
	}
}

func TestFallbackWarnsOnce(t *testing.T) {
	resetPartition(t)
	buf := captureLog(t)
	for range 3 {
		if got := Partition(); got != DefaultPartition {
			t.Errorf("Partition() = %q, want the fallback %q", got, DefaultPartition)
		}
		e, err := NewAccount(acct)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := e.String(), "ern:essingan:account::"+acct+":account"; got != want {
			t.Errorf("NewAccount = %q, want %q", got, want)
		}
	}
	out := buf.String()
	if n := strings.Count(out, "level=WARN"); n != 1 {
		t.Fatalf("%d warnings, want exactly 1: %q", n, out)
	}
	for _, want := range []string{PartitionEnv, "removed"} {
		if !strings.Contains(out, want) {
			t.Errorf("the warning %q does not mention %q", out, want)
		}
	}
}

func TestInPartitionIgnoresConfigured(t *testing.T) {
	resetPartition(t)
	if err := Configure("essingan-test"); err != nil {
		t.Fatal(err)
	}
	e, err := NewAccount(acct)
	if err != nil {
		t.Fatal(err)
	}
	moved, err := e.InPartition("essingan-acme01")
	if err != nil {
		t.Fatal(err)
	}
	if moved.Partition != "essingan-acme01" {
		t.Errorf("InPartition: %q", moved)
	}
}

// unsetenv removes key for the rest of the test. The caller has already called
// t.Setenv(key, …), which restores the original value at the end.
func unsetenv(t *testing.T, key string) {
	t.Helper()
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
}
