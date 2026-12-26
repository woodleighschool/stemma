package woodstar

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/invopop/jsonschema"
	"github.com/woodleighschool/stemma/internal/munki"
	"github.com/woodleighschool/stemma/internal/woodstar/api"
	"github.com/woodleighschool/stemma/plugin"
	"golang.org/x/text/unicode/norm"
)

// controls separates native pkginfo from provider-owned targets and retention.
type controls struct {
	targets *targets

	Targets   json.RawMessage   `json:"targets,omitempty" jsonschema_description:"Assign software to labels by exact name. Omitted lists remain unchanged; empty lists clear their assignments."`
	Pkginfo   json.RawMessage   `json:"pkginfo,omitempty" jsonschema_description:"Native Munki pkginfo imported into software and packages. Only supported writable fields are accepted."`
	Retention *plugin.Retention `json:"retention,omitempty" jsonschema_description:"Prune older versions of this software after publication. Referenced packages remain protected."`
}

// metadata is a declaration resolved against its artifacts: the publication's
// native identity and the sparse changes it makes to the software and package.
type metadata struct {
	pins           []plugin.RetentionPin
	labelNames     map[int64]string
	referenceNames map[api.Reference]string
	name           string
	version        string
	software       api.Fields
	pkg            api.Fields
	references     map[string][]string
	links          map[string][]munki.Relationship
	peers          map[string]json.RawMessage
	icon           plugin.Artifact
	installer      plugin.Artifact
	controls       controls
	origins        map[string]string
	// effective is the declaration with every derived pkginfo value, for a
	// prepared artifact.
	effective json.RawMessage
}

func readRequest(request plugin.ReconcileRequest[api.Config]) (api.Config, metadata, error) {
	cfg := request.Config
	settings, err := decodeControls(request.Metadata)
	if err != nil {
		return cfg, metadata{}, err
	}
	// Woodstar owns its icon in object storage, independently of pkginfo.
	declared, err := munki.ResolveSubjects(settings.Pkginfo)
	if err != nil {
		return cfg, metadata{}, err
	}
	var fields map[string]any
	if err := json.Unmarshal(declared, &fields); err != nil || fields == nil {
		return cfg, metadata{}, errors.New("pkginfo must be an object")
	}
	links, err := splitReferences(fields, request.Identity.Resource)
	if err != nil {
		return cfg, metadata{}, err
	}
	icon := request.Inputs["icon"]
	request.Inputs = nil
	derived, err := munki.DeriveFields(request, raw(fields))
	if err != nil {
		return cfg, metadata{}, err
	}
	if _, ok := derived.Values["name"]; !ok {
		derived.Values["name"] = request.Identity.Resource.Name
	}
	for _, key := range derived.Cleared {
		var zero any
		switch key {
		case "installs":
			if fields["installcheck_script"] != nil || fields["receipts"] != nil {
				continue
			}
			zero = []any{}
		case "receipts", "items_to_copy":
			zero = []any{}
		case "installed_size":
			zero = 0
		case "uninstallable":
			zero = false
		}
		derived.Values[key] = zero
	}
	m := metadata{icon: icon, installer: request.Artifact, controls: settings, origins: derived.Origins, links: links, peers: request.Peers, pins: request.Pins}
	if err := m.importFields(derived.Values); err != nil {
		return cfg, metadata{}, err
	}
	if request.Prepared || request.Artifact.SHA256 != "" {
		if m.version == "" {
			return cfg, metadata{}, errors.New("version must be a nonblank string")
		}
		if err := validateInstaller(request.Artifact, textValue(m.pkg["installer_type"])); err != nil {
			return cfg, metadata{}, err
		}
		if icon.SHA256 != "" {
			if err := validateIcon(icon); err != nil {
				return cfg, metadata{}, fmt.Errorf("icon: %w", err)
			}
		}
		// A preview describes the declaration, before resolving relationships to IDs.
		for field, items := range links {
			if len(items) > 0 {
				var declaredFields api.Fields
				if err := json.Unmarshal(declared, &declaredFields); err != nil {
					return cfg, metadata{}, err
				}
				derived.Values[field] = declaredFields[field]
			}
		}
		m.effective = raw(controls{Targets: settings.Targets, Pkginfo: raw(derived.Values), Retention: settings.Retention})
	}
	return cfg, m, nil
}

var versionSuffix = regexp.MustCompile("-[0-9][^-]*$")

func nativeName(name string) (string, error) {
	name = norm.NFC.String(strings.TrimSpace(name))
	if name == "" || strings.Contains(name, "/") {
		return "", errors.New("name must be a nonblank software name without a slash")
	}
	if versionSuffix.MatchString(name) {
		return "", errors.New("name must not end with a Munki version suffix")
	}
	return name, nil
}

// decodeControls validates declared fields without requiring prepared artifacts.
func decodeControls(data json.RawMessage) (controls, error) {
	var metadata controls
	if len(data) == 0 {
		data = json.RawMessage(`{}`)
	}
	if err := decode(data, &metadata); err != nil {
		return metadata, fmt.Errorf("metadata: %w", err)
	}
	if len(metadata.Pkginfo) == 0 {
		metadata.Pkginfo = json.RawMessage(`{}`)
	}
	declared, err := object(metadata.Pkginfo)
	if err != nil {
		return metadata, err
	}
	if _, exists := declared["minimum_os_version"]; exists {
		return metadata, errors.New("pkginfo.minimum_os_version derives from the software; set minimum_os")
	}
	if metadata.targets, err = decodeTargets(metadata.Targets); err != nil {
		return metadata, err
	}
	if metadata.Retention != nil {
		if err := metadata.Retention.Validate(); err != nil {
			return metadata, err
		}
	}
	return metadata, nil
}

func metadataSchema() *jsonschema.Schema {
	r := jsonschema.Reflector{DoNotReference: true, RequiredFromJSONSchemaTags: true}
	schema := r.Reflect(controls{})
	schema.ID = ""
	native := pkginfoSchema()
	field, _ := schema.Properties.Get("pkginfo")
	native.Description = field.Description
	schema.Properties.Set("pkginfo", native)
	declared := r.Reflect(targets{})
	declared.ID = ""
	if entries, ok := declared.Properties.Get("include"); ok {
		if field, ok := entries.Items.Properties.Get("actions"); ok {
			field.Items = &jsonschema.Schema{Type: "string", Enum: actions}
		}
	}
	field, _ = schema.Properties.Get("targets")
	declared.Description = field.Description
	schema.Properties.Set("targets", declared)
	return schema
}

func object(data json.RawMessage) (map[string]json.RawMessage, error) {
	if len(data) == 0 {
		return map[string]json.RawMessage{}, nil
	}
	var fields map[string]json.RawMessage
	if err := decode(data, &fields); err != nil {
		return nil, err
	}
	return fields, nil
}

func decode(data json.RawMessage, target any) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		return errors.New("null is not allowed")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return errors.New("expected a single JSON value")
	}
	return nil
}

func raw(value any) json.RawMessage {
	data, _ := json.Marshal(value)
	return data
}
