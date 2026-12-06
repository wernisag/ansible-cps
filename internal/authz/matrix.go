package authz

// Matrix — владелец матрицы прав ролей (docs/01 §2 генерируется отсюда,
// docs/02 «Владельцы истин»). Ровно 9 строк; изменение — через этот тип
// и все проекции (принцип 2).

type Perm int

const (
	PermNone        Perm = iota // нет права
	PermSelf                    // свои объекты (self-service, своя история)
	PermAny                     // право без ограничения области
	PermInScope                 // только объекты в области привязки
	PermOutOfPortal             // только вне портала (файл и CLI); в портале отказ
)

type Action string

const (
	ActionSelfInstall    Action = "self_install"
	ActionOwnHistory     Action = "own_history"
	ActionViewCatalog    Action = "view_catalog"
	ActionViewHosts      Action = "view_hosts"
	ActionViewSettings   Action = "view_settings"
	ActionEditCatalog    Action = "edit_catalog"
	ActionHostOps        Action = "host_ops"
	ActionManageBindings Action = "manage_bindings"
	ActionEditSettings   Action = "edit_settings"
)

type MatrixRow struct {
	Action Action
	Label  string
	Perms  map[Role]Perm
}

func row(a Action, label string, user, viewer, editor, admin Perm) MatrixRow {
	return MatrixRow{Action: a, Label: label, Perms: map[Role]Perm{
		RoleNone: user, RoleViewer: viewer, RoleEditor: editor, RoleAdmin: admin,
	}}
}

var Matrix = []MatrixRow{
	row(ActionSelfInstall, "Видеть доступные по группам приложения и ставить на свой хост (FR-03, FR-04)", PermSelf, PermSelf, PermSelf, PermSelf),
	row(ActionOwnHistory, "Видеть свою историю job", PermSelf, PermSelf, PermSelf, PermSelf),
	row(ActionViewCatalog, "Просмотр каталога целиком (приложения, категории, grants, файлы) (A-12)", PermNone, PermAny, PermAny, PermAny),
	row(ActionViewHosts, "Просмотр хостов, job, уведомлений", PermNone, PermInScope, PermInScope, PermInScope),
	row(ActionViewSettings, "Просмотр системных настроек (A-16)", PermNone, PermNone, PermAny, PermAny),
	row(ActionEditCatalog, "Изменение каталога и файлов хранилища (FR-19) — независимо от области", PermNone, PermNone, PermAny, PermAny),
	row(ActionHostOps, "Операции над хостами и job: массовая установка (сценарий 2), повтор, отмена, снятие блокировок, принятие ключей хостов", PermNone, PermNone, PermInScope, PermInScope),
	row(ActionManageBindings, "Управление привязками ролей (FR-21, AC-FR21-4)", PermNone, PermNone, PermNone, PermInScope),
	row(ActionEditSettings, "Изменение настроек системы", PermNone, PermNone, PermNone, PermOutOfPortal),
}

func MatrixLookup(a Action) (MatrixRow, bool) {
	for _, r := range Matrix {
		if r.Action == a {
			return r, true
		}
	}
	return MatrixRow{}, false
}

func (p Perm) Cell() string {
	switch p {
	case PermNone:
		return "—"
	case PermSelf, PermAny:
		return "✓"
	case PermInScope:
		return "в области"
	case PermOutOfPortal:
		return "вне портала (файл и CLI)"
	default:
		return "—"
	}
}
