package inboxroad

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestResourcesAPI(t *testing.T) {
	type requestInfo struct {
		method, path, key, query string
		payload StringAnyMap
	}
	requests := make(chan requestInfo, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info := requestInfo{method: r.Method, path: r.URL.EscapedPath(), key: r.Header.Get("X-API-Key"), query: r.URL.RawQuery}
		if r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(&info.payload); err != nil {
				http.Error(w, "invalid JSON", http.StatusBadRequest)
				return
			}
		}
		requests <- info
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[]}`))
	}))
	defer server.Close()

	options := NewHTTPClientOptions().SetHostURL(server.URL + "/api/v1").SetAPIKey("test-key")
	api := NewInboxroad(NewHTTPClient(options)).Resources()
	assertRequest := func(response HTTPResponseInterface, err error, method, path, query string) requestInfo {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if !response.GetIsSuccess() || response.GetBody() != `{"results":[]}` {
			t.Fatalf("unexpected response: %s", response.GetBody())
		}
		got := <-requests
		if got.method != method || got.path != path || got.query != query || got.key != "test-key" {
			t.Fatalf("unexpected request: %+v", got)
		}
		return got
	}

	response, err := api.Bounces(url.Values{"page": {"2"}, "include_soft": {"1"}})
	assertRequest(response, err, http.MethodGet, "/api/v1/bounces", "include_soft=1&page=2")
	response, err = api.Complaints(nil)
	assertRequest(response, err, http.MethodGet, "/api/v1/fbl", "")
	response, err = api.ContactList("list/one")
	assertRequest(response, err, http.MethodGet, "/api/v2/contacts-lists/list%2Fone/", "")
	response, err = api.CreateContact("abc", StringAnyMap{"email": "alex@example.com"})
	got := assertRequest(response, err, http.MethodPost, "/api/v2/contacts-lists/abc/contacts/", "")
	if got.payload["email"] != "alex@example.com" {
		t.Fatalf("unexpected payload: %+v", got.payload)
	}
	response, err = api.EmailTemplates(url.Values{"categories": {"newsletters", "transactional"}})
	assertRequest(response, err, http.MethodGet, "/api/v2/email-templates/", "categories=newsletters&categories=transactional")
}
