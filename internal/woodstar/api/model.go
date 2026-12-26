package api

import (
	"encoding/json"
	"time"
)

// Fields is a sparse administrative patch. Absent fields are never managed.
type Fields map[string]json.RawMessage

type Identity struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Label struct {
	Identity

	LabelType string `json:"label_type"`
}

type File struct {
	SHA256    string `json:"sha256"`
	SizeBytes int64  `json:"size_bytes"`
}

type Software struct {
	Identity

	DisplayName  string `json:"display_name"`
	Description  string `json:"description"`
	Category     string `json:"category"`
	Developer    string `json:"developer"`
	IconObjectID *int64 `json:"icon_object_id"`
	IconFile     *File  `json:"icon_file"`
}

type Targets struct {
	Include []Include  `json:"include"`
	Exclude []LabelRef `json:"exclude"`
}

type Include struct {
	LabelID int64           `json:"label_id"`
	Package PackageSelector `json:"package"`
	Actions []string        `json:"actions"`
}

type LabelRef struct {
	LabelID int64 `json:"label_id"`
}

type PackageSelector struct {
	Strategy  string `json:"strategy"`
	PackageID *int64 `json:"package_id,omitempty"`
}

type Reference struct {
	SoftwareID int64 `json:"software_id"`
	PackageID  int64 `json:"package_id,omitempty"`
}

// Relationship includes the native name and version returned by Woodstar.
type Relationship struct {
	Reference

	SoftwareName   string `json:"software_name"`
	PackageVersion string `json:"package_version"`
}

type Package struct {
	ID            int64          `json:"id"`
	Software      Identity       `json:"software"`
	Version       string         `json:"version"`
	CreatedAt     time.Time      `json:"created_at"`
	InstallerFile *File          `json:"installer_file"`
	Requires      []Relationship `json:"requires"`
	UpdateFor     []Relationship `json:"update_for"`
	Fields        Fields         `json:"-"`
}

// UnmarshalJSON retains the sparse fields a declaration can manage.
func (p *Package) UnmarshalJSON(data []byte) error {
	type wire Package
	if err := json.Unmarshal(data, (*wire)(p)); err != nil {
		return err
	}
	return json.Unmarshal(data, &p.Fields)
}
