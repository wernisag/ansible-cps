package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/wernisag/ansible-cps/cmd/cpscli"
	"github.com/wernisag/ansible-cps/internal/config"
	"github.com/wernisag/ansible-cps/internal/directory"
)

type checkResult struct {
	ID     string
	Status string // passed | failed | unknown | not_checked
	Reason string
}

// Внешние проверки группы M docs/12, автоматизация которых arrives later.
var externalChecks = []struct {
	ID    string
	Stage string
	What  string
}{
	{"SQ-M3", "M2", "PostgreSQL, миграции, права ролей"},
	{"SQ-M8", "M4", "Kerberos/keytab/SPN"},
	{"SQ-M9", "M3", "ключ SSH"},
	{"SQ-M10", "M3", "пробное SSH-подключение"},
	{"SQ-M12", "M3", "версии ansible/коллекций"},
	{"SQ-M13", "M7", "winget/choco на тестовом хосте"},
	{"SQ-M14", "M3", "хранилище файлов"},
	{"SQ-M15", "M3", "host_download"},
	{"SQ-M16", "M3", "доступность репозиториев из портала"},
	{"SQ-M17", "M2", "каталог в БД, group_not_found"},
	{"SQ-M18", "M3", "Vault"},
	{"SQ-M19", "M6", "каналы уведомлений"},
	{"SQ-M20", "M2", "риски в evidence"},
	{"SQ-M21", "M2", "области привязок ролей, защищённый администратор"},
}

func setupCheck(args []string) error {
	fl := flag.NewFlagSet("setup-check", flag.ContinueOnError)
	path := fl.String("config", "", "path to configuration YAML")
	testUser := fl.String("test-user", "", "DN пробного пользователя для SQ-M5/M7")
	testGroup := fl.String("test-group", "", "ожидаемая группа пробного пользователя: домен/sAMAccountName (SQ-M5)")
	if err := fl.Parse(args); err != nil {
		return err
	}
	if *path == "" {
		return fmt.Errorf("--config is required")
	}
	cfg, cfgErr := loadConfig(*path)
	results := offlineChecks(cfgErr)
	if cfgErr == nil {
		results = append(results, directoryChecks(cfg, directory.LDAPDialer{}, *testUser, *testGroup)...)
	} else {
		for _, id := range []string{"SQ-M4", "SQ-M5", "SQ-M6", "SQ-M7"} {
			results = append(results, checkResult{ID: id, Status: "unknown", Reason: "configuration invalid; see SQ-M1"})
		}
	}
	for _, c := range externalChecks {
		results = append(results, checkResult{
			ID: c.ID, Status: "not_checked",
			Reason: fmt.Sprintf("%s: automation arrives at %s", c.What, c.Stage),
		})
	}
	var bad []string
	for _, r := range results {
		fmt.Printf("%s\t%s\t%s\n", r.ID, r.Status, r.Reason)
		if r.Status == "failed" || r.Status == "unknown" {
			bad = append(bad, r.ID)
		}
	}
	if len(bad) > 0 {
		return fmt.Errorf("setup-check not green: %s", strings.Join(bad, ", "))
	}
	fmt.Println("setup-check: no failed/unknown; not_checked items listed above")
	return nil
}

func offlineChecks(cfgErr error) []checkResult {
	status, reason := "passed", ""
	if cfgErr != nil {
		status, reason = "failed", cfgErr.Error()
	}
	return []checkResult{
		{ID: "SQ-M1", Status: status, Reason: reason},
		{ID: "SQ-M2", Status: status, Reason: reason},
		{ID: "SQ-M11", Status: status, Reason: reason},
	}
}

func classifyDirErr(err error) (string, string) {
	if errors.Is(err, directory.ErrBindFailed) {
		return "failed", err.Error()
	}
	return "unknown", "directory_unavailable: " + err.Error()
}

