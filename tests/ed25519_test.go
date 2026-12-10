package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	smtpsdk "github.com/kirimemail/kirimemail-smtp-go-sdk"
)

func TestEd25519StatusUsesDomainPath(t *testing.T) {
	var gotMethod, gotPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"configured":true,"selector":"trx_ke-ed25519","record":"v=DKIM1; k=ed25519; p=abc"}}`))
	}))
	defer server.Close()

	client := smtpsdk.NewClient("user", "token", smtpsdk.WithBaseURL(server.URL))
	result, err := client.Domains().GetEd25519Status("example.com")
	if err != nil {
		t.Fatalf("GetEd25519Status() error = %v", err)
	}

	if gotMethod != http.MethodGet || gotPath != "/api/domains/example.com/ed25519" {
		t.Errorf("request = %s %s, want GET /api/domains/example.com/ed25519", gotMethod, gotPath)
	}
	if !result.Data.Configured {
		t.Error("Configured = false, want true")
	}
	if result.Data.Selector == nil || *result.Data.Selector != "trx_ke-ed25519" {
		t.Errorf("Selector = %v, want trx_ke-ed25519", result.Data.Selector)
	}
	if result.Data.Record == nil || *result.Data.Record != "v=DKIM1; k=ed25519; p=abc" {
		t.Errorf("Record = %v, want the TXT record", result.Data.Record)
	}
}

func TestEd25519StatusUnconfiguredLeavesNulls(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"configured":false,"selector":null,"record":null}}`))
	}))
	defer server.Close()

	client := smtpsdk.NewClient("user", "token", smtpsdk.WithBaseURL(server.URL))
	result, err := client.Domains().GetEd25519Status("example.com")
	if err != nil {
		t.Fatalf("GetEd25519Status() error = %v", err)
	}

	if result.Data.Configured {
		t.Error("Configured = true, want false")
	}
	if result.Data.Selector != nil {
		t.Errorf("Selector = %v, want nil", *result.Data.Selector)
	}
	if result.Data.Record != nil {
		t.Errorf("Record = %v, want nil", *result.Data.Record)
	}
}

func TestGenerateEd25519KeysPostsToDomain(t *testing.T) {
	var gotMethod, gotPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"success":true,"message":"ed25519 DKIM key ready.","data":{"selector":"trx_ke-ed25519","record":"v=DKIM1; k=ed25519; p=abc"}}`))
	}))
	defer server.Close()

	client := smtpsdk.NewClient("user", "token", smtpsdk.WithBaseURL(server.URL))
	result, err := client.Domains().GenerateEd25519Keys("example.com")
	if err != nil {
		t.Fatalf("GenerateEd25519Keys() error = %v", err)
	}

	if gotMethod != http.MethodPost || gotPath != "/api/domains/example.com/ed25519" {
		t.Errorf("request = %s %s, want POST /api/domains/example.com/ed25519", gotMethod, gotPath)
	}
	if result.Message != "ed25519 DKIM key ready." {
		t.Errorf("Message = %q, want ed25519 DKIM key ready.", result.Message)
	}
	if result.Data.Selector != "trx_ke-ed25519" {
		t.Errorf("Selector = %q, want trx_ke-ed25519", result.Data.Selector)
	}
	if result.Data.Record != "v=DKIM1; k=ed25519; p=abc" {
		t.Errorf("Record = %q, want the TXT record", result.Data.Record)
	}
}
