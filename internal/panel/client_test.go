package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthHeadersUse1PanelTokenScheme(t *testing.T) {
	var gotToken, gotTimestamp string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotToken = r.Header.Get("1Panel-Token")
		gotTimestamp = r.Header.Get("1Panel-Timestamp")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":{"total":0,"items":[]}}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "secret")
	client.now = func() int64 { return 1710000000 }

	_, err := client.SearchCompose(1, 10, "")
	if err != nil {
		t.Fatalf("SearchCompose() error = %v", err)
	}
	if gotTimestamp != "1710000000" {
		t.Fatalf("timestamp = %q, want 1710000000", gotTimestamp)
	}
	if gotToken != "a60247a5b54812b084d2fb0a274ec359" {
		t.Fatalf("token = %q", gotToken)
	}
}

func TestCreateComposePostsExpectedPayload(t *testing.T) {
	var body string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/containers/compose" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		buf := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(buf)
		body = string(buf)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"message":"ok","data":null}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "secret")
	err := client.CreateCompose(ComposeCreate{Name: "nginx-test", From: "edit", File: "services:\n", Path: "/opt/test"})
	if err != nil {
		t.Fatalf("CreateCompose() error = %v", err)
	}
	for _, want := range []string{`"name":"nginx-test"`, `"from":"edit"`, `"file":"services:\n"`, `"path":"/opt/test"`} {
		if !contains(body, want) {
			t.Fatalf("body = %s, missing %s", body, want)
		}
	}
}

func contains(s, sub string) bool { return len(sub) == 0 || (len(s) >= len(sub) && (s == sub || contains(s[1:], sub) || s[:len(sub)] == sub)) }
