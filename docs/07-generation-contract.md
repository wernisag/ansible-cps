# 07. Контракт генерации: inventory и роль

Владелец — `internal/ansiblegen`. Это **чистые функции**: `Generate(plan Plan, opts GenOptions) (Artifacts, error)`. Без I/O, времени, случайности (NFR-06). Всё, что нужно для результата, приходит аргументами.

## 1. Входы и выходы

**Вход `Plan`** (из `plan`): `job_id`, список элементов `{host, platform, manager, package, version}`, параметры `forks`, `timeout`.
**Выход `Artifacts`:** набор файлов (`path → bytes`) и их SHA-256:

```
inventory.yml
ansible.cfg
site.yml
roles/cps_install/tasks/main.yml
roles/cps_install/vars/main.yml
roles/cps_install/tasks/verify.yml
```

Секретов в артефактах нет: путь к ключу и путь к `known_hosts` подставляются исполнителем через переменные окружения / `-e` на этапе запуска (`ansible_ssh_private_key_file` задаётся извне, не в inventory).

## 2. Валидация входов (до генерации)

Allow-list; нарушение → ошибка `invalid_input`, генерации нет (AC-FR06-3).

| Поле | Правило |
|---|---|
| host | FQDN: `^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$`, ≤253 символов |
| package (choco/winget) | `^[A-Za-z0-9][A-Za-z0-9._+-]{0,127}$` |
| package (apt/rpm) | `^[a-z0-9][a-z0-9.+_-]{0,127}$` |
| version | `^[A-Za-z0-9][A-Za-z0-9.+:~_-]{0,63}$` или пусто |
| manager | перечисление `choco|winget|apt|rpm` |

Значения попадают в YAML только через сериализатор (структуры → `yaml.Marshal`), конкатенации строк в тексте YAML нет. Запрещено формировать shell-команды конкатенацией: для `winget` параметры передаются списком аргументов (`argv`).

## 3. Inventory

Хосты группируются по платформе. Порядок хостов и ключей — лексикографический (детерминизм).

```yaml
all:
  children:
    cps_linux:
      hosts:
        srv01.corp.local: {}
      vars:
        ansible_connection: ssh
        ansible_become: true
    cps_windows:
      hosts:
        ws042.corp.local: {}
      vars:
        ansible_connection: ssh
        ansible_shell_type: powershell
  vars:
    ansible_user: "{{ lookup('env', 'CPS_SSH_USER') }}"
```

Проверка ключей хостов не отключается (`host_key_checking = True` в `ansible.cfg`); файл `known_hosts` для job формирует `hosts` по политике доверия (ADR-0009): в него попадают только доверенные ключи; Ansible работает со строгой проверкой. Закрытый ключ учётки в артефакты не попадает: исполнитель получает его из системного каталога или Vault (`04`, ADR-0009).

Параметры per-host: список пакетов хоста хранится в `host_vars` (внутри `inventory.yml` под ключом хоста) в виде `cps_packages: [{id, manager, package, version}]`.

## 4. Роль `cps_install`

Шаблон задач — часть `ansiblegen/templates/` (единственное место, где описана *семантика установки*). Генерируется только `vars` и подставляется выбор шаблонных блоков по платформе.

Принципы шаблона:
1. **Идемпотентность:** `state: present`; повторный запуск → `ok`.
2. **Один пакет — одна задача**, чтобы по событию ansible можно было однозначно привязать результат к пункту плана (`id` в `loop_control.label`).
3. **Установка и проверка разделены:** `tasks/verify.yml` выполняется после установки и не использует результат установщика.
4. **Ошибка одного пакета не скрывается:** `ignore_errors` не используется; продолжение или остановка — решение `any_errors_fatal`/`max_fail_percentage`, заданное планом.

Эскиз задач (окончательные имена модулей и параметры фиксируются в golden-файлах после проверки на реальных стендах):

