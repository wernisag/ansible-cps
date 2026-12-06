package authz

import (
	"os"
	"path/filepath"
	"testing"

	yaml "go.yaml.in/yaml/v3"
)

// AC: AC-FR21-1, AC-FS-34
func TestMatrixExhaustive(t *testing.T) {
	if len(Matrix) != 9 {
		t.Fatalf("matrix must have exactly the 9 rows of docs/01 §2, got %d", len(Matrix))
	}
	s := subject()
	second := Scope{DN: "dc=second,dc=root,dc=local"}
	inDN := "cn=ws01,ou=org1,dc=second,dc=root,dc=local"
	outDN := "cn=ws02,ou=org3,dc=third,dc=root,dc=local"

	// Ожидания заданы независимо от Matrix — ловят дрейф таблицы.
	type want struct{ inScope, outScope string }
	expect := map[Action]map[Role]want{
		ActionSelfInstall: {
			RoleNone: {"allow", "allow"}, RoleViewer: {"allow", "allow"}, RoleEditor: {"allow", "allow"}, RoleAdmin: {"allow", "allow"},
		},
		ActionOwnHistory: {
			RoleNone: {"allow", "allow"}, RoleViewer: {"allow", "allow"}, RoleEditor: {"allow", "allow"}, RoleAdmin: {"allow", "allow"},
		},
		ActionViewCatalog: {
			RoleNone: {"forbidden", "forbidden"}, RoleViewer: {"allow", "allow"}, RoleEditor: {"allow", "allow"}, RoleAdmin: {"allow", "allow"},
		},
		ActionViewHosts: {
			RoleNone: {"forbidden", "forbidden"}, RoleViewer: {"allow", "out_of_scope"}, RoleEditor: {"allow", "out_of_scope"}, RoleAdmin: {"allow", "out_of_scope"},
		},
		ActionViewSettings: {
			RoleNone: {"forbidden", "forbidden"}, RoleViewer: {"forbidden", "forbidden"}, RoleEditor: {"allow", "allow"}, RoleAdmin: {"allow", "allow"},
		},
		ActionEditCatalog: {
			RoleNone: {"forbidden", "forbidden"}, RoleViewer: {"forbidden", "forbidden"}, RoleEditor: {"allow", "allow"}, RoleAdmin: {"allow", "allow"},
		},
		ActionHostOps: {
			RoleNone: {"forbidden", "forbidden"}, RoleViewer: {"forbidden", "forbidden"}, RoleEditor: {"allow", "out_of_scope"}, RoleAdmin: {"allow", "out_of_scope"},
		},
		ActionManageBindings: {
			RoleNone: {"forbidden", "forbidden"}, RoleViewer: {"forbidden", "forbidden"}, RoleEditor: {"forbidden", "forbidden"}, RoleAdmin: {"allow", "out_of_scope"},
		},
		ActionEditSettings: {
			RoleNone: {"forbidden", "forbidden"}, RoleViewer: {"forbidden", "forbidden"}, RoleEditor: {"forbidden", "forbidden"}, RoleAdmin: {"forbidden", "forbidden"},
		},
	}
	for a, byRole := range expect {
		for r, w := range byRole {
			bindings := []Binding{}
			if r != RoleNone {
				bindings = append(bindings, Binding{Role: r, Subject: s.User, Scope: second})
			}
			for _, tc := range []struct {
				dn   string
				want string
			}{{inDN, w.inScope}, {outDN, w.outScope}} {
				d := DecideRole(s, bindings, false, a, []string{tc.dn})
				got := "forbidden"
				if d.Allow {
					got = "allow"
				} else if d.Reason != "" {
					got = d.Reason
				}
				if got != tc.want {
					t.Errorf("action=%s role=%s dn=%s: got %s want %s", a, r, tc.dn, got, tc.want)
				}
			}
		}
	}
	if d := DecideRole(s, nil, false, Action("bogus_action"), nil); d.Allow || d.Reason != "forbidden" {
		t.Fatalf("unknown action must be forbidden: %+v", d)
	}
}

func TestScopeContainsSharedCases(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "dn-cases.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Contains []struct {
			Scope  string
			Object string
			Want   bool
		}
	}
	if err := yaml.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases.Contains) == 0 {
		t.Fatal("dn-cases.yaml must contain contains-cases")
	}
	for _, c := range cases.Contains {
		s := Scope{DN: c.Scope}
		if got := s.Contains(c.Object); got != c.Want {
			t.Errorf("scope %q contains %q: got %v want %v", c.Scope, c.Object, got, c.Want)
		}
	}
	if !(Scope{System: true}).Contains("anything") {
		t.Fatal("system scope must contain everything")
	}
}
