package main

import (
	"flag"
	"fmt"
	"strings"
)

type checkResult struct {
	ID     string
	Status string // passed | failed | unknown | not_checked
	Reason string
}

// Внешние проверки группы M docs/12: каркас M0 честно помечает их not_checked
// с этапом реализации; автоматизация — соответствующие этапы (AC-FR18-2, M8).
var externalChecks = []struct {
	ID    string
	Stage string
	What  string
}{
	{"SQ-M3", "M2", "PostgreSQL, миграции, права ролей"},
	{"SQ-M4", "M1", "LDAP по тенантам"},
	{"SQ-M5", "M1", "вложенные группы"},
	{"SQ-M6", "M1", "учётные записи и группы в AD"},
	{"SQ-M7", "M1", "атрибут хоста пользователя"},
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
	if err := fl.Parse(args); err != nil {
		return err
	}
	if *path == "" {
		return fmt.Errorf("--config is required")
	}
	_, cfgErr := loadConfig(*path)
	results := offlineChecks(cfgErr)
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
