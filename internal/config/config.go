// Package config — единственный владелец параметров первичной настройки
// (ADR-0010, docs/12-initial-setup.md). Ключи, обязательность и умолчания
// задаются здесь; таблицы дока 12 и пример конфига генерируются из типа.
package config

type Config struct {
	Run      Run      `yaml:"run"`
	Server   Server   `yaml:"server"`
	DB       DB       `yaml:"db"`
	Paths    Paths    `yaml:"paths"`
	UI       UI       `yaml:"ui"`
	Log      Log      `yaml:"log"`
	Metrics  Metrics  `yaml:"metrics"`
	Tenants  []Tenant `yaml:"tenants"`
	Access   Access   `yaml:"access"`
	Auth     Auth     `yaml:"auth"`
	Session  Session  `yaml:"session"`
	HostBinding HostBinding `yaml:"host_binding"`
	RiskAck  RiskAcks `yaml:"risk_ack"`
	SSH      SSH      `yaml:"ssh"`
	Ansible  Ansible  `yaml:"ansible"`
	Jobs     Jobs     `yaml:"jobs"`
	Catalog  Catalog  `yaml:"catalog"`
	Artifacts Artifacts `yaml:"artifacts"`
	Sources  Sources  `yaml:"sources"`
	Notifications Notifications `yaml:"notifications"`
	Evidence Evidence `yaml:"evidence"`
	Ops      Ops      `yaml:"ops"`
	Secrets  Secrets  `yaml:"secrets"`
}

type Run struct {
	Mode string `yaml:"mode" sq:"SQ-A1" q:"Режим запуска" fmt:"enum:server|worker|all" who:"СА"`
}

type Server struct {
	PublicURL      string   `yaml:"public_url" sq:"SQ-A2" q:"Внешний адрес портала (FQDN, схема)" fmt:"URL" who:"СА"`
	Listen         string   `yaml:"listen" sq:"SQ-A3" q:"Адрес и порт прослушивания" fmt:"host:port" default:"0.0.0.0:8443" who:"СА"`
	TLS            TLS      `yaml:"tls"`
	TrustedProxies []string `yaml:"trusted_proxies" sq:"SQ-A5" q:"Доверенные обратные прокси, заголовки пересылки" fmt:"список CIDR" default:"" who:"СА"`
}

type TLS struct {
	Cert string `yaml:"cert" sq:"SQ-A4" q:"TLS-сертификат портала (ссылка на секрет/файл)" fmt:"secret-ref" who:"СА, БЕЗ"`
	Key  string `yaml:"key" sq:"SQ-A4" q:"TLS-ключ портала (ссылка на секрет/файл)" fmt:"secret-ref" who:"СА, БЕЗ"`
}

type DB struct {
	DSN          string `yaml:"dsn" sq:"SQ-A6" q:"Подключение к PostgreSQL (хост, БД, TLS)" fmt:"DSN" who:"СА"`
	Password     string `yaml:"password" sq:"SQ-A6" q:"Пароль учётки приложения (ссылка на секрет)" fmt:"secret-ref" who:"СА"`
	EvidenceRole Ack    `yaml:"evidence_role" sq:"SQ-A7" q:"Роль БД для воркера: только INSERT/SELECT на evidence создана (ADR-0004)" fmt:"подтверждение" who:"СА, БЕЗ"`
}

type Paths struct {
	Data string `yaml:"data" sq:"SQ-A8" q:"Каталог данных (рабочие каталоги job, временные файлы), права 0700" fmt:"путь" default:"/var/lib/ansible-cps" who:"СА"`
}

type UI struct {
	Language string `yaml:"language" sq:"SQ-A9" q:"Язык интерфейса" fmt:"enum:ru|en" default:"ru" who:"ПВ"`
	Timezone string `yaml:"timezone" sq:"SQ-A10" q:"Часовой пояс отображения" fmt:"IANA TZ" default:"UTC" who:"СА"`
}

type Log struct {
	Level  string `yaml:"level" sq:"SQ-A11" q:"Уровень логов" fmt:"enum:debug|info|warn|error" default:"info" who:"СА"`
	Output string `yaml:"output" sq:"SQ-A11" q:"Приёмник логов" fmt:"enum:stdout|file|syslog" default:"stdout" who:"СА"`
	Format string `yaml:"format" sq:"SQ-A11" q:"Формат логов" fmt:"enum:json|text" default:"json" who:"СА"`
	Path   string `yaml:"path" sq:"SQ-A11" q:"Путь файла логов (если output=file)" fmt:"путь" default:"" who:"СА"`
}

