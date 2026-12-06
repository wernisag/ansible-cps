// Package catalog владеет схемой записей каталога (docs/03-domain-model.md §2,
// ADR-0003, ADR-0012). Хранение и ссылочная целостность — этап M2.
package catalog

type Software struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Categories  []string  `json:"categories" jsonschema:"minItems=1"`
	Platforms   Platforms `json:"platforms"`
	Version     int64     `json:"version,omitempty"`
}

type Platforms struct {
	Windows *WindowsPlatform `json:"windows,omitempty"`
	Linux   *LinuxPlatform   `json:"linux,omitempty"`
}

type WindowsPlatform struct {
	Manager   string       `json:"manager" jsonschema:"enum=choco,enum=winget,enum=file"`
	Package   string       `json:"package,omitempty"`
	PkgVersion string      `json:"version,omitempty"`
	Source    string       `json:"source,omitempty"`
	Artifact  *ArtifactRef `json:"artifact,omitempty"`
	Installer string       `json:"installer,omitempty"`
}

type LinuxPlatform struct {
	Apt *LinuxPackage `json:"apt,omitempty"`
	Rpm *LinuxPackage `json:"rpm,omitempty"`
}

type LinuxPackage struct {
	Package    string `json:"package"`
	PkgVersion string `json:"version,omitempty"`
	Source     string `json:"source,omitempty"`
}

type ArtifactRef struct {
	ID     string `json:"id"`
	SHA256 string `json:"sha256" jsonschema:"pattern=^[a-f0-9]{64}$"`
}

type Category struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version int64  `json:"version,omitempty"`
}

type Grant struct {
	ID         string    `json:"id"`
	Principal  Principal `json:"principal"`
	Categories []string  `json:"categories,omitempty"`
	Software   []string  `json:"software,omitempty"`
	Version    int64     `json:"version,omitempty"`
}

type Principal struct {
	Type   string `json:"type" jsonschema:"enum=group,enum=user"`
	Domain string `json:"domain"`
	SAM    string `json:"sam"`
}
