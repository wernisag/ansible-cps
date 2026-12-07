package evidence

import "fmt"

// EventType — закрытый каталог типов событий (docs/05 §3, владелец — Go-тип).
type EventType string

const (
	SessionCreated          EventType = "session.created"
	SessionDenied           EventType = "session.denied"
	RequestSubmitted        EventType = "request.submitted"
	IdentityGroupsSnapshot  EventType = "identity.groups_snapshot"
	AuthzDecision           EventType = "authz.decision"
	PlanBuilt               EventType = "plan.built"
	GenInventory            EventType = "gen.inventory"
	GenRole                 EventType = "gen.role"
	ExecEnv                 EventType = "exec.env"
	JobStateChanged         EventType = "job.state_changed"
	HostStateChanged        EventType = "host.state_changed"
	AnsibleEvent            EventType = "ansible.event"
	VerifyResult            EventType = "verify.result"
	SecretFilterHit         EventType = "secret.filter_hit"
	WorkdirRemoved          EventType = "workdir.removed"
	HostBinding             EventType = "host.binding"
	HostsListed             EventType = "hosts.listed"
	HostBlocked             EventType = "host.blocked"
	HostUnblocked           EventType = "host.unblocked"
	CatalogChecked          EventType = "catalog.checked"
	ArtifactUploaded        EventType = "artifact.uploaded"
	ArtifactRemoved         EventType = "artifact.removed"
	ArtifactQuarantined     EventType = "artifact.quarantined"
	ArtifactReleased        EventType = "artifact.released"
	JobViewedByAdmin        EventType = "job.viewed_by_admin"
	HostKeyTrusted          EventType = "host.key_trusted"
	HostKeyChanged          EventType = "host.key_changed"
	JobRetryRequested       EventType = "job.retry_requested"
	SetupApplied            EventType = "setup.applied"
	SetupRiskAccepted       EventType = "setup.risk_accepted"
	CatalogChanged          EventType = "catalog.changed"
	RBACBindingChanged      EventType = "rbac.binding_changed"
	RBACDenied              EventType = "rbac.denied"
	RBACBootstrapAdminCreated EventType = "rbac.bootstrap_admin_created"
	JobCancelRequested      EventType = "job.cancel_requested"
)

// EventTypeDef — метаданные для генерации таблицы docs/05 §3.
type EventTypeDef struct {
	Type    EventType
	When    string
	KeyData string
}

var eventCatalog = []EventTypeDef{
	{SessionCreated, "вход", "SID, причина отказа"},
	{SessionDenied, "вход", "SID, причина отказа"},
	{RequestSubmitted, "запрос субъекта", "записи каталога, цели, хэш каталога"},
	{IdentityGroupsSnapshot, "чтение групп", "SID, группы, время чтения, источник"},
	{AuthzDecision, "решение", "Allow/Deny, правило, входные данные; для Allow — основание: группа → grant → категория/приложение"},
	{PlanBuilt, "план готов", "элементы плана, явные отказы (skipped_unsupported)"},
	{GenInventory, "генерация", "содержимое без секретов, SHA-256, версия генератора"},
	{GenRole, "генерация", "содержимое без секретов, SHA-256, версия генератора"},
	{ExecEnv, "перед запуском", "версии ansible-core и коллекций, forks, fingerprint ключа"},
	{JobStateChanged, "смена состояния", "from, to, причина"},
	{HostStateChanged, "смена состояния хоста", "from, to, reason"},
	{AnsibleEvent, "событие ansible", "задача, хост, результат (отфильтрованный)"},
	{VerifyResult, "проверка пакета", "метод, результат verified|unverified|contradicted, причина"},
	{SecretFilterHit, "сработал фильтр", "факт, не содержимое"},
	{WorkdirRemoved, "очистка", "результат"},
	{HostBinding, "чтение атрибута хоста пользователя", "атрибут, значение, время, пометка «заявлено клиентом»"},
	{HostsListed, "LDAP-список компьютеров", "тенанты, время, количество"},
	{HostBlocked, "блокировка/снятие", "причина, событие-источник; кто, комментарий"},
	{HostUnblocked, "блокировка/снятие", "причина, событие-источник; кто, комментарий"},
	{CatalogChecked, "проверка групп каталога", "хэш записей, предупреждения group_not_found"},
	{ArtifactUploaded, "хранилище", "id, SHA-256, размер, кто"},
	{ArtifactRemoved, "хранилище", "id, SHA-256, размер, кто"},
	{ArtifactQuarantined, "карантин файла (поток artifact:<id>, A-04=c)", "причина, событие-источник, хост; кто, комментарий/новая версия"},
	{ArtifactReleased, "карантин файла (поток artifact:<id>, A-04=c)", "причина, событие-источник, хост; кто, комментарий/новая версия"},
	{JobViewedByAdmin, "просмотр чужого job", "кто, чей"},
	{HostKeyTrusted, "доверие/изменение ключа", "отпечаток, by, применённая политика, действие"},
	{HostKeyChanged, "доверие/изменение ключа", "отпечаток, by, применённая политика, действие"},
	{JobRetryRequested, "повтор установки", "исходный job, хосты, кто"},
	{SetupApplied, "первичная настройка", "хэш конфигурации, версия; какой риск принят, кем (поток system)"},
	{SetupRiskAccepted, "первичная настройка", "хэш конфигурации, версия; какой риск принят, кем (поток system)"},
	{CatalogChanged, "создание/изменение/удаление приложения, категории или доступа (поток catalog:<вид>/<id>)", "вид, кто, полное содержимое записи, версия, хэши до/после, признак удаления"},
	{RBACBindingChanged, "изменение привязки роли (поток rbac:<id>)", "кто, роль, субъект, область, до/после"},
	{RBACDenied, "действие без права или вне области", "кто, действие, роль, причина forbidden | out_of_scope"},
	{RBACBootstrapAdminCreated, "первая инсталляция (поток system)", "учётная запись, SID, кто выполнил"},
	{JobCancelRequested, "отмена", "кто"},
}

func EventCatalog() []EventTypeDef { return eventCatalog }

func (t EventType) Valid() bool {
	for _, d := range eventCatalog {
		if d.Type == t {
			return true
		}
	}
	return false
}

func ParseEventType(s string) (EventType, error) {
	t := EventType(s)
	if !t.Valid() {
		return "", fmt.Errorf("unknown evidence event type %q", s)
	}
	return t, nil
}

// decisionTypes требуют обязательных Checked/NotChecked (docs/05 §2).
func (t EventType) RequiresChecked() bool {
	switch t {
	case AuthzDecision, VerifyResult, CatalogChecked, SetupApplied, SetupRiskAccepted:
		return true
	default:
		return false
	}
}