type Metrics struct {
	Enabled bool   `yaml:"enabled" sq:"SQ-A12" q:"Эндпоинт метрик (NFR-03)" fmt:"bool" default:"false" who:"СА"`
	Listen  string `yaml:"listen" sq:"SQ-A12" q:"Адрес эндпоинта метрик (если включено)" fmt:"host:port" req:"cross" who:"СА"`
}

type Tenant struct {
	Name  string     `yaml:"name" sq:"SQ-B1" q:"Имя тенанта (для отображения и ссылок), уникальное" fmt:"строка" who:"ГА"`
	Scope Scope      `yaml:"scope"`
	LDAP  TenantLDAP `yaml:"ldap"`
	Hosts TenantHosts `yaml:"hosts"`
}

type Scope struct {
	Type  string `yaml:"type" sq:"SQ-B2" q:"Тип области (scope)" fmt:"enum:dn|domain|forest" who:"ГА"`
	Value string `yaml:"value" sq:"SQ-B3" q:"Значение области: DN / DNS-имя домена / корневой домен леса" fmt:"строка" who:"ГА"`
}

type TenantLDAP struct {
	Servers   []string      `yaml:"servers" sq:"SQ-B4" q:"Контроллеры домена / Global Catalog для запросов" fmt:"список host:port" who:"СА"`
	TLS       LDAPTLS       `yaml:"tls"`
	Bind      LDAPBind      `yaml:"bind"`
	Computers LDAPComputers `yaml:"computers"`
	Users     LDAPUsers     `yaml:"users"`
	Groups    LDAPGroups    `yaml:"groups"`
	Nesting   string        `yaml:"nesting" sq:"SQ-B11" q:"Способ разворачивания вложенных групп (ADR-0006)" fmt:"enum:in_chain|token_groups" who:"СА"`
	Timeouts  LDAPTimeouts  `yaml:"timeouts"`
}

type LDAPTLS struct {
	Mode string `yaml:"mode" sq:"SQ-B5" q:"Защита соединения (небезопасное запрещено)" fmt:"enum:ldaps|starttls" who:"СА, БЕЗ"`
	CA   string `yaml:"ca" sq:"SQ-B6" q:"Доверенный CA для проверки сертификатов LDAP" fmt:"ссылка на файл" default:"" who:"СА"`
}

type LDAPBind struct {
	DN       string `yaml:"dn" sq:"SQ-B7" q:"Учётка чтения LDAP (DN/UPN)" fmt:"строка" who:"СА"`
	Password string `yaml:"password" sq:"SQ-B7" q:"Пароль учётки чтения (ссылка на секрет)" fmt:"secret-ref" who:"СА"`
}

type LDAPComputers struct {
	Base   string `yaml:"base" sq:"SQ-B8" q:"База поиска компьютеров" fmt:"DN" default:"" who:"СА"`
	Filter string `yaml:"filter" sq:"SQ-B8" q:"Фильтр поиска компьютеров" fmt:"LDAP-фильтр" default:"(objectCategory=computer)" who:"СА"`
}

type LDAPUsers struct {
	Base string `yaml:"base" sq:"SQ-B9" q:"База поиска пользователей" fmt:"DN" default:"" who:"СА"`
}

type LDAPGroups struct {
	Base          string `yaml:"base" sq:"SQ-B10" q:"База поиска групп" fmt:"DN" default:"" who:"СА"`
	GlobalCatalog bool   `yaml:"global_catalog" sq:"SQ-B10" q:"Global Catalog для универсальных групп других доменов" fmt:"bool" default:"false" who:"СА"`
}

type LDAPTimeouts struct {
	Connect int `yaml:"connect" sq:"SQ-B14" q:"Таймаут соединения LDAP" fmt:"секунды" default:"5" who:"СА"`
	Query   int `yaml:"query" sq:"SQ-B14" q:"Таймаут запроса LDAP" fmt:"секунды" default:"30" who:"СА"`
}

type TenantHosts struct {
	Exclude HostsExclude `yaml:"exclude"`
}

type HostsExclude struct {
	OUs      []string `yaml:"ous" sq:"SQ-B13" q:"Исключения из списка компьютеров: OU" fmt:"список DN" default:"" who:"ГА"`
	Prefixes []string `yaml:"prefixes" sq:"SQ-B13" q:"Исключения из списка компьютеров: префиксы имён" fmt:"список строк" default:"" who:"ГА"`
	Disabled bool     `yaml:"disabled" sq:"SQ-B13" q:"Исключать отключённые учётные записи" fmt:"bool" default:"true" who:"ГА"`
}

