package config

import (
	"fmt"
	"strings"
	"time"
)

// Validate — именованные cross-field правила (SQ-* из docs/12) и структурные
// инварианты. Вызывается после Load; офлайн, без обращения к внешним системам.
func (c *Config) Validate() []FieldError {
	var errs []FieldError
	add := func(key, format string, args ...any) {
		errs = append(errs, FieldError{Key: key, Msg: fmt.Sprintf(format, args...)})
	}

	// SQ-D6: хотя бы один механизм входа включён.
	spnego := c.Auth.SPNEGO.Enabled != nil && *c.Auth.SPNEGO.Enabled
	bind := c.Auth.LDAPBind.Enabled != nil && *c.Auth.LDAPBind.Enabled
	if !spnego && !bind {
		add("auth", "SQ-D6: at least one authentication mechanism must be enabled")
	}
	// SQ-D1→D2: параметры SPNEGO обязательны, если он включён.
	if spnego {
		if c.Auth.SPNEGO.SPN == "" {
			add("auth.spnego.spn", "required when auth.spnego.enabled=true (SQ-D2)")
		}
		if c.Auth.SPNEGO.Keytab == "" {
			add("auth.spnego.keytab", "required when auth.spnego.enabled=true (SQ-D2)")
		}
		if len(c.Auth.SPNEGO.Realms) == 0 {
			add("auth.spnego.realms", "required when auth.spnego.enabled=true (SQ-D2)")
		}
	}

	// SQ-A11: файл логов требует путь.
	if c.Log.Output == "file" && c.Log.Path == "" {
		add("log.path", "required when log.output=file (SQ-A11)")
	}
	// SQ-A12: включённые метрики требуют адрес.
	if c.Metrics.Enabled && c.Metrics.Listen == "" {
		add("metrics.listen", "required when metrics.enabled=true (SQ-A12)")
	}

	// Тенанты: минимум один (AC-FR15-2), имена уникальны, совпадающие области —
	// ошибка конфигурации, вложенность допустима (AC-FR15-3, AC-FS-33).
	if len(c.Tenants) == 0 {
		add("tenants", "at least one tenant is required (AC-FR15-2)")
	}
	names := map[string]bool{}
	scopes := map[string]string{}
	for i, t := range c.Tenants {
		key := fmt.Sprintf("tenants[%d]", i)
		if t.Name == "" {
			add(key+".name", "required (SQ-B1)")
		} else if names[t.Name] {
			add(key+".name", "duplicate tenant name %q (SQ-B1)", t.Name)
		}
		names[t.Name] = true
		norm := NormalizeScope(t.Scope.Type, t.Scope.Value)
		if norm == "" {
			add(key+".scope", "scope type/value not usable (SQ-B2/B3)")
		} else if other, dup := scopes[norm]; dup {
			add(key+".scope.value", "scope equals scope of tenant %q; equal scopes are a config error, nesting is allowed (AC-FR15-3)", other)
		}
		scopes[norm] = t.Name
		if t.LDAP.Bind.DN == "" {
			add(key+".ldap.bind.dn", "required (SQ-B7)")
		}
		if t.LDAP.Bind.Password == "" {
			add(key+".ldap.bind.password", "required (SQ-B7)")
		}
	}

	// SQ-C1: защищённый администратор задан полностью.
	if c.Access.BootstrapAdmin.Domain == "" || c.Access.BootstrapAdmin.SAM == "" {
		add("access.bootstrap_admin", "domain and sam are required (SQ-C1)")
	}

	// Подтверждения и принятие рисков.
	acks := []struct {
		key string
		ack Ack
	}{
		{"db.evidence_role", c.DB.EvidenceRole},
		{"host_binding.delegation_ack", c.HostBinding.DelegationAck},
		{"host_binding.windows_gpo_ack", c.HostBinding.WindowsGPOAck},
		{"ssh.windows.setup_ack", c.SSH.Windows.SetupAck},
		{"sources.preconfigured_ack", c.Sources.PreconfiguredAck},
		{"secrets.ack", c.Secrets.Ack},
	}
	for _, a := range acks {
		checkAck(a.key, a.ack, &errs)
	}
	checkRiskAck("risk_ack.host_binding", c.RiskAck.HostBinding, &errs)
	linuxAck := c.HostBinding.LinuxScriptAck
	if linuxAck.Accepted || linuxAck.By != "" || linuxAck.Note != "" {
		checkAck("host_binding.linux_script_ack", linuxAck, &errs)
	}

	// SQ-F2→F3/F4: хранилище закрытого ключа.
	switch c.SSH.Key.Store {
	case "file":
		if c.SSH.Key.Path == "" {
			add("ssh.key.path", "required when ssh.key.store=file (SQ-F3)")
		}
	case "vault":
		if c.SSH.Key.Vault.Addr == "" {
			add("ssh.key.vault.addr", "required when ssh.key.store=vault (SQ-F4)")
		}
		if c.SSH.Key.Vault.AuthMethod == "" {
			add("ssh.key.vault.auth_method", "required when ssh.key.store=vault (SQ-F4)")
		}
		if c.SSH.Key.Vault.SecretPath == "" {
			add("ssh.key.vault.secret_path", "required when ssh.key.store=vault (SQ-F4)")
		}
	}
	// SQ-F5: атрибут публичного ключа.
	if c.SSH.Pubkey.Distribution == "attribute" && c.SSH.Pubkey.Attribute == "" {
		add("ssh.pubkey.attribute", "required when ssh.pubkey.distribution=attribute (SQ-F5)")
	}
	// SQ-F7/F8→F9: ослабляющие политики требуют принятия риска.
	if c.SSH.HostKey.Initial == "auto" || c.SSH.HostKey.OnChange == "log_only" {
		if !c.RiskAck.HostKey.Accepted || c.RiskAck.HostKey.By == "" {
			add("risk_ack.host_key", "risk_ack accepted with author is required when ssh.host_key.initial=auto or on_change=log_only (SQ-F9)")
		}
	}
	// SQ-F10: ограниченный sudo требует подтверждения sudoers.
	if c.SSH.Linux.Sudo == "restricted" {
		checkAck("ssh.linux.sudoers_ack", c.SSH.Linux.SudoersAck, &errs)
	}

	// SQ-G6: процент отказов.
	if c.Jobs.FailPolicy.Mode == "max_fail_percentage" && (c.Jobs.FailPolicy.Percentage < 1 || c.Jobs.FailPolicy.Percentage > 100) {
		add("jobs.fail_policy.percentage", "must be 1..100 when mode=max_fail_percentage (SQ-G6)")
	}

	// SQ-I2→I3: параметры доставки файла.
	if c.Artifacts.Delivery == "host_download" {
		if c.Artifacts.Download.URL == "" {
			add("artifacts.download.url", "required when artifacts.delivery=host_download (SQ-I3)")
		}
		if c.Artifacts.Download.LinkTTL == "" {
			add("artifacts.download.link_ttl", "required when artifacts.delivery=host_download (SQ-I3)")
		}
	}

	// SQ-J1→J2: параметры email-канала.
	if contains(c.Notifications.Channels, "email") {
		smtp := c.Notifications.SMTP
		for _, f := range []struct{ key, val string }{
			{"notifications.smtp.host", smtp.Host},
			{"notifications.smtp.tls", smtp.TLS},
			{"notifications.smtp.user", smtp.User},
			{"notifications.smtp.password", smtp.Password},
			{"notifications.smtp.from", smtp.From},
		} {
			if f.val == "" {
				add(f.key, "required when notifications.channels contains email (SQ-J2)")
			}
		}
		if len(smtp.Recipients) == 0 {
			add("notifications.smtp.recipients", "required when notifications.channels contains email (SQ-J2)")
		}
		for i, r := range smtp.Recipients {
			if r.Scope == "" || len(r.Emails) == 0 {
				add(fmt.Sprintf("notifications.smtp.recipients[%d]", i), "scope and emails are required (SQ-J2)")
			}
		}
	}

	// SQ-K1: срок хранения — дни либо бессрочно, не оба и не neither.
	if c.Evidence.Retention.Days <= 0 && !c.Evidence.Retention.Indefinite {
		add("evidence.retention", "set days>0 or indefinite=true (SQ-K1)")
	}
	if c.Evidence.Retention.Days > 0 && c.Evidence.Retention.Indefinite {
		add("evidence.retention", "days and indefinite are mutually exclusive (SQ-K1)")
	}

	// SQ-L1→L2: каталог секретов.
	if c.Secrets.Store == "file" && c.Secrets.Path == "" {
		add("secrets.path", "required when secrets.store=file (SQ-L2)")
	}

	// Длительности.
	for _, d := range []struct{ key, val string }{
		{"session.ttl", c.Session.TTL},
		{"session.idle", c.Session.Idle},
		{"auth.rate_limit.window", c.Auth.RateLimit.Window},
		{"ssh.key.vault.token_ttl", c.SSH.Key.Vault.TokenTTL},
		{"artifacts.download.link_ttl", c.Artifacts.Download.LinkTTL},
	} {
		if d.val == "" {
			continue
		}
		if _, err := time.ParseDuration(d.val); err != nil {
			add(d.key, "invalid duration %q", d.val)
		}
	}
	return errs
}

func checkAck(key string, a Ack, errs *[]FieldError) {
	if !a.Accepted || a.By == "" {
		*errs = append(*errs, FieldError{Key: key, Msg: "confirmation requires accepted=true and by (author)"})
	}
}

func checkRiskAck(key string, a RiskAck, errs *[]FieldError) {
	if !a.Accepted || a.By == "" {
		*errs = append(*errs, FieldError{Key: key, Msg: "risk acceptance requires accepted=true and by (author)"})
	}
}

func NormalizeScope(scopeType, value string) string {
	switch scopeType {
	case "dn":
		return NormalizeDN(value)
	case "domain", "forest":
		parts := strings.Split(strings.ToLower(strings.TrimSpace(value)), ".")
		if len(parts) == 0 || parts[0] == "" {
			return ""
		}
		for i, p := range parts {
			parts[i] = "dc=" + p
		}
		return strings.Join(parts, ",")
	default:
		return ""
	}
}

func NormalizeDN(dn string) string {
	parts := strings.Split(dn, ",")
	var out []string
	for _, p := range parts {
		p = strings.ToLower(strings.TrimSpace(p))
		if p == "" {
			return ""
		}
		out = append(out, p)
	}
	return strings.Join(out, ",")
}
