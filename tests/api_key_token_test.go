package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	smtpsdk "github.com/kirimemail/kirimemail-smtp-go-sdk"
)

func TestAPIKeysServiceUsesDomainPath(t *testing.T) {
	var gotMethod, gotPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"has_key":true,"api_key_prefix":"key_a1b2","api_scopes":["logs:read"],"full_access":false,"available_scopes":["messages:write","logs:read"]}}`))
	}))
	defer server.Close()

	client := smtpsdk.NewClient("user", "token", smtpsdk.WithBaseURL(server.URL))
	result, err := client.APIKeys().Get("example.com")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if gotMethod != http.MethodGet || gotPath != "/api/domains/example.com/api-key" {
		t.Errorf("request = %s %s, want GET /api/domains/example.com/api-key", gotMethod, gotPath)
	}
	if !result.Data.HasKey {
		t.Error("HasKey = false, want true")
	}
	if result.Data.APIKeyPrefix == nil || *result.Data.APIKeyPrefix != "key_a1b2" {
		t.Errorf("APIKeyPrefix = %v, want key_a1b2", result.Data.APIKeyPrefix)
	}
	if len(result.Data.APIScopes) != 1 || result.Data.APIScopes[0] != "logs:read" {
		t.Errorf("APIScopes = %v, want [logs:read]", result.Data.APIScopes)
	}
}

func TestAPIKeyGenerateResponseKeepsSecretTopLevel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"success":true,"message":"API key generated successfully","api_key":"key_abc","api_secret":"s3cret","api_scopes":null}`))
	}))
	defer server.Close()

	client := smtpsdk.NewClient("user", "token", smtpsdk.WithBaseURL(server.URL))
	result, err := client.APIKeys().Create("example.com", &smtpsdk.DomainAPIKeyGenerateRequest{})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if result.APIKey != "key_abc" {
		t.Errorf("APIKey = %v, want key_abc", result.APIKey)
	}
	if result.APISecret != "s3cret" {
		t.Errorf("APISecret = %v, want s3cret", result.APISecret)
	}
	if result.APIScopes != nil {
		t.Errorf("APIScopes = %v, want nil for unrestricted key", result.APIScopes)
	}
}

func TestAPIKeyScopesRequestDistinguishesOmitAndEmpty(t *testing.T) {
	// nil pointer must be omitted so the API keeps the legacy unrestricted key.
	omitted, err := json.Marshal(smtpsdk.DomainAPIKeyScopesRequest{})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if strings.Contains(string(omitted), "scopes") {
		t.Errorf("marshaled %s, want no scopes key when nil", omitted)
	}

	// pointer to an empty slice must serialize as [] to deny every scoped endpoint.
	empty := []string{}
	denied, err := json.Marshal(smtpsdk.DomainAPIKeyScopesRequest{Scopes: &empty})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if !strings.Contains(string(denied), `"scopes":[]`) {
		t.Errorf("marshaled %s, want scopes:[]", denied)
	}
}

func TestUserAPITokenLifecyclePaths(t *testing.T) {
	var calls []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodDelete:
			_, _ = w.Write([]byte(`{"success":true,"message":"API token revoked successfully"}`))
		case strings.HasSuffix(r.URL.Path, "/regenerate"):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success":true,"token":"ut_new","data":{"id":7,"name":"CI deploy key","token_prefix":"ut_a1b2c3","is_active":true}}`))
		default:
			_, _ = w.Write([]byte(`{"success":true,"token":"ut_abc","data":{"id":7,"name":"CI deploy key","token_prefix":"ut_a1b2c3","is_active":true,"full_access":false}}`))
		}
	}))
	defer server.Close()

	client := smtpsdk.NewClient("user", "token", smtpsdk.WithBaseURL(server.URL))

	created, err := client.User().CreateAPIToken(smtpsdk.UserAPITokenCreateRequest{Name: "CI deploy key"})
	if err != nil {
		t.Fatalf("CreateAPIToken() error = %v", err)
	}
	if created.Token != "ut_abc" || created.Data.ID != 7 {
		t.Errorf("created = %+v, want token ut_abc for id 7", created)
	}

	regenerated, err := client.User().RegenerateAPIToken(7)
	if err != nil {
		t.Fatalf("RegenerateAPIToken() error = %v", err)
	}
	if regenerated.Token != "ut_new" {
		t.Errorf("Token = %v, want ut_new", regenerated.Token)
	}

	if err := client.User().RevokeAPIToken(7); err != nil {
		t.Fatalf("RevokeAPIToken() error = %v", err)
	}

	want := []string{
		"POST /api/user/api-tokens",
		"POST /api/user/api-tokens/7/regenerate",
		"DELETE /api/user/api-tokens/7",
	}
	if len(calls) != len(want) {
		t.Fatalf("calls = %v, want %v", calls, want)
	}
	for i := range want {
		if calls[i] != want[i] {
			t.Errorf("call %d = %s, want %s", i, calls[i], want[i])
		}
	}
}

func TestUserAPITokenListDecodesNullables(t *testing.T) {
	payload := `{"success":true,"data":[{"id":1,"name":"CI","token_prefix":"ut_a1","scopes":null,"domains":["example.com"],"full_domain_access":false,"full_access":false,"is_active":true,"expires_at":null,"last_used_at":"2026-12-01T10:00:00+00:00","available_scopes":["logs:read","messages:write"]}]}`

	var result smtpsdk.UserAPITokenListResponse
	if err := json.Unmarshal([]byte(payload), &result); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if len(result.Data) != 1 {
		t.Fatalf("Data length = %d, want 1", len(result.Data))
	}
	token := result.Data[0]
	if token.Scopes != nil {
		t.Errorf("Scopes = %v, want nil for unrestricted token", token.Scopes)
	}
	if token.Domains == nil || token.Domains[0] != "example.com" {
		t.Errorf("Domains = %v, want [example.com]", token.Domains)
	}
	if token.ExpiresAt != nil {
		t.Errorf("ExpiresAt = %v, want nil", token.ExpiresAt)
	}
	if token.LastUsedAt == nil {
		t.Error("LastUsedAt = nil, want timestamp")
	}
}