type Access struct {
	BootstrapAdmin Principal `yaml:"bootstrap_admin" sq:"SQ-C1" q:"Защищённый глобальный администратор: учётная запись AD, создаётся при первой инсталляции, используется однократно; сброс и замена не предусмотрены (OQ-35, A-17)" fmt:"домен + sAMAccountName" who:"СА, БЕЗ"`
}

type Principal struct {
	Domain string `yaml:"domain"`
	SAM    string `yaml:"sam"`
}

type Auth struct {
	SPNEGO   SPNEGO   `yaml:"spnego"`
	LDAPBind LDAPAuth `yaml:"ldap_bind"`
	RateLimit RateLimit `yaml:"rate_limit"`
}

type SPNEGO struct {
	Enabled   *bool    `yaml:"enabled" sq:"SQ-D1" q:"Включить Kerberos/SPNEGO (SSO)" fmt:"bool" who:"СА"`
	SPN       string   `yaml:"spn" sq:"SQ-D2" q:"SPN портала (если SPNEGO включён)" fmt:"строка" req:"cross" who:"СА"`
	Keytab    string   `yaml:"keytab" sq:"SQ-D2" q:"Keytab SPN портала (ссылка на секрет, если SPNEGO включён)" fmt:"secret-ref" req:"cross" who:"СА"`
	Realms    []string `yaml:"realms" sq:"SQ-D2" q:"Realm(ы) Kerberos (если SPNEGO включён)" fmt:"список строк" req:"cross" who:"СА"`
	ClockSkew int      `yaml:"clock_skew" sq:"SQ-D3" q:"Допустимое расхождение часов для Kerberos" fmt:"секунды" default:"300" who:"СА"`
}

type LDAPAuth struct {
	Enabled     *bool  `yaml:"enabled" sq:"SQ-D4" q:"Включить вход по логину/паролю (LDAP bind)" fmt:"bool" who:"СА"`
	LoginFormat string `yaml:"login_format" sq:"SQ-D5" q:"Формат логина" fmt:"enum:upn|domain_sam|both" who:"СА"`
}

type RateLimit struct {
	Attempts int    `yaml:"attempts" sq:"SQ-D9" q:"Ограничение попыток входа: число" fmt:"число" default:"5" who:"БЕЗ"`
	Window   string `yaml:"window" sq:"SQ-D9" q:"Ограничение попыток входа: интервал блокировки" fmt:"длительность" default:"15m" who:"БЕЗ"`
}

type Session struct {
	TTL  string `yaml:"ttl" sq:"SQ-D7" q:"Абсолютный срок жизни сессии" fmt:"длительность" default:"8h" who:"БЕЗ"`
	Idle string `yaml:"idle" sq:"SQ-D7" q:"Срок жизни сессии по неактивности" fmt:"длительность" default:"30m" who:"БЕЗ"`
}

type HostBinding struct {
	Attribute     string `yaml:"attribute" sq:"SQ-E1" q:"Имя атрибута объекта пользователя, в который скрипт пишет текущий хост (OQ-01, ADR-0007)" fmt:"имя LDAP-атрибута" who:"СА, БЕЗ"`
	DelegationAck Ack    `yaml:"delegation_ack" sq:"SQ-E2" q:"Делегирование: кому и на какой атрибут выданы права записи" fmt:"подтверждение" who:"СА"`
	WindowsGPOAck Ack    `yaml:"windows_gpo_ack" sq:"SQ-E3" q:"Windows: скрипт входа назначен групповой политикой всем доменным пользователям" fmt:"подтверждение" who:"СА"`
	LinuxScriptAck Ack   `yaml:"linux_script_ack" sq:"SQ-E4" q:"Linux: скрипт с LDAP-запросом настроен по инструкции; способ аутентификации скрипта в LDAP (не требуется, если Linux-пользователей нет)" fmt:"подтверждение + описание" req:"optional" who:"СА"`
}

type RiskAcks struct {
	HostBinding RiskAck `yaml:"host_binding" sq:"SQ-E5" q:"Принятие риска OQ-14: значение атрибута записывается клиентом и не подтверждено" fmt:"risk_ack" who:"БЕЗ, ПВ"`
	HostKey     RiskAck `yaml:"host_key" sq:"SQ-F9" q:"Подтверждение рисков при выборе auto или log_only (приём подмены хоста)" fmt:"risk_ack" req:"cross" who:"БЕЗ"`
}

