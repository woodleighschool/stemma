// Package munkirepo reconciles native pkginfo, installers and shared Munki catalogs.
package munkirepo

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"github.com/woodleighschool/stemma/internal/fileio"
	"github.com/woodleighschool/stemma/internal/munki"
	"github.com/woodleighschool/stemma/plugin"
	"howett.net/plist"
)

// Handle implements read-only planning and content-first publication to a local repository.
// Apply serializes writers sharing this repository; external writers must use the same lock.
func Handle(ctx context.Context, request plugin.ReconcileRequest[Config]) (plugin.ReconcileResponse, error) {
	installer, document := request.Inputs["installer"]
	if (document || request.Artifact.Format == "json") && request.Artifact.Path == "" {
		needed := &plugin.ContentRequest{Artifact: true}
		if request.Method == "apply" && installer.SHA256 != "" && installer.Path == "" {
			needed.Inputs = []string{"installer"}
		}
		return plugin.ReconcileResponse{Content: needed}, nil
	}
	var inputErr error
	request, inputErr = munki.DocumentInput(ctx, request)
	if inputErr != nil {
		return plugin.ReconcileResponse{}, inputErr
	}
	request, inputErr = munki.ResolveReferences(request)
	if inputErr != nil {
		return plugin.ReconcileResponse{}, inputErr
	}
	if request.Method == "validate" && !request.Prepared && request.Artifact.SHA256 == "" {
		_, err := munki.DecodeDestination(request.Metadata)
		return plugin.ReconcileResponse{}, err
	}
	if request.Method == "validate" {
		return derive(request)
	}
	if request.Method != "plan" && request.Method != "apply" {
		return plugin.ReconcileResponse{}, fmt.Errorf("unsupported Munki method %q", request.Method)
	}
	if err := request.Config.Validate(); err != nil {
		return plugin.ReconcileResponse{}, err
	}
	root := request.Config.Repository(request.Root)
	if request.Method == "apply" {
		if err := os.MkdirAll(root, 0o755); err != nil {
			return plugin.ReconcileResponse{}, err
		}
		lock := flock.New(filepath.Join(root, ".stemma.lock"))
		ok, err := lock.TryLockContext(ctx, 50*time.Millisecond)
		if err != nil {
			return plugin.ReconcileResponse{}, err
		}
		if !ok {
			return plugin.ReconcileResponse{}, ctx.Err()
		}
		defer func() { _ = lock.Close() }()
	}
	return reconcile(ctx, root, request)
}

// Config selects a local Munki repository.
type Config struct {
	Path string `json:"path" jsonschema:"minLength=1" jsonschema_description:"Repository directory, relative to the project root or absolute. Apply serializes writers and updates native catalogs."`
}

// Repository resolves the configured location relative to the project.
func (config Config) Repository(project string) string {
	if filepath.IsAbs(config.Path) || project == "" {
		return config.Path
	}
	return filepath.Join(project, config.Path)
}

// Validate requires a repository location.
func (config Config) Validate() error {
	if config.Path == "" {
		return errors.New("munki repository path is required")
	}
	return nil
}

func derive(request plugin.ReconcileRequest[Config]) (plugin.ReconcileResponse, error) {
	input, _, derived, err := nativeInput(request)
	if err != nil {
		return plugin.ReconcileResponse{}, err
	}
	destination, err := munki.DecodeDestination(request.Metadata)
	if err != nil {
		return plugin.ReconcileResponse{}, err
	}
	return preview(input, derived, destination.Retention)
}

// preview describes managed metadata without repository-assigned values.
func preview(input munki.Input, derived munki.Derived, retention *plugin.Retention) (plugin.ReconcileResponse, error) {
	pkginfo, err := munki.Render(input)
	if err != nil {
		return plugin.ReconcileResponse{}, err
	}
	delete(pkginfo, "installer_item_location")
	// A field derivation owns is null when the artifact gives it no value, as
	// a declared null is.
	for _, field := range derived.Cleared {
		pkginfo[field] = nil
	}
	metadata, err := json.Marshal(munki.DestinationMetadata{Pkginfo: raw(pkginfo), Retention: retention})
	return plugin.ReconcileResponse{Origins: derived.Origins, Metadata: metadata}, err
}

