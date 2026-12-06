package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wernisag/ansible-cps/internal/authz"
)

const (
	matrixBegin = "<!-- BEGIN GENERATED: role-matrix -->"
	matrixEnd   = "<!-- END GENERATED -->"
)

func renderMatrix() string {
	var b strings.Builder
	b.WriteString("| Действие | Пользователь | Viewer | Editor | Admin |\n")
	b.WriteString("|---|---|---|---|---|\n")
	for _, row := range authz.Matrix {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n",
			row.Label,
			row.Perms[authz.RoleNone].Cell(),
			row.Perms[authz.RoleViewer].Cell(),
			row.Perms[authz.RoleEditor].Cell(),
			row.Perms[authz.RoleAdmin].Cell())
	}
	return b.String()
}

// genRoleMatrix: таблица прав docs/01 §2 генерируется из authz.Matrix
// (владелец — Go-таблица, docs/02 «Владельцы истин»).
func genRoleMatrix(root string) error {
	path := filepath.Join(root, "docs", "01-requirements.md")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	doc := string(data)
	start := strings.Index(doc, matrixBegin)
	if start < 0 {
		return fmt.Errorf("docs/01: marker %q not found", matrixBegin)
	}
	rest := doc[start+len(matrixBegin):]
	stop := strings.Index(rest, matrixEnd)
	if stop < 0 {
		return fmt.Errorf("docs/01: end marker after role-matrix not found")
	}
	doc = doc[:start+len(matrixBegin)] + "\n" + renderMatrix() + rest[stop:]
	return os.WriteFile(path, []byte(doc), 0o644)
}