type RiskAck struct {
	Accepted bool   `yaml:"accepted"`
	By       string `yaml:"by"`
}

type Ack struct {
	Accepted bool   `yaml:"accepted"`
	By       string `yaml:"by"`
	Note     string `yaml:"note,omitempty"`
}

type SSH struct {
	User    string     `yaml:"user" sq:"SQ-F1" q:"Имя сервисной учётки для SSH (одна, OQ-07)" fmt:"строка" who:"СА"`
	Key     SSHKey     `yaml:"key"`
	Pubkey  SSHPubkey  `yaml:"pubkey"`
	Port    int        `yaml:"port" sq:"SQ-F6" q:"SSH-порт" fmt:"число" default:"22" who:"СА"`
	Timeouts SSHTimeouts `yaml:"timeouts"`
	HostKey SSHHostKey `yaml:"host_key"`
	Linux   SSHLinux   `yaml:"linux"`
	Windows SSHWindows `yaml:"windows"`
	WindowsOfSilence []string `yaml:"windows_of_silence" sq:"SQ-F13" q:"Окна, когда запрещено подключаться" fmt:"cron-подобные окна" default:"" who:"СА"`
}

type SSHKey struct {
	Store string    `yaml:"store" sq:"SQ-F2" q:"Где хранится закрытый ключ" fmt:"enum:file|vault" who:"СА, БЕЗ"`
	Path  string    `yaml:"path" sq:"SQ-F3" q:"Для file: путь (владелец — процесс, права 0600)" fmt:"путь" req:"cross" who:"СА"`
	Vault VaultRef  `yaml:"vault"`
}

type VaultRef struct {
	Addr       string `yaml:"addr" sq:"SQ-F4" q:"Для vault: адрес" fmt:"URL" req:"cross" who:"СА"`
	AuthMethod string `yaml:"auth_method" sq:"SQ-F4" q:"Для vault: метод аутентификации" fmt:"строка" req:"cross" who:"СА"`
	SecretPath string `yaml:"secret_path" sq:"SQ-F4" q:"Для vault: путь секрета" fmt:"строка" req:"cross" who:"СА"`
	Namespace  string `yaml:"namespace" sq:"SQ-F4" q:"Для vault: namespace" fmt:"строка" req:"optional" who:"СА"`
	CA         string `yaml:"ca" sq:"SQ-F4" q:"Для vault: TLS/CA" fmt:"ссылка на файл" req:"optional" who:"СА"`
	TokenTTL   string `yaml:"token_ttl" sq:"SQ-F4" q:"Для vault: срок кэша токена" fmt:"длительность" req:"optional" who:"СА"`
}

type SSHPubkey struct {
	Distribution string `yaml:"distribution" sq:"SQ-F5" q:"Как распространяется публичный ключ" fmt:"enum:attribute|manual" who:"СА"`
	Attribute    string `yaml:"attribute" sq:"SQ-F5" q:"Имя атрибута домена (если distribution=attribute)" fmt:"имя LDAP-атрибута" req:"cross" who:"СА"`
}

type SSHTimeouts struct {
	Connect int `yaml:"connect" sq:"SQ-F6" q:"Таймаут SSH-подключения" fmt:"секунды" default:"10" who:"СА"`
	Command int `yaml:"command" sq:"SQ-F6" q:"Таймаут SSH-команды" fmt:"секунды" default:"600" who:"СА"`
	Job     int `yaml:"job" sq:"SQ-F6" q:"Таймаут всего job" fmt:"секунды" default:"3600" who:"СА"`
}

type SSHHostKey struct {
	Initial  string `yaml:"initial" sq:"SQ-F7" q:"Политика первоначального доверия ключу хоста (ADR-0009)" fmt:"enum:auto|admin_confirm" who:"БЕЗ"`
	OnChange string `yaml:"on_change" sq:"SQ-F8" q:"Политика изменения ключа хоста" fmt:"enum:block|log_only" who:"БЕЗ"`
}

type SSHLinux struct {
	Sudo       string `yaml:"sudo" sq:"SQ-F10" q:"Режим sudo на Linux" fmt:"enum:full|restricted" default:"full" who:"СА, БЕЗ"`
	SudoersAck Ack    `yaml:"sudoers_ack" sq:"SQ-F10" q:"Для restricted: подтверждение, что sudoers разрешает установку пакетов" fmt:"подтверждение" req:"cross" who:"СА, БЕЗ"`
}