func nativeInput(request plugin.ReconcileRequest[Config]) (munki.Input, map[string]any, munki.Derived, error) {
	input := munki.Input{Name: request.Identity.Resource.Name, Version: request.Artifact.Version, SHA256: request.Artifact.SHA256, Size: request.Artifact.Size, InstallerLocation: request.Artifact.Filename}
	if request.Artifact.Format == "pkg" || strings.EqualFold(filepath.Ext(request.Artifact.Filename), ".pkg") {
		input.InstallerType = "pkg"
	}
	derived, err := munki.Derive(request)
	if err != nil {
		return input, nil, derived, err
	}
	data, err := json.Marshal(derived.Values)
	if err != nil {
		return input, nil, derived, err
	}
	input, managed, err := munki.Compose(input, data)
	return input, managed, derived, err
}

// item is one pkginfo document, located relative to the repository root.
type item struct {
	path     string
	document map[string]any
}

// target is the repository's own identity for a publication: Munki name and
// version, and the architectures when the declaration sets that variant.
type target struct {
	name, version string
	architectures []string
	scoped        bool
}

func (t target) family(document map[string]any) bool {
	return document["name"] == t.name && (!t.scoped || slices.Equal(sortedStrings(document["supported_architectures"]), t.architectures))
}

func sortedStrings(value any) []string {
	var result []string
	switch values := value.(type) {
	case []any:
		for _, value := range values {
			if name, ok := value.(string); ok {
				result = append(result, name)
			}
		}
	case []string:
		result = slices.Clone(values)
	}
	slices.Sort(result)
	return result
}

func pkgsinfo(root string) ([]item, error) {
	var items []item
	err := walkDocuments(filepath.Join(root, "pkgsinfo"), func(filename string, value any) {
		if document, ok := value.(map[string]any); ok {
			relative, _ := filepath.Rel(root, filename)
			items = append(items, item{filepath.ToSlash(relative), document})
		}
	})
	slices.SortFunc(items, func(a, b item) int { return strings.Compare(a.path, b.path) })
	return items, err
}

// newer orders pkginfo by descending Munki version, then by path.
func newer(a, b item) int {
	left, _ := a.document["version"].(string)
	right, _ := b.document["version"].(string)
	return cmp.Or(munki.CompareVersions(right, left), strings.Compare(a.path, b.path))
}

// New files are named as munkiimport names them, numbered when the name is taken.
func freeName(directory, base, extension string, reusable func(string) (bool, error)) (string, error) {
	if base == "" || base+extension != filepath.Base(base+extension) || !filepath.IsLocal(base+extension) {
		return "", fmt.Errorf("unsafe repository filename %q", base+extension)
	}
	for index := 0; ; index++ {
		name := base + extension
		if index > 0 {
			name = fmt.Sprintf("%s__%d%s", base, index, extension)
		}
		if _, err := os.Lstat(filepath.Join(directory, name)); errors.Is(err, os.ErrNotExist) {
			return name, nil
		} else if err != nil {
			return "", err
		}
		if reuse, err := reusable(name); err != nil || reuse {
			return name, err
		}
	}
}

// transfer is bytes a publication writes to path in the repository.
type transfer struct {
	upload   plugin.Upload
	path     string
	artifact plugin.Artifact
}

func repositoryTransfer(name, location, path, difference string, recorded any, artifact plugin.Artifact) transfer {
	before, _ := recorded.(string)
	upload := plugin.Upload{Name: name, Filename: location, Before: before, After: artifact.SHA256}
	if before == artifact.SHA256 {
		upload.Reason = difference
	}
	return transfer{upload, path, artifact}
}

