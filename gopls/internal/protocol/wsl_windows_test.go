//go:build windows

package protocol_test

import (
	"encoding/json"
	"testing"

	"golang.org/x/tools/gopls/internal/protocol"
)

func TestWSLWorkspace(t *testing.T) {
	for _, tc := range []struct{ name, uri, path string }{
		{"root", "file://wsl.localhost/Ubuntu", `\\wsl.localhost\Ubuntu`},
		{"module", "file://wsl.localhost/Ubuntu-26.04/home/me/project/module-dir", `\\wsl.localhost\Ubuntu-26.04\home\me\project\module-dir`},
		{"escaping", "file://wsl.localhost/Ubuntu/my%20file%23%25.go", `\\wsl.localhost\Ubuntu\my file#%.go`},
		{"drive", "file:///C:/work/a.go", `C:\work\a.go`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u, err := protocol.ParseDocumentURI(tc.uri)
			if err != nil {
				t.Fatal(err)
			}
			if string(u) != tc.uri || u.Path() != tc.path {
				t.Errorf("parse %q => %q, %q", tc.uri, u, u.Path())
			}
			if got := protocol.URIFromPath(tc.path); string(got) != tc.uri {
				t.Errorf("encode => %q", got)
			}
		})
	}
}
func TestWSLConfigurationScope(t *testing.T) {
	const root = "file://wsl.localhost/Ubuntu-26.04/home/me/project"
	var params protocol.DidOpenTextDocumentParams
	if err := json.Unmarshal([]byte(`{"textDocument":{"uri":"`+root+`/module-dir/main.go","languageId":"go","version":1,"text":"package main"}}`), &params); err != nil {
		t.Fatal(err)
	}
	dir := params.TextDocument.URI.Dir().Clean()
	if got := string(dir.Dir()); got != root {
		t.Errorf("workspace = %q, want %q", got, root)
	}
	scope := string(dir)
	msg, err := json.Marshal(protocol.ConfigurationItem{ScopeURI: &scope})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"scopeUri":"` + root + `/module-dir"}`; string(msg) != want {
		t.Errorf("scope = %s, want %s", msg, want)
	}
}