// directoryChecks — SQ-M4/M5/M6/M7 (группа B docs/12) через directory.
func directoryChecks(cfg *config.Config, d directory.Dialer, testUser, testGroup string) []checkResult {
	ctx := context.Background()
	var out []checkResult

	// SQ-M4: соединение по TLS, bind, чтение компьютеров/пользователей/групп по тенантам.
	m4 := checkResult{ID: "SQ-M4", Status: "passed"}
	var problems []string
	resolved, vaultSkips := 0, 0
	for _, t := range cfg.Tenants {
		params, err := cpscli.TenantParams(t)
		if err != nil {
			if errors.Is(err, cpscli.ErrVaultNotImplemented) {
				vaultSkips++
				problems = append(problems, t.Name+": vault secret not resolvable until M3 (not_checked)")
				continue
			}
			m4.Status = "failed"
			problems = append(problems, t.Name+": "+err.Error())
			continue
		}
		resolved++
		conn, err := d.Dial(ctx, params)
		if err != nil {
			st, reason := classifyDirErr(err)
			if st == "unknown" && m4.Status != "failed" {
				m4.Status = "unknown"
			} else if st == "failed" {
				m4.Status = "failed"
			}
			problems = append(problems, t.Name+": "+reason)
			continue
		}
		for _, base := range []string{params.ComputersBase, params.UsersBase, params.GroupsBase} {
			if _, err := conn.Search(base, "(objectClass=*)", []string{"dn"}); err != nil {
				m4.Status = "failed"
				problems = append(problems, t.Name+": read "+base+": "+err.Error())
			}
		}
		conn.Close()
	}
	if resolved == 0 && vaultSkips > 0 && m4.Status == "passed" {
		m4.Status = "not_checked"
	}
	m4.Reason = strings.Join(problems, "; ")
	out = append(out, m4)

	// SQ-M5: вложенные группы разворачиваются выбранным способом на пробном пользователе.
	out = append(out, nestingCheck(ctx, cfg, d, testUser, testGroup))
	// SQ-M6: защищённый администратор найден в AD.
	out = append(out, bootstrapAdminCheck(ctx, cfg, d))
	// SQ-M7: атрибут хоста читается на пробном пользователе.
	out = append(out, attributeCheck(ctx, cfg, d, testUser))
	return out
}

func probeTenant(cfg *config.Config, testUser string) (directory.TenantParams, error) {
	name, ok := directory.Attribute(testUser, cpscli.TenantScopes(cfg))
	if !ok {
		return directory.TenantParams{}, fmt.Errorf("test user %q is outside all tenant scopes", testUser)
	}
	t, _ := cpscli.TenantByName(cfg, name)
	return cpscli.TenantParams(t)
}

func nestingCheck(ctx context.Context, cfg *config.Config, d directory.Dialer, testUser, testGroup string) checkResult {
	r := checkResult{ID: "SQ-M5"}
	if testUser == "" || testGroup == "" {
		r.Status, r.Reason = "not_checked", "--test-user and --test-group not provided"
		return r
	}
	parts := strings.SplitN(testGroup, "/", 2)
	if len(parts) != 2 {
		r.Status, r.Reason = "failed", "--test-group must be domain/sAMAccountName"
		return r
	}
	params, err := probeTenant(cfg, testUser)
	if err != nil {
		r.Status, r.Reason = "failed", err.Error()
		return r
	}
	groups, err := directory.GroupsOfUser(ctx, d, params, testUser)
	if err != nil {
		r.Status, r.Reason = classifyDirErr(err)
		return r
	}
	for _, g := range groups {
		if strings.EqualFold(g.Domain, parts[0]) && strings.EqualFold(g.SAM, parts[1]) {
			r.Status = "passed"
			return r
		}
	}
	r.Status, r.Reason = "failed", fmt.Sprintf("expected group %s not in expanded membership (%d groups)", testGroup, len(groups))
	return r
}

func bootstrapAdminCheck(ctx context.Context, cfg *config.Config, d directory.Dialer) checkResult {
	r := checkResult{ID: "SQ-M6"}
	var params []directory.TenantParams
	for _, t := range cfg.Tenants {
		p, err := cpscli.TenantParams(t)
		if err != nil {
			if errors.Is(err, cpscli.ErrVaultNotImplemented) {
				continue
			}
			r.Status, r.Reason = "failed", err.Error()
			return r
		}
		params = append(params, p)
	}
	admin := directory.PrincipalRef{Type: "user", Domain: cfg.Access.BootstrapAdmin.Domain, SAM: cfg.Access.BootstrapAdmin.SAM}
	ok, err := directory.PrincipalExists(ctx, d, params, admin)
	if err != nil {
		r.Status, r.Reason = classifyDirErr(err)
		return r
	}
	if !ok {
		r.Status, r.Reason = "failed", "bootstrap admin account not found in AD"
		return r
	}
	r.Status = "passed"
	r.Reason = "bootstrap admin found; bindings/grants principals check arrives with storage (M2)"
	return r
}

func attributeCheck(ctx context.Context, cfg *config.Config, d directory.Dialer, testUser string) checkResult {
	r := checkResult{ID: "SQ-M7"}
	if testUser == "" {
		r.Status, r.Reason = "not_checked", "--test-user not provided"
		return r
	}
	params, err := probeTenant(cfg, testUser)
	if err != nil {
		r.Status, r.Reason = "failed", err.Error()
		return r
	}
	_, err = directory.ReadUserAttribute(ctx, d, params, testUser, cfg.HostBinding.Attribute)
	if err != nil {
		if errors.Is(err, directory.ErrNotFound) {
			r.Status, r.Reason = "failed", "test user not found"
			return r
		}
		r.Status, r.Reason = classifyDirErr(err)
		return r
	}
	r.Status = "passed"
	r.Reason = "attribute readable on probe user; GPO/script/delegation remain not_checked (SQ-E2…E4)"
	return r
}