func reconcile(ctx context.Context, root string, request plugin.ReconcileRequest[Config]) (response plugin.ReconcileResponse, err error) {
	input, managed, derived, err := nativeInput(request)
	if err != nil {
		return plugin.ReconcileResponse{}, err
	}
	destination, err := munki.DecodeDestination(request.Metadata)
	if err != nil {
		return plugin.ReconcileResponse{}, err
	}
	response, err = preview(input, derived, destination.Retention)
	if err != nil {
		return response, err
	}
	metadata := response.Metadata
	defer func() {
		response.Metadata, response.Origins = metadata, derived.Origins
	}()
	items, err := pkgsinfo(root)
	if err != nil {
		return plugin.ReconcileResponse{}, err
	}
	want := target{name: input.Name, version: input.Version}
	if value, declared := managed["supported_architectures"]; declared {
		want.scoped, want.architectures = true, sortedStrings(value)
	}
	var current *item
	var others []item
	for i, candidate := range items {
		switch {
		case !want.family(candidate.document):
		case candidate.document["version"] != want.version:
			others = append(others, candidate)
		case current != nil:
			return plugin.ReconcileResponse{}, fmt.Errorf("pkginfo %s and %s both publish %s %s; set supported_architectures or remove one", current.path, candidate.path, want.name, want.version)
		default:
			current = &items[i]
		}
	}
	slices.SortFunc(others, newer)
	var old map[string]any
	var pkginfoPath string
	if current != nil {
		old, pkginfoPath = current.document, current.path
	} else {
		base := want.name + "-" + want.version
		if len(want.architectures) == 1 {
			base += "-" + want.architectures[0]
		}
		name, err := freeName(filepath.Join(root, "pkgsinfo"), base, ".plist", func(string) (bool, error) { return false, nil })
		if err != nil {
			return plugin.ReconcileResponse{}, err
		}
		pkginfoPath = "pkgsinfo/" + name
	}
	desired := mergeFields(old, nil)
	// cleared lists the fields the publication removes or keeps absent.
	var cleared []string
	unset := func(key string) {
		delete(desired, key)
		cleared = append(cleared, key)
	}
	origins := derived.Origins
	// A new version replaces the newest other one. Artwork belongs to the
	// software, so a new installer can retain that version's reference.
	previous := old
	if previous == nil && len(others) > 0 {
		previous = others[0].document
	}
	_, managedName := managed["icon_name"]
	_, managedHash := managed["icon_hash"]
	// A declared icon publishes its exact bytes; without one the previous
	// reference stays.
	if origins["pkginfo.icon_name"] != "input.icon" && !managedName && !managedHash {
		name, _ := previous["icon_name"].(string)
		if name != "" && filepath.IsLocal(name) {
			filename, err := repositoryFile(root, "icons", name)
			if err != nil {
				return response, err
			}
			if info, err := os.Stat(filename); err == nil && info.Mode().IsRegular() {
				managed["icon_name"], managed["icon_hash"] = name, previous["icon_hash"]
				origins["pkginfo.icon_name"], origins["pkginfo.icon_hash"] = "retained", "retained"
			} else if err != nil && !errors.Is(err, os.ErrNotExist) {
				return plugin.ReconcileResponse{}, err
			}
		}
	}
	for _, field := range derived.Cleared {
		unset(field)
	}
	for key, value := range managed {
		if value == nil {
			unset(key)
		} else {
			desired[key] = value
		}
	}
	if input.InstallerType == "" {
		input.InstallerType, _ = old["installer_type"].(string)
	}
	if input.InstallerType == "nopkg" {
		input.Size, input.SHA256, input.InstallerLocation = 0, "", ""
	} else if location, _ := old["installer_item_location"].(string); location != "" {
		// An adopted item keeps the place its repository gave the installer.
		input.InstallerLocation = location
	} else {
		extension := filepath.Ext(request.Artifact.Filename)
		input.InstallerLocation, err = freeName(filepath.Join(root, "pkgs"), strings.TrimSuffix(request.Artifact.Filename, extension), extension, func(name string) (bool, error) {
			filename, err := repositoryFile(root, "pkgs", name)
			if err != nil {
				return false, err
			}
			difference, err := fileDifference(ctx, filename, request.Artifact)
			return difference == "", err
		})
		if err != nil {
			return plugin.ReconcileResponse{}, err
		}
	}
	// Validate the effective supported fields while retaining unknown native fields.
	effective := map[string]any{}
	for field := range reflect.TypeFor[munki.Metadata]().Fields() {
		key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if value, exists := desired[key]; key != "-" && exists {
			effective[key] = value
		}
	}
	input.Metadata, err = json.Marshal(effective)
	if err != nil {
		return plugin.ReconcileResponse{}, err
	}
	encoded, err := munki.Build(input)
	if err != nil {
		return plugin.ReconcileResponse{}, err
	}
	var generated map[string]any
	if _, err := plist.Unmarshal(encoded, &generated); err != nil {
		return plugin.ReconcileResponse{}, err
	}
	for key, value := range managed {
		if value != nil {
			desired[key] = generated[key]
		}
	}
	for _, key := range []string{"name", "version", "installer_item_location", "installer_item_hash", "installer_item_size", "installer_type"} {
		if value, ok := generated[key]; ok {
			desired[key] = value
		} else {
			unset(key)
		}
	}
	removalManaged := old == nil
	for _, key := range []string{"items_to_copy", "uninstall_method"} {
		_, declared := managed[key]
		removalManaged = removalManaged || declared || slices.Contains(derived.Cleared, key)
	}
	if removalManaged {
		if value, exists := generated["items_to_remove"]; exists {
			desired["items_to_remove"] = value
		} else {
			unset("items_to_remove")
		}
	}
	if _, managedCatalogs := managed["catalogs"]; !managedCatalogs && old == nil {
		desired["catalogs"] = []string{"testing"}
	}
	var transfers []transfer
	contentNeeded := false
	if input.InstallerType != "nopkg" {
		filename, err := repositoryFile(root, "pkgs", input.InstallerLocation)
		if err != nil {
			return response, err
		}
		difference, err := fileDifference(ctx, filename, request.Artifact)
		if err != nil {
			return plugin.ReconcileResponse{}, err
		}
		if difference != "" {
			contentNeeded = true
			if err := checkReplacement(root, input.InstallerLocation, items, item{pkginfoPath, desired}); err != nil {
				return response, err
			}
			transfers = append(transfers, repositoryTransfer(plugin.UploadInstaller, input.InstallerLocation, filename, difference, old["installer_item_hash"], request.Artifact))
		}
	}
	if origins["pkginfo.icon_name"] == "input.icon" {
		icon := request.Inputs["icon"]
		name, _ := managed["icon_name"].(string)
		filename, err := repositoryFile(root, "icons", name)
		if err != nil {
			return response, err
		}
		difference, err := fileDifference(ctx, filename, icon)
		if err != nil {
			return plugin.ReconcileResponse{}, err
		}
		if difference != "" {
			transfers = append(transfers, repositoryTransfer(plugin.UploadIcon, name, filename, difference, old["icon_hash"], icon))
		}
	}
	var retired []item
	if keep := destination.Retention; keep != nil {
		retired, err = retirements(root, item{pkginfoPath, desired}, items, others[min(keep.Keep-1, len(others)):], request)
		if err != nil {
			return response, err
		}
	}
	catalogs, err := catalogChanges(root, old, desired, retired)
	if err != nil {
		return plugin.ReconcileResponse{}, err
	}
	publication := plugin.ReconcileResponse{Metadata: response.Metadata, Origins: origins, Version: want.version, Fields: fieldChanges(previous, desired, cleared)}
	publication.Previous, _ = previous["version"].(string)
	for _, name := range slices.Sorted(maps.Keys(catalogs)) {
		publication.Repairs = append(publication.Repairs, "catalog "+name)
	}
	for _, pending := range transfers {
		publication.Uploads = append(publication.Uploads, pending.upload)
	}
	if request.Method != "apply" {
		for _, old := range retired {
			publication.Removed = append(publication.Removed, old.displayVersion())
		}
		return publication, nil
	}
	// Apply reports each write as it completes, so a failed apply returns only
	// what it published.
	response.Origins = origins
	if contentNeeded && request.Artifact.Path == "" {
		response.Content = &plugin.ContentRequest{Artifact: true}
		return response, nil
	}
	// No catalog references an installer before its complete bytes are available.
	for _, pending := range transfers {
		if err := publishContent(ctx, pending.path, pending.artifact); err != nil {
			return response, err
		}
		response.Uploads = append(response.Uploads, pending.upload)
	}
	for _, name := range slices.Sorted(maps.Keys(catalogs)) {
		data, err := plist.MarshalIndent(catalogs[name], plist.XMLFormat, "  ")
		if err != nil {
			return response, err
		}
		if err := fileio.Write(filepath.Join(root, "catalogs", name), data, 0o644); err != nil {
			return response, err
		}
		response.Repairs = append(response.Repairs, "catalog "+name)
	}
	// Keep the previous catalog membership until every catalog is published, so a
	// retry after interruption still knows which old catalogs require removal.
	if hashValue(old) != hashValue(desired) {
		data, err := plist.MarshalIndent(desired, plist.XMLFormat, "  ")
		if err != nil {
			return response, err
		}
		if err := fileio.Write(filepath.Join(root, filepath.FromSlash(pkginfoPath)), data, 0o644); err != nil {
			return response, err
		}
	}
	response.Version, response.Previous, response.Fields = publication.Version, publication.Previous, publication.Fields
	err = prune(ctx, root, retired, &response)
	return response, err
}

