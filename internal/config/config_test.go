package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	yaml "go.yaml.in/yaml/v3"
)

func validRaw(t *testing.T) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "config", "valid.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := yaml.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func marshal(t *testing.T, m map[string]any) []byte {
	t.Helper()
	data, err := yaml.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func at(t *testing.T, m map[string]any, path string) any {
	t.Helper()
	var cur any = m
	for _, seg := range strings.Split(path, ".") {
		if idx, err := strconv.Atoi(seg); err == nil {
			cur = cur.([]any)[idx]
			continue
		}
		cur = cur.(map[string]any)[seg]
	}
	return cur
}

func remove(t *testing.T, m map[string]any, path string) {
	t.Helper()
	segs := strings.Split(path, ".")
	parent := at(t, m, strings.Join(segs[:len(segs)-1], "."))
	delete(parent.(map[string]any), segs[len(segs)-1])
}

func errKeys(errs []FieldError) string {
	var parts []string
	for _, e := range errs {
		parts = append(parts, e.Error())
	}
	return strings.Join(parts, "\n")
}

func TestValidConfigLoads(t *testing.T) {
	cfg, errs := Load(marshal(t, validRaw(t)))
	if len(errs) > 0 {
		t.Fatalf("valid config must load: %s", errKeys(errs))
	}
	if cfg.Server.Listen != "0.0.0.0:8443" || cfg.Jobs.Forks != 20 || cfg.SSH.Port != 22 {
		t.Fatal("explicit defaults from the type must be applied")
	}
}

// AC: AC-FR18-1
func TestMissingRequiredParamNamesIt(t *testing.T) {
	for _, path := range []string{
		"run.mode",
		"server.public_url",
		"db.dsn",
		"access.bootstrap_admin",
		"host_binding.attribute",
		"ssh.host_key.initial",
		"ssh.host_key.on_change",
		"artifacts.delivery",
		"evidence.archive",
		"tenants.0.name",
		"tenants.0.ldap.servers",
		"tenants.0.ldap.nesting",
	} {
		t.Run(path, func(t *testing.T) {
			m := validRaw(t)
			remove(t, m, path)
			_, errs := Load(marshal(t, m))
			if len(errs) == 0 {
				t.Fatalf("missing %s must fail", path)
			}
			want := strings.ReplaceAll(path, ".0.", "[0].")
			if !strings.Contains(errKeys(errs), want) {
				t.Fatalf("error must name %q, got: %s", want, errKeys(errs))
			}
		})
	}
}

// AC: AC-FR18-5
func TestOfflineStructureValidation(t *testing.T) {
	t.Run("unknown field", func(t *testing.T) {
		m := validRaw(t)
		m["bogus_section"] = map[string]any{"x": 1}
		_, errs := Load(marshal(t, m))
		if len(errs) == 0 || !strings.Contains(errKeys(errs), "bogus_section") {
			t.Fatalf("unknown field must fail: %s", errKeys(errs))
		}
	})
	t.Run("bad enum", func(t *testing.T) {
		m := validRaw(t)
		at(t, m, "run").(map[string]any)["mode"] = "banana"
		_, errs := Load(marshal(t, m))
		if len(errs) == 0 || !strings.Contains(errKeys(errs), "run.mode") {
			t.Fatalf("bad enum must fail naming key: %s", errKeys(errs))
		}
	})
	t.Run("bad secret ref", func(t *testing.T) {
		m := validRaw(t)
		at(t, m, "db").(map[string]any)["password"] = "/etc/cps/plain"
		_, errs := Load(marshal(t, m))
		if len(errs) == 0 || !strings.Contains(errKeys(errs), "db.password") {
			t.Fatalf("plain secret must fail: %s", errKeys(errs))
		}
	})
	t.Run("bad duration", func(t *testing.T) {
		m := validRaw(t)
		m["session"] = map[string]any{"ttl": "eight hours"}
		_, errs := Load(marshal(t, m))
		if len(errs) == 0 || !strings.Contains(errKeys(errs), "session.ttl") {
			t.Fatalf("bad duration must fail: %s", errKeys(errs))
		}
	})
}

