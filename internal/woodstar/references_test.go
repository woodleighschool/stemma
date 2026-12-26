package woodstar

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/woodleighschool/stemma/internal/woodstar/api"
	"github.com/woodleighschool/stemma/plugin"
)

func TestValidationAcceptsResourceReferences(t *testing.T) {
	request := plugin.ReconcileRequest[api.Config]{Method: "validate", Identity: plugin.Identity{Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "example"}}, Config: api.Config{URL: "https://woodstar.test", APIKey: "synthetic-key"}}
	setPkginfo(t, &request, `{"name":"Example","version":"1.0","installer_type":"nopkg","requires":["Rosetta",{"resource":{"kind":"MacSoftware","name":"office"},"version":"16.1"}],"update_for":[{"resource":{"kind":"MacSoftware","name":"office"}}]}`)
	_, err := new(Destination).Handle(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range []string{`{"software":"office"}`, `{"resource":{"name":"office"}}`, `{"resource":{"kind":"MacSoftware","name":"office","output":"installer"}}`, `{"name":"Rosetta"}`, `{"resource":{"kind":"MacSoftware","name":""}}`, `{"resource":{"kind":"MacSoftware","name":"example"}}`, `{"resource":{"kind":"MacSoftware","name":"office"},"version":1}`} {
		t.Run(entry, func(t *testing.T) {
			invalid := request
			setPkginfo(t, &invalid, `{"name":"Example","version":"1.0","installer_type":"nopkg","requires":[`+entry+`]}`)
			if _, err := new(Destination).Handle(t.Context(), invalid); err == nil || !strings.Contains(err.Error(), "requires reference") {
				t.Fatalf("accepted %s: %v", entry, err)
			}
		})
	}
}

func TestPlanLinksResourceReferencesThroughPeers(t *testing.T) {
	// The repository's search is a substring match, so a name also finds its neighbours.
	titles := map[int64]string{7: "Rosetta", 8: "office", 9: "Rosetta 2 Updater"}
	var writes atomic.Int32
	connection, _ := serveAPI(t, http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet {
			writes.Add(1)
			http.Error(response, "unexpected write", http.StatusBadRequest)
			return
		}
		response.Header().Set("Content-Type", "application/json")
		id, _ := strconv.ParseInt(strings.TrimPrefix(request.URL.Path, "/api/munki/software/"), 10, 64)
		switch {
		case request.URL.Path == "/api/munki/software":
			items := []any{}
			for _, id := range []int64{9, 8, 7} {
				if matches(titles[id], request.URL.Query().Get("q")) {
					items = append(items, map[string]any{"id": id, "name": titles[id]})
				}
			}
			_ = json.NewEncoder(response).Encode(map[string]any{"items": items, "count": len(items)})
		case titles[id] != "":
			items := []any{}
			if id == 7 {
				items = append(items, map[string]any{"id": 70, "version": "1.0", "software": map[string]any{"id": 7, "name": "Rosetta"}})
			}
			_ = json.NewEncoder(response).Encode(map[string]any{"id": id, "name": titles[id], "packages": items})
		default:
			http.NotFound(response, request)
		}
	}))
	request := plugin.ReconcileRequest[api.Config]{
		Method:   "plan",
		Identity: plugin.Identity{Project: "fixture", Resource: plugin.ResourceReference{Kind: "MacSoftware", Name: "example"}, Destination: "woodstar"},
		Config:   connection,
		// A peer is found under the Munki name it declares here, normalized as its own
		// publication is, else under its own name.
		Peers: map[string]json.RawMessage{"stemma/v1alpha1/MacSoftware/rosetta": json.RawMessage(`{"pkginfo":{"name":" Rosetta "}}`), "stemma/v1alpha1/MacSoftware/office": json.RawMessage(`{"pkginfo":{"version":"16.1"}}`)},
	}
	setPkginfo(t, &request, `{"name":"Example","version":"1.0","installer_type":"nopkg","requires":["office",{"resource":{"kind":"MacSoftware","name":"rosetta"},"version":"1.0"}],"update_for":[{"resource":{"kind":"MacSoftware","name":"office"}}]}`)
	response, err := new(Destination).Handle(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	// The new package's relationships are named as Munki names the software
	// and package each one resolved to.
	want := []plugin.FieldChange{
		{Field: "pkginfo.requires", After: json.RawMessage(`["office","Rosetta--1.0"]`)},
		{Field: "pkginfo.update_for", After: json.RawMessage(`["office"]`)},
	}
	references := slices.DeleteFunc(slices.Clone(response.Fields), func(field plugin.FieldChange) bool {
		return field.Field != "pkginfo.requires" && field.Field != "pkginfo.update_for"
	})
	if response.Previous != "" || !reflect.DeepEqual(references, want) || writes.Load() != 0 {
		t.Fatalf("references not planned: previous=%q fields=%+v writes=%d", response.Previous, references, writes.Load())
	}
	for _, test := range []struct{ name, peer, want string }{
		{"resource without this destination", "", `resource stemma/v1alpha1/MacSoftware/rosetta does not publish to this destination`},
		{"resource not yet published", `{"pkginfo":{"name":"Rosetta 2"}}`, `resource stemma/v1alpha1/MacSoftware/rosetta is not published on this connection as "Rosetta 2"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			unlinked := request
			unlinked.Peers = map[string]json.RawMessage{"stemma/v1alpha1/MacSoftware/office": request.Peers["stemma/v1alpha1/MacSoftware/office"]}
			if test.peer != "" {
				unlinked.Peers["stemma/v1alpha1/MacSoftware/rosetta"] = json.RawMessage(test.peer)
			}
			if _, err := new(Destination).Handle(t.Context(), unlinked); err == nil || !strings.Contains(err.Error(), test.want) || writes.Load() != 0 {
				t.Fatalf("error=%v writes=%d", err, writes.Load())
			}
		})
	}
}
