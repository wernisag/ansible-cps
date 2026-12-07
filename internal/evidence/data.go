package evidence

import "encoding/json"

// Payload-типы событий M2. Поля — примитивы/строки: evidence не импортирует
// доменные модули; валидацию значений (статусы/причины) делают владельцы при fold.

type JobStateData struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Reason string `json:"reason,omitempty"`
}

type HostStateData struct {
	FQDN   string `json:"fqdn"`
	From   string `json:"from"`
	To     string `json:"to"`
	Reason string `json:"reason,omitempty"`
}

type VerifyResultData struct {
	FQDN   string `json:"fqdn"`
	Method string `json:"method"`
	Result string `json:"result"` // verified | unverified | contradicted
	Reason string `json:"reason,omitempty"`
}

type CatalogChangedData struct {
	Kind       string          `json:"kind"` // software | category | grant
	ID         string          `json:"id"`
	Content    json.RawMessage `json:"content"`
	Version    int64           `json:"version"`
	HashBefore string          `json:"hash_before"`
	HashAfter  string          `json:"hash_after"`
	Deleted    bool            `json:"deleted"`
}

type RBACBindingData struct {
	Role    string          `json:"role"`
	Subject json.RawMessage `json:"subject"`
	Scope   json.RawMessage `json:"scope"`
}

type RBACBindingChangedData struct {
	Op     string           `json:"op"` // create | update | delete
	Before *RBACBindingData `json:"before,omitempty"`
	After  *RBACBindingData `json:"after,omitempty"`
}

type RBACDeniedData struct {
	Action string `json:"action"`
	Role   string `json:"role,omitempty"`
	Reason string `json:"reason"` // forbidden | out_of_scope
}

type BootstrapAdminData struct {
	Domain string `json:"domain"`
	SAM    string `json:"sam"`
	SID    string `json:"sid,omitempty"`
}

type HostBlockData struct {
	FQDN        string `json:"fqdn"`
	Reason      string `json:"reason"`
	SourceEvent string `json:"source_event,omitempty"`
	Comment     string `json:"comment,omitempty"`
}

type HostKeyData struct {
	FQDN        string `json:"fqdn"`
	Fingerprint string `json:"fingerprint"`
	By          string `json:"by,omitempty"`     // auto | admin
	Policy      string `json:"policy,omitempty"` // block | log_only
	Action      string `json:"action,omitempty"`
}

type JobCancelData struct {
	JobID string `json:"job_id"`
}
