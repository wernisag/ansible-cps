package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/wernisag/ansible-cps/internal/config"
)

var (
	reSQID      = regexp.MustCompile(`SQ-[A-Z]\d+`)
	reGenBlock  = regexp.MustCompile(`(?s)<!-- BEGIN GENERATED: config-keys ([A-Z]) -->\n(.*?)<!-- END GENERATED -->`)
)

// verify-config: док 12 и тип internal/config говорят одну правду (принцип 2):
// строки сгенерированных таблиц совпадают с реестром; каждый SQ-id из дока
// существует в реестре, в фиксированных решениях или в группе M.
func verifyConfig(args []string) error {
	fl := flag.NewFlagSet("verify-config", flag.ContinueOnError)
	root := fl.String("root", ".", "repository root")
	if err := fl.Parse(args); err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(*root, "docs", "12-initial-setup.md"))
	if err != nil {
		return err
	}
	doc := string(data)
	params := config.Registry()
	byKey := map[string]config.Param{}
	sqSet := map[string]bool{}
	for _, p := range params {
		byKey[p.SQ+"/"+p.Key] = p
		sqSet[p.SQ] = true
	}
	var problems []string
	seen := map[string]bool{}
	for _, block := range reGenBlock.FindAllStringSubmatch(doc, -1) {
		group := block[1][0]
		for _, line := range strings.Split(block[2], "\n") {
			if !strings.HasPrefix(line, "| SQ-") {
				continue
			}
			cells := strings.Split(line, "|")
			if len(cells) != 8 {
				problems = append(problems, fmt.Sprintf("group %c: malformed table row: %s", group, line))
				continue
			}
			sq := strings.TrimSpace(cells[1])
			key := strings.Trim(strings.TrimSpace(cells[5]), "`")
			id := sq + "/" + key
			if seen[id] {
				problems = append(problems, fmt.Sprintf("group %c: duplicate row %s", group, id))
			}
			seen[id] = true
			p, ok := byKey[id]
			if !ok {
				problems = append(problems, fmt.Sprintf("group %c: %s not in config registry", group, id))
				continue
			}
			if p.Group != group {
				problems = append(problems, fmt.Sprintf("%s: wrong group %c in doc", id, group))
			}
			want := []string{p.Question, formatCell(p), defaultCell(p), p.Who}
			got := []string{strings.TrimSpace(cells[2]), strings.TrimSpace(cells[3]), strings.TrimSpace(cells[4]), strings.TrimSpace(cells[6])}
			for i := range want {
				if got[i] != want[i] {
					problems = append(problems, fmt.Sprintf("%s: column %d drift: doc %q, type %q", id, i+2, got[i], want[i]))
				}
			}
		}
	}
	for _, p := range params {
		if !seen[p.SQ+"/"+p.Key] {
			problems = append(problems, fmt.Sprintf("%s/%s: in config registry but missing from docs/12 generated tables", p.SQ, p.Key))
		}
	}
	fixed := map[string]bool{}
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(line, "| SQ-") {
			cells := strings.Split(line, "|")
			if len(cells) >= 3 {
				sq := strings.TrimSpace(cells[1])
				if !sqSet[sq] {
					fixed[sq] = true
				}
			}
		}
	}
	unknown := map[string]bool{}
	for _, m := range reSQID.FindAllString(doc, -1) {
		if sqSet[m] || fixed[m] || strings.HasPrefix(m, "SQ-M") {
			continue
		}
		unknown[m] = true
	}
	for m := range unknown {
		problems = append(problems, fmt.Sprintf("%s: mentioned in docs/12 but not a config parameter, fixed decision or setup check", m))
	}
	if len(problems) > 0 {
		return fmt.Errorf("verify-config failed:\n  %s", strings.Join(problems, "\n  "))
	}
	fmt.Println("verify-config: docs/12 and internal/config agree")
	return nil
}
