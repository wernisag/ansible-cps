package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	yaml "go.yaml.in/yaml/v3"

	"github.com/wernisag/ansible-cps/cmd/cpscli"
	"github.com/wernisag/ansible-cps/internal/catalog"
	"github.com/wernisag/ansible-cps/internal/config"
	"github.com/wernisag/ansible-cps/internal/directory"
)

// check-catalog: валидация фикстур по схемам + ссылочная целостность набора;
// с --config — существование групп grants в AD (AC-FR02-4). Без --config
// проверка групп честно не выполняется (офлайн-режим make verify).
func checkCatalog(args []string) error {
	fl := flag.NewFlagSet("check-catalog", flag.ContinueOnError)
	root := fl.String("root", ".", "repository root")
	dir := fl.String("dir", "testdata/catalog", "fixtures directory with <kind>/*.yaml")
	cfgPath := fl.String("config", "", "configuration YAML for AD group existence check")
	if err := fl.Parse(args); err != nil {
		return err
	}
	var problems []string
	set := catalog.Set{}
	for _, kind := range catalog.Kinds() {
		schemaPath := filepath.Join(*root, "api", "schemas", kind+".gen.json")
		schemaJSON, err := os.ReadFile(schemaPath)
		if err != nil {
			return err
		}
		sch, err := catalog.Compile(schemaJSON)
		if err != nil {
			return fmt.Errorf("%s: %w", schemaPath, err)
		}
		entries, err := os.ReadDir(filepath.Join(*root, *dir, kind))
		if err != nil {
			return err
		}
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".yaml") {
				continue
			}
			rel := filepath.Join(*dir, kind, e.Name())
			data, err := os.ReadFile(filepath.Join(*root, rel))
			if err != nil {
				return err
			}
			if err := catalog.ValidateData(sch, data); err != nil {
				problems = append(problems, fmt.Sprintf("%s: %v", rel, err))
				continue
			}
			if err := decodeInto(kind, data, &set); err != nil {
				problems = append(problems, fmt.Sprintf("%s: decode: %v", rel, err))
			}
		}
	}
	for _, p := range catalog.ValidateSet(set) {
		problems = append(problems, p.String())
	}
	if len(problems) > 0 {
		return fmt.Errorf("check-catalog failed:\n  %s", strings.Join(problems, "\n  "))
	}
	if *cfgPath == "" {
		fmt.Println("check-catalog: fixtures valid (schema + refs); group existence not checked (no --config)")
		return nil
	}
	return checkCatalogGroups(*cfgPath, set)
}

func decodeInto(kind string, data []byte, set *catalog.Set) error {
	var v any
	if err := yaml.Unmarshal(data, &v); err != nil {
		return err
	}
	j, err := json.Marshal(v)
	if err != nil {
		return err
	}
	switch kind {
	case "software":
		var sw catalog.Software
		if err := json.Unmarshal(j, &sw); err != nil {
			return err
		}
		set.Software = append(set.Software, sw)
	case "category":
		var c catalog.Category
		if err := json.Unmarshal(j, &c); err != nil {
			return err
		}
		set.Categories = append(set.Categories, c)
	case "grant":
		var g catalog.Grant
		if err := json.Unmarshal(j, &g); err != nil {
			return err
		}
		set.Grants = append(set.Grants, g)
	}
	return nil
}

func checkCatalogGroups(cfgPath string, set catalog.Set) error {
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return err
	}
	cfg, errs := config.Load(data)
	if len(errs) > 0 {
		return fmt.Errorf("config invalid: %v", errs)
	}
	var params []directory.TenantParams
	for _, t := range cfg.Tenants {
		p, err := cpscli.TenantParams(t)
		if err != nil {
			return fmt.Errorf("tenant %s: %w", t.Name, err)
		}
		params = append(params, p)
	}
	ctx := context.Background()
	d := directory.LDAPDialer{}
	var resolveErrs []error
	resolve := func(domain, sam string) catalog.GroupStatus {
		ok, err := directory.PrincipalExists(ctx, d, params, directory.PrincipalRef{Type: "group", Domain: domain, SAM: sam})
		if err != nil {
			resolveErrs = append(resolveErrs, fmt.Errorf("group %s/%s: %w", domain, sam, err))
			return catalog.GroupUnknown
		}
		if ok {
			return catalog.GroupExists
		}
		return catalog.GroupNotFound
	}
	warnings := catalog.CheckGroups(set, resolve)
	unknown := false
	for _, w := range warnings {
		status := "group_not_found"
		if w.Status == catalog.GroupUnknown {
			status = "unknown"
			unknown = true
		}
		fmt.Printf("check-catalog: %s grant %s group %s/%s\n", status, w.GrantID, w.Domain, w.SAM)
	}
	if unknown {
		return fmt.Errorf("check-catalog: group existence unknown (AD unavailable): %v", resolveErrs)
	}
	fmt.Println("check-catalog: fixtures valid; group existence checked")
	return nil
}
