package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/wernisag/ansible-cps/internal/config"
)

func defaultCell(p config.Param) string {
	switch {
	case p.HasDefault:
		if p.Default == "" {
			return "пусто"
		}
		return "`" + p.Default + "`"
	case p.Req == "cross":
		return "— (условно)"
	case p.Req == "optional":
		return "не требуется"
	default:
		return "—"
	}
}

func formatCell(p config.Param) string {
	return strings.ReplaceAll(p.Format, "|", " / ")
}

func keyTable(params []config.Param) string {
	var b strings.Builder
	b.WriteString("| ID | Вопрос | Формат / варианты | По умолчанию | Ключ | Кто |\n")
	b.WriteString("|---|---|---|---|---|---|\n")
	for _, p := range params {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | `%s` | %s |\n",
			p.SQ, p.Question, formatCell(p), defaultCell(p), p.Key, p.Who)
	}
	return b.String()
}

func byGroup(params []config.Param) map[byte][]config.Param {
	groups := map[byte][]config.Param{}
	for _, p := range params {
		groups[p.Group] = append(groups[p.Group], p)
	}
	for g := range groups {
		sort.SliceStable(groups[g], func(i, j int) bool {
			return sqNum(groups[g][i].SQ) < sqNum(groups[g][j].SQ)
		})
	}
	return groups
}

func sqNum(sq string) int {
	n := 0
	for _, c := range sq[4:] {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func genConfigDocs(root string) error {
	params := config.Registry()
	groups := byGroup(params)
	docPath := filepath.Join(root, "docs", "12-initial-setup.md")
	data, err := os.ReadFile(docPath)
	if err != nil {
		return err
	}
	doc := string(data)
	for g, ps := range groups {
		begin := fmt.Sprintf("<!-- BEGIN GENERATED: config-keys %c -->", g)
		end := "<!-- END GENERATED -->"
		start := strings.Index(doc, begin)
		if start < 0 {
			return fmt.Errorf("docs/12: marker %q not found", begin)
		}
		rest := doc[start+len(begin):]
		stop := strings.Index(rest, end)
		if stop < 0 {
			return fmt.Errorf("docs/12: end marker after %q not found", begin)
		}
		doc = doc[:start+len(begin)] + "\n" + keyTable(ps) + rest[stop:]
	}
	if err := os.WriteFile(docPath, []byte(doc), 0o644); err != nil {
		return err
	}
	var ref strings.Builder
	fmt.Fprintf(&ref, "# Справка по конфигурации\n\n<!-- %s -->\n\n", genHeader)
	ref.WriteString("Сгенерировано из `internal/config`. Владелец ключей и умолчаний — Go-тип; смысл и проверки — `12-initial-setup.md`.\n")
	var letters []byte
	for g := range groups {
		letters = append(letters, g)
	}
	sort.Slice(letters, func(i, j int) bool { return letters[i] < letters[j] })
	for _, g := range letters {
		fmt.Fprintf(&ref, "\n## Группа %c\n\n%s", g, keyTable(groups[g]))
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "config-reference.md"), []byte(ref.String()), 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "config.example.yaml"), []byte(exampleYAML(params)), 0o644)
}

type exNode struct {
	children map[string]*exNode
	order    []string
	param    *config.Param
	list     bool
}

func exampleYAML(params []config.Param) string {
	root := &exNode{children: map[string]*exNode{}}
	for i := range params {
		p := &params[i]
		cur := root
		segs := strings.Split(p.Key, ".")
		for j, seg := range segs {
			isList := strings.HasSuffix(seg, "[]")
			name := strings.TrimSuffix(seg, "[]")
			child, ok := cur.children[name]
			if !ok {
				child = &exNode{children: map[string]*exNode{}}
				cur.children[name] = child
				cur.order = append(cur.order, name)
			}
			if isList {
				child.list = true
			}
			if j == len(segs)-1 {
				child.param = p
			}
			cur = child
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n", genHeader)
	b.WriteString("# Пример конфигурации ansible-cps: заполните обязательные параметры (помечены «обязательный»).\n")
	renderExample(&b, root, 0, false)
	return b.String()
}

func renderExample(b *strings.Builder, n *exNode, indent int, listItem bool) {
	pad := strings.Repeat("  ", indent)
	for i, name := range n.order {
		child := n.children[name]
		keyPad, commentPad := pad, pad
		if listItem {
			commentPad = pad + "  "
			keyPad = commentPad
			if i == 0 {
				keyPad = pad + "- "
			}
		}
		if child.param != nil && len(child.children) == 0 {
			p := child.param
			req := "обязательный"
			switch {
			case p.HasDefault:
				req = "по умолчанию: " + defaultCell(*p)
			case p.Req == "cross":
				req = "обязательный условно"
			case p.Req == "optional":
				req = "необязательный"
			}
			fmt.Fprintf(b, "%s# %s: %s (%s)\n", commentPad, p.SQ, p.Question, req)
			fmt.Fprintf(b, "%s%s: %s\n", keyPad, name, exampleValue(*p))
			continue
		}
		fmt.Fprintf(b, "%s%s:\n", keyPad, name)
		renderExample(b, child, indent+1, child.list)
	}
}

func exampleValue(p config.Param) string {
	if p.HasDefault {
		return yamlScalar(p.Default, p.Format)
	}
	switch {
	case strings.Contains(p.Format, "подтверждение"), p.Format == "risk_ack":
		return `{ accepted: false, by: "" }`
	case strings.Contains(p.Format, "sAMAccountName"):
		return `{ domain: "", sam: "" }`
	case strings.HasPrefix(p.Format, "список"):
		return "[]"
	case p.Format == "bool":
		return "false"
	case p.Format == "число" || p.Format == "секунды" || p.Format == "ГБ" || p.Format == "дни":
		return "0"
	default:
		return `""`
	}
}

func yamlScalar(def, format string) string {
	switch {
	case strings.HasPrefix(format, "список"):
		if def == "" {
			return "[]"
		}
		return "[" + def + "]"
	case format == "bool":
		return def
	case format == "число" || format == "секунды" || format == "ГБ" || format == "дни":
		return def
	default:
		if def == "" {
			return `""`
		}
		return strconv.Quote(def)
	}
}