// AC: AC-FR15-2
func TestNoTenantsRejected(t *testing.T) {
	m := validRaw(t)
	m["tenants"] = []any{}
	_, errs := Load(marshal(t, m))
	if len(errs) == 0 || !strings.Contains(errKeys(errs), "tenants") {
		t.Fatalf("config without tenants must fail: %s", errKeys(errs))
	}
}

// AC: AC-FR15-3, AC-FS-33
func TestEqualScopesRejectedNestingAllowed(t *testing.T) {
	m := validRaw(t)
	first := at(t, m, "tenants.0").(map[string]any)
	second := map[string]any{
		"name":  "corp-copy",
		"scope": map[string]any{"type": "domain", "value": "CORP.EXAMPLE.COM"},
		"ldap":  first["ldap"],
	}
	m["tenants"] = []any{first, second}
	_, errs := Load(marshal(t, m))
	if len(errs) == 0 || !strings.Contains(errKeys(errs), "scope equals") {
		t.Fatalf("equal scopes must fail: %s", errKeys(errs))
	}
	second["scope"] = map[string]any{"type": "dn", "value": "OU=Branch,DC=corp,DC=example,DC=com"}
	_, errs = Load(marshal(t, m))
	if len(errs) > 0 {
		t.Fatalf("nested scopes must be allowed: %s", errKeys(errs))
	}
}

// AC: AC-FR18-5
func TestConditionalRules(t *testing.T) {
	t.Run("SQ-D6 no auth mechanism", func(t *testing.T) {
		m := validRaw(t)
		at(t, m, "auth.ldap_bind").(map[string]any)["enabled"] = false
		_, errs := Load(marshal(t, m))
		if len(errs) == 0 || !strings.Contains(errKeys(errs), "SQ-D6") {
			t.Fatalf("no auth mechanism must fail: %s", errKeys(errs))
		}
	})
	t.Run("SQ-F3 file store without path", func(t *testing.T) {
		m := validRaw(t)
		remove(t, m, "ssh.key.path")
		_, errs := Load(marshal(t, m))
		if len(errs) == 0 || !strings.Contains(errKeys(errs), "ssh.key.path") {
			t.Fatalf("file store without path must fail: %s", errKeys(errs))
		}
	})
	t.Run("SQ-F9 auto policy without risk ack", func(t *testing.T) {
		m := validRaw(t)
		at(t, m, "ssh.host_key").(map[string]any)["initial"] = "auto"
		_, errs := Load(marshal(t, m))
		if len(errs) == 0 || !strings.Contains(errKeys(errs), "risk_ack.host_key") {
			t.Fatalf("auto policy without risk ack must fail: %s", errKeys(errs))
		}
	})
	t.Run("SQ-K1 retention unset", func(t *testing.T) {
		m := validRaw(t)
		at(t, m, "evidence").(map[string]any)["retention"] = map[string]any{}
		_, errs := Load(marshal(t, m))
		if len(errs) == 0 || !strings.Contains(errKeys(errs), "evidence.retention") {
			t.Fatalf("unset retention must fail: %s", errKeys(errs))
		}
	})
}

func TestRegistryInvariants(t *testing.T) {
	params := Registry()
	if len(params) < 80 {
		t.Fatalf("suspiciously few parameters: %d", len(params))
	}
	seen := map[string]bool{}
	for _, p := range params {
		if p.SQ == "" || p.Question == "" || p.Who == "" || p.Format == "" {
			t.Errorf("%s: incomplete metadata", p.Key)
		}
		id := p.SQ + "/" + p.Key
		if seen[id] {
			t.Errorf("duplicate param %s", id)
		}
		seen[id] = true
		if (p.Req == "cross" || p.Req == "optional") && p.HasDefault {
			t.Errorf("%s: conditional/optional param must not carry a default", p.Key)
		}
	}
}