func affectedCatalogs(old, desired map[string]any) map[string]bool {
	names := map[string]bool{"all": true}
	for _, item := range []map[string]any{old, desired} {
		for _, name := range catalogNames(item) {
			names[name] = true
		}
	}
	return names
}

func catalogChanges(root string, old, desired map[string]any, retired []item) (map[string][]map[string]any, error) {
	names := affectedCatalogs(old, desired)
	for _, pkg := range retired {
		for _, name := range catalogNames(pkg.document) {
			names[name] = true
		}
	}
	changes := map[string][]map[string]any{}
	for name := range names {
		if name == "" || !filepath.IsLocal(name) || strings.ContainsAny(name, "/\\:") {
			return nil, fmt.Errorf("unsafe catalog name %q", name)
		}
		var existing []map[string]any
		filename, err := repositoryFile(root, "catalogs", name)
		if err != nil {
			return nil, err
		}
		data, err := os.ReadFile(filename)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		if err == nil {
			if len(data) > 32<<20 {
				return nil, errors.New("catalog exceeds 32 MiB")
			}
			if _, err := plist.Unmarshal(data, &existing); err != nil {
				return nil, err
			}
		}
		var merged []map[string]any
		for _, entry := range existing {
			if sameItem(entry, old) || sameItem(entry, desired) || slices.ContainsFunc(retired, func(pkg item) bool { return sameItem(entry, pkg.document) }) {
				continue
			}
			merged = append(merged, entry)
		}
		include := desired != nil && name == "all"
		for _, catalog := range catalogNames(desired) {
			if catalog == name {
				include = true
			}
		}
		if include {
			merged = append(merged, catalogEntry(desired))
		}
		if merged == nil {
			merged = []map[string]any{}
		}
		// Variants share a name and version, so their architectures settle the order.
		key := func(entry map[string]any) string {
			return fmt.Sprint(entry["name"]) + "/" + fmt.Sprint(entry["version"]) + "/" + strings.Join(sortedStrings(entry["supported_architectures"]), ",")
		}
		sort.SliceStable(merged, func(i, j int) bool { return key(merged[i]) < key(merged[j]) })
		if hashValue(existing) != hashValue(merged) {
			changes[name] = merged
		}
	}
	return changes, nil
}