```yaml
# Linux, Debian-семейство
- name: install apt package
  ansible.builtin.apt:
    name: "{{ item.package }}{{ ('=' ~ item.version) if item.version else '' }}"
    state: present
  loop: "{{ cps_packages | selectattr('manager', 'equalto', 'apt') | list }}"
  loop_control: { label: "{{ item.id }}" }
  when: ansible_facts['os_family'] == 'Debian'

# Linux, RPM-семейство
- name: install rpm package
  ansible.builtin.dnf:
    name: "{{ item.package }}{{ ('-' ~ item.version) if item.version else '' }}"
    state: present
  loop: "{{ cps_packages | selectattr('manager', 'equalto', 'rpm') | list }}"
  loop_control: { label: "{{ item.id }}" }
  when: ansible_facts['os_family'] == 'RedHat'

# Windows, choco
- name: install choco package
  chocolatey.chocolatey.win_chocolatey:
    name: "{{ item.package }}"
    version: "{{ item.version | default(omit, true) }}"
    state: present
  loop: "{{ cps_packages | selectattr('manager', 'equalto', 'choco') | list }}"
  loop_control: { label: "{{ item.id }}" }

# Windows, winget (модуля в базовых коллекциях нет; через команду; выполняется в контексте сервисной учётки SSH-сессии, OQ-09; перед установкой — проверка `winget --version`, иначе `manager_unavailable`)
- name: install winget package
  ansible.windows.win_command:
    argv: [winget, install, --id, "{{ item.package }}", --exact, --silent,
           --accept-package-agreements, --accept-source-agreements]
  loop: "{{ cps_packages | selectattr('manager', 'equalto', 'winget') | list }}"
  loop_control: { label: "{{ item.id }}" }
```

Для RPM-семейства выбор `dnf` vs `yum` определяется `ansible_facts['pkg_mgr']`; точная реализация — по результатам стенда.

## 4а. Источники и файлы

Для источников FR-13 генератор добавляет в `vars` дескрипторы источников (`id`, тип `apt|rpm|nuget|file`, URL, SHA-256 для файлов). Семантика (шаблон задач) принадлежит `ansiblegen/templates/`:
- файл: получение на хост (по параметру `artifact_delivery`: скачивание хостом либо копирование Ansible) → проверка SHA-256 **до** запуска установщика → установка → удаление временного файла;
- репозиторий: используется только источник, **настроенный на хосте заранее** (OQ-17); генератор не добавляет и не изменяет источники на хостах, а передаёт идентификатор источника модулю (например, `source` для choco);
- URL и хэши подставляются только из записей `catalog` и `artifacts`; свободный ввод запрещён.
Для источника `file` задачи фиксируются после реализации `artifact_delivery` (`12-initial-setup.md`); до этого генератор отклоняет планы с источником `file` ошибкой `source_not_supported_yet` (явно, а не молча).

## 5. Проверка (`verify.yml`)

| Платформа | Метод | Примечание |
|---|---|---|
| apt / rpm | `ansible.builtin.package_facts` + сравнение с планом | версия сверяется, если зафиксирована |
| choco | `chocolatey.chocolatey.win_chocolatey_facts` | |
| winget | `winget list --id <id> --exact` | разбор кода возврата, не текста |

Результат проверки передаётся исполнителю структурным событием (имя задачи содержит префикс `cps.verify`), которое `executor` превращает в `verify.result`.

## 6. Структурные события

Исполнитель запускает ansible с callback-плагином, пишущим события в JSON Lines; плагин — часть репозитория (`ansible/callback_plugins/cps_events.py`) и версионируется вместе с форматом событий. Формат события — единый контракт между плагином и `executor`; владелец — Go-тип в `internal/executor` (схема JSON генерируется, плагин проверяется тестом на соответствие).

## 7. Golden-тесты

- `testdata/golden/<case>/plan.json` → `testdata/golden/<case>/expected/**`.
- Обновление golden — только командой `make golden-update` и отдельным коммитом; diff читается человеком.
- Обязательные кейсы: один Linux-хост; смешанный парк; пакет без версии/с версией; хост без поддерживаемого пакета (отказ плана до генерации); невалидное имя хоста; порядок хостов во входе перемешан (результат тот же).
- Проверка синтаксиса: `ansible-playbook --syntax-check` и `ansible-lint` на golden-артефактах в CI.
