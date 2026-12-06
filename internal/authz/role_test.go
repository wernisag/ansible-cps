package authz

import "testing"

func secondDomainScope() Scope { return Scope{DN: "dc=second,dc=root,dc=local"} }

func adminBinding(s Subject) Binding {
	return Binding{Role: RoleAdmin, Subject: s.User, Scope: secondDomainScope()}
}

// AC: AC-FR21-3
func TestScopeTreeSecondDomain(t *testing.T) {
	s := subject()
	b := []Binding{adminBinding(s)}
	cases := []struct {
		dn   string
		want bool
	}{
		{"cn=ws01,ou=org1,dc=second,dc=root,dc=local", true},
		{"cn=ws02,ou=org2,dc=second,dc=root,dc=local", true},
		{"dc=second,dc=root,dc=local", true},
		{"cn=ws03,ou=org3,dc=third,dc=root,dc=local", false},
		{"dc=third,dc=root,dc=local", false},
		{"dc=root,dc=local", false},
	}
	for _, c := range cases {
		d := DecideRole(s, b, false, ActionHostOps, []string{c.dn})
		if d.Allow != c.want {
			t.Errorf("host_ops on %s: allow=%v want %v (reason %s)", c.dn, d.Allow, c.want, d.Reason)
		}
		if !c.want && d.Reason != "out_of_scope" {
			t.Errorf("denial reason must be out_of_scope: %s", d.Reason)
		}
	}
}

// AC: AC-FR21-9, AC-FS-36
func TestWholeSelectionRejectedOutOfScope(t *testing.T) {
	s := subject()
	b := []Binding{adminBinding(s)}
	in := "cn=ws01,ou=org1,dc=second,dc=root,dc=local"
	out := "cn=ws03,ou=org3,dc=third,dc=root,dc=local"
	d := DecideRole(s, b, false, ActionHostOps, []string{in, out})
	if d.Allow || d.Reason != "out_of_scope" {
		t.Fatalf("selection with any out-of-scope host must be rejected wholly: %+v", d)
	}
}

// AC: AC-FR21-4
func TestDelegationRules(t *testing.T) {
	s := subject()
	basis := adminBinding(s)
	within := Binding{Role: RoleEditor, Subject: grp("second.root.local", "org1-editors"), Scope: Scope{DN: "ou=org1,dc=second,dc=root,dc=local"}}

	if d := DecideBindingChange(s, basis, "create", within, false); !d.Allow {
		t.Fatalf("create within own scope must be allowed: %+v", d)
	}
	wider := Binding{Role: RoleViewer, Subject: grp("root.local", "all-viewers"), Scope: Scope{DN: "dc=root,dc=local"}}
	if d := DecideBindingChange(s, basis, "create", wider, false); d.Allow || d.Reason != "out_of_scope" {
		t.Fatalf("wider scope must be out_of_scope: %+v", d)
	}
	system := Binding{Role: RoleAdmin, Subject: grp("root.local", "x"), Scope: Scope{System: true}}
	if d := DecideBindingChange(s, basis, "create", system, false); d.Allow || d.Reason != "out_of_scope" {
		t.Fatalf("system scope from scoped admin must be out_of_scope: %+v", d)
	}
	own := Binding{Role: RoleAdmin, Subject: s.User, Scope: secondDomainScope()}
	for _, op := range []string{"update", "delete"} {
		if d := DecideBindingChange(s, basis, op, own, false); d.Allow || d.Reason != "forbidden" {
			t.Fatalf("%s of own admin binding must be forbidden: %+v", op, d)
		}
	}
	ownGroup := Binding{Role: RoleAdmin, Subject: grp("corp.example.com", "software_programming"), Scope: secondDomainScope()}
	s2 := subject(grp("corp.example.com", "software_programming"))
	if d := DecideBindingChange(s2, basis, "delete", ownGroup, false); d.Allow {
		t.Fatal("binding granting actor Admin via group must not be deletable by actor")
	}
	if d := DecideBindingChange(s, basis, "update", within, true); d.Allow || d.Reason != "protected_principal" {
		t.Fatalf("protected admin must be untouchable: %+v", d)
	}
	// администратор всей системы может всё внутри системы
	rootBasis := Binding{Role: RoleAdmin, Subject: s.User, Scope: Scope{System: true}}
	if d := DecideBindingChange(s, rootBasis, "create", system, false); !d.Allow {
		t.Fatalf("system admin may create system-scope binding: %+v", d)
	}
	// не-Admin не управляет привязками
	editorBasis := Binding{Role: RoleEditor, Subject: s.User, Scope: secondDomainScope()}
	if d := DecideBindingChange(s, editorBasis, "create", within, false); d.Allow || d.Reason != "forbidden" {
		t.Fatalf("editor must not manage bindings: %+v", d)
	}
}

// AC: AC-FR21-5
func TestEffectiveRightsNoCache(t *testing.T) {
	b := []Binding{
		{Role: RoleViewer, Subject: grp("second.root.local", "org1-viewers"), Scope: Scope{DN: "ou=org1,dc=second,dc=root,dc=local"}},
		{Role: RoleEditor, Subject: grp("second.root.local", "org1-editors"), Scope: Scope{DN: "ou=org1,dc=second,dc=root,dc=local"}},
	}
	target := []string{"cn=ws01,ou=org1,dc=second,dc=root,dc=local"}
	withGroup := subject(grp("second.root.local", "org1-editors"))
	d1 := DecideRole(withGroup, b, false, ActionHostOps, target)
	if !d1.Allow || d1.Basis.Role != RoleEditor {
		t.Fatalf("one sufficient binding must authorize: %+v", d1)
	}
	without := subject()
	d2 := DecideRole(without, b, false, ActionHostOps, target)
	if d2.Allow {
		t.Fatal("membership change must re-decide (no cache)")
	}
}

// AC: AC-FR21-6, AC-FS-35
func TestFailClosedRole(t *testing.T) {
	s := subject()
	s.GroupsKnown = false
	d := DecideRole(s, []Binding{adminBinding(s)}, false, ActionHostOps, nil)
	if d.Allow || d.Reason != "directory_unavailable" {
		t.Fatalf("AD down must fail closed: %+v", d)
	}
	d2 := DecideBindingChange(s, adminBinding(s), "create", Binding{}, false)
	if d2.Allow || d2.Reason != "directory_unavailable" {
		t.Fatalf("binding change must fail closed: %+v", d2)
	}
}

func TestProtectedAdminFullAccess(t *testing.T) {
	s := subject() // без привязок
	d := DecideRole(s, nil, true, ActionManageBindings, []string{"dc=root,dc=local"})
	if !d.Allow {
		t.Fatalf("protected admin must have full access: %+v", d)
	}
	if d2 := DecideRole(s, nil, true, ActionEditSettings, nil); d2.Allow {
		t.Fatal("settings change is out-of-portal even for protected admin (OQ-32)")
	}
}