// sameItem compares the identity Munki itself gives an item.
func sameItem(a, b map[string]any) bool {
	return a != nil && b != nil && a["name"] == b["name"] && a["version"] == b["version"] && slices.Equal(sortedStrings(a["supported_architectures"]), sortedStrings(b["supported_architectures"]))
}

// catalogEntry omits what makecatalogs omits: administrator notes and private keys.
func catalogEntry(pkginfo map[string]any) map[string]any {
	entry := make(map[string]any, len(pkginfo))
	for key, value := range pkginfo {
		if key != "notes" && !strings.HasPrefix(key, "_") {
			entry[key] = value
		}
	}
	return entry
}
func catalogNames(item map[string]any) []string {
	var result []string
	switch values := item["catalogs"].(type) {
	case []any:
		for _, value := range values {
			if name, ok := value.(string); ok {
				result = append(result, name)
			}
		}
	case []string:
		result = values
	}
	return result
}
func raw(value any) json.RawMessage { data, _ := json.Marshal(value); return data }

// fileDifference is empty when the repository already holds the artifact.
func fileDifference(ctx context.Context, path string, artifact plugin.Artifact) (string, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return "file missing from repository", nil
	}
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "repository entry is not a regular file", nil
	}
	if info.Size() != artifact.Size {
		return "repository file size differs", nil
	}
	h := sha256.New()
	if _, err := io.Copy(h, fileio.Reader{Context: ctx, Reader: f}); err != nil {
		return "", err
	}
	if hex.EncodeToString(h.Sum(nil)) != artifact.SHA256 {
		return "repository file digest differs", nil
	}
	return "", nil
}

func publishContent(ctx context.Context, path string, artifact plugin.Artifact) (err error) {
	done := plugin.Stage(ctx, "Copying Munki installer", plugin.Detail(filepath.Base(path)))
	defer func() { done(err) }()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".stemma-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	source, err := os.Open(artifact.Path)
	if err != nil {
		_ = f.Close()
		return err
	}
	defer func() { _ = source.Close() }()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(plugin.ProgressReader(ctx, fileio.Reader{Context: ctx, Reader: source}, artifact.Size), artifact.Size+1))
	if err == nil && (n != artifact.Size || hex.EncodeToString(h.Sum(nil)) != artifact.SHA256) {
		err = errors.New("leased artifact changed before publication")
	}
	if err == nil {
		err = f.Chmod(0o644)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