type SSHWindows struct {
	Shell  string `yaml:"shell" sq:"SQ-F11" q:"Оболочка SSH на Windows" fmt:"enum:powershell" default:"powershell" who:"СА"`
	SetupAck Ack   `yaml:"setup_ack" sq:"SQ-F11" q:"Подтверждение: OpenSSH-сервер и права локального администратора выданы" fmt:"подтверждение" who:"СА"`
	Winget bool   `yaml:"winget" sq:"SQ-F12" q:"winget разрешён; предварительная проверка winget --version включена" fmt:"bool" default:"true" who:"СА"`
}

type Ansible struct {
	Bin         string   `yaml:"bin" sq:"SQ-G1" q:"Путь к ansible-core (версия фиксирована в ansible/requirements.yml)" fmt:"путь" who:"СА"`
	Collections string   `yaml:"collections" sq:"SQ-G2" q:"Где лежат коллекции (офлайн-каталог или зеркало); сеть к Galaxy не предполагается" fmt:"путь/URL" who:"СА"`
	Env         []string `yaml:"env" sq:"SQ-G8" q:"Белый список переменных окружения процесса Ansible" fmt:"список строк" default:"PATH,HOME,LANG" who:"СА"`
}

type Jobs struct {
	MaxHosts         int        `yaml:"max_hosts" sq:"SQ-G3" q:"Максимум хостов в одном job" fmt:"число" default:"500" who:"ГА"`
	MaxConcurrent    int        `yaml:"max_concurrent" sq:"SQ-G4" q:"Максимум одновременных job" fmt:"число" default:"5" who:"ГА"`
	Forks            int        `yaml:"forks" sq:"SQ-G5" q:"Параллелизм по умолчанию (forks)" fmt:"число" default:"20" who:"ГА"`
	FailPolicy       FailPolicy `yaml:"fail_policy"`
	HeartbeatTimeout int        `yaml:"heartbeat_timeout" sq:"SQ-G7" q:"Тайм-аут heartbeat воркера (для unknown(executor_lost))" fmt:"секунды" default:"60" who:"СА"`
}

type FailPolicy struct {
	Mode       string `yaml:"mode" sq:"SQ-G6" q:"Политика при ошибках внутри job" fmt:"enum:continue|max_fail_percentage" default:"continue" who:"ГА"`
	Percentage int    `yaml:"percentage" sq:"SQ-G6" q:"max_fail_percentage (если mode=max_fail_percentage)" fmt:"число" default:"0" who:"ГА"`
}

type Catalog struct {
	CheckGroups bool `yaml:"check_groups" sq:"SQ-H4" q:"Проверка существования групп из grants в AD при старте и в readyz (group_not_found)" fmt:"bool" default:"true" who:"СА"`
}

type Artifacts struct {
	Path     string          `yaml:"path" sq:"SQ-I1" q:"Каталог хранилища файлов ПО" fmt:"путь" who:"СА"`
	Quota    int             `yaml:"quota" sq:"SQ-I1" q:"Квота хранилища" fmt:"ГБ" who:"СА"`
	Delivery string          `yaml:"delivery" sq:"SQ-I2" q:"Способ доставки файла на хост (artifact_delivery)" fmt:"enum:host_download|ansible_copy" who:"СА, ПВ"`
	Download ArtifactDownload `yaml:"download"`
	Copy     ArtifactCopy    `yaml:"copy"`
}

type ArtifactDownload struct {
	URL       string `yaml:"url" sq:"SQ-I3" q:"Для host_download: URL портала, доступный с хостов" fmt:"URL" req:"cross" who:"СА"`
	LinkTTL   string `yaml:"link_ttl" sq:"SQ-I3" q:"Для host_download: срок жизни подписанной ссылки" fmt:"длительность" req:"cross" who:"СА"`
	VerifyTLS bool   `yaml:"verify_tls" sq:"SQ-I3" q:"Для host_download: проверка TLS на хосте" fmt:"bool" default:"true" who:"СА"`
}

type ArtifactCopy struct {
	Forks int `yaml:"forks" sq:"SQ-I4" q:"Для ansible_copy: ограничение параллелизма раздачи" fmt:"число" default:"10" who:"СА"`
}

type Sources struct {
	Repos           []Source `yaml:"repos" sq:"SQ-I5" q:"Объявленные источники (для валидации ссылок каталога); репозитории уже настроены на хостах, портал их не изменяет" fmt:"список" default:"" who:"СА"`
	PreconfiguredAck Ack     `yaml:"preconfigured_ack" sq:"SQ-I6" q:"Подтверждение: репозитории apt/rpm/nuget настроены на целевых хостах до начала использования (OQ-17)" fmt:"подтверждение" who:"СА"`
}

type Source struct {
	ID   string `yaml:"id" sq:"SQ-I5" q:"Объявленный источник: id" fmt:"строка" who:"СА"`
	Type string `yaml:"type" sq:"SQ-I5" q:"Объявленный источник: тип" fmt:"enum:apt|rpm|nuget" who:"СА"`
	URL  string `yaml:"url" sq:"SQ-I5" q:"Объявленный источник: имя/URL (репозитории уже настроены на хостах)" fmt:"строка" who:"СА"`
}

type Notifications struct {
	Channels []string `yaml:"channels" sq:"SQ-J1" q:"Каналы уведомлений кроме UI" fmt:"список enum:ui|email|webhook" default:"ui" who:"ГА"`
	SMTP     SMTP     `yaml:"smtp"`
	Events   []string `yaml:"events" sq:"SQ-J3" q:"Какие события отправлять во внешние каналы" fmt:"список типов" default:"host.blocked,host.key_changed,artifact_hash_mismatch" who:"ГА"`
}

type SMTP struct {
	Host       string      `yaml:"host" sq:"SQ-J2" q:"Для email: SMTP-сервер" fmt:"host:port" req:"cross" who:"СА"`
	TLS        string      `yaml:"tls" sq:"SQ-J2" q:"Для email: защита соединения SMTP" fmt:"enum:tls|starttls" req:"cross" who:"СА"`
	User       string      `yaml:"user" sq:"SQ-J2" q:"Для email: учётка SMTP" fmt:"строка" req:"cross" who:"СА"`
	Password   string      `yaml:"password" sq:"SQ-J2" q:"Для email: пароль (ссылка на секрет)" fmt:"secret-ref" req:"cross" who:"СА"`
	From       string      `yaml:"from" sq:"SQ-J2" q:"Для email: отправитель" fmt:"email" req:"cross" who:"СА"`
	Recipients []Recipient `yaml:"recipients" sq:"SQ-J2" q:"Для email: получатели по областям ролей" fmt:"список" req:"cross" who:"СА"`
}

type Recipient struct {
	Scope  string   `yaml:"scope"`
	Emails []string `yaml:"emails"`
}

type Evidence struct {
	Retention Retention `yaml:"retention"`
	Archive   string    `yaml:"archive" sq:"SQ-K2" q:"Порядок архивации/экспорта по истечении срока (вне прикладной роли)" fmt:"процедура" who:"СА"`
	Alert     string    `yaml:"alert" sq:"SQ-K4" q:"Алерт на нарушение цепочки хэшей (evidence_corrupted): приёмник" fmt:"строка" who:"СА"`
}

type Retention struct {
	Days       int  `yaml:"days" sq:"SQ-K1" q:"Срок хранения evidence (OQ-08): дни" fmt:"дни" req:"cross" who:"БЕЗ, ПВ"`
	Indefinite bool `yaml:"indefinite" sq:"SQ-K1" q:"Бессрочное хранение evidence" fmt:"bool" req:"cross" who:"БЕЗ, ПВ"`
}

type Ops struct {
	Backup   string `yaml:"backup" sq:"SQ-K3" q:"Резервное копирование БД и проверка восстановления" fmt:"расписание" who:"СА"`
	Rotation string `yaml:"rotation" sq:"SQ-L5" q:"Ротация ключа SSH и keytab: ответственный и периодичность" fmt:"процедура" who:"БЕЗ"`
}

type Secrets struct {
	Store string `yaml:"store" sq:"SQ-L1" q:"Хранилище секретов портала (LDAP-учётки, keytab, SMTP)" fmt:"enum:file|vault" who:"СА, БЕЗ"`
	Path  string `yaml:"path" sq:"SQ-L2" q:"Каталог секретов (если store=file); права доступа, владелец процесса" fmt:"путь" req:"cross" who:"СА, БЕЗ"`
	Ack   Ack    `yaml:"ack" sq:"SQ-L2" q:"Подтверждение прав доступа к каталогу секретов и владельца процесса" fmt:"подтверждение" who:"СА, БЕЗ"`
}
