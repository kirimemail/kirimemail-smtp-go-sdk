package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	smtpsdk "github.com/kirimemail/kirimemail-smtp-go-sdk"
)

func TestRegenerateDKIMKeyPostsToDomain(t *testing.T) {
	var gotMethod, gotPath string
	var gotBody map[string]interface{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"message":"DKIM key regenerated.","data":{"domain":"example.com","selector":"trx_ke","dns_record":"v=DKIM1; k=rsa; p=abc","key_length":2048}}`))
	}))
	defer server.Close()

	length := 2048
	client := smtpsdk.NewClient("user", "token", smtpsdk.WithBaseURL(server.URL))
	result, err := client.Domains().RegenerateDKIMKey("example.com", smtpsdk.RSAKeyRegenerateRequest{DKIMKeyLength: &length})
	if err != nil {
		t.Fatalf("RegenerateDKIMKey() error = %v", err)
	}

	if gotMethod != http.MethodPost || gotPath != "/api/domains/example.com/rsa/generate" {
		t.Errorf("request = %s %s, want POST /api/domains/example.com/rsa/generate", gotMethod, gotPath)
	}
	if gotBody["dkim_key_length"] != float64(2048) {
		t.Errorf("body dkim_key_length = %v, want 2048", gotBody["dkim_key_length"])
	}
	if result.Data.KeyLength != 2048 || result.Data.Selector != "trx_ke" {
		t.Errorf("data = %+v, want selector trx_ke and key_length 2048", result.Data)
	}
}

func TestRegenerateVerificationCodePostsToDomain(t *testing.T) {
	var gotMethod, gotPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"message":"Verification code regenerated.","data":{"domain":"example.com","verification_code":"ke-new"}}`))
	}))
	defer server.Close()

	client := smtpsdk.NewClient("user", "token", smtpsdk.WithBaseURL(server.URL))
	result, err := client.Domains().RegenerateVerificationCode("example.com")
	if err != nil {
		t.Fatalf("RegenerateVerificationCode() error = %v", err)
	}

	if gotMethod != http.MethodPost || gotPath != "/api/domains/example.com/verification-code/generate" {
		t.Errorf("request = %s %s, want POST /api/domains/example.com/verification-code/generate", gotMethod, gotPath)
	}
	if result.Data.VerificationCode != "ke-new" {
		t.Errorf("VerificationCode = %q, want ke-new", result.Data.VerificationCode)
	}
}

func TestQuotaAllowanceFieldsDecode(t *testing.T) {
	var result smtpsdk.QuotaResponse
	payload := `{"success":true,"data":{"current_quota":850,"max_quota":1000,"usage_percentage":15,"billing_mode":"allowance","configured":true,"hourly":{"limit":100,"used":10,"remaining":null,"reset_at":"2026-01-01T00:00:00Z"},"daily":{"limit":1000,"used":100,"remaining":900,"reset_at":"2026-01-02T00:00:00Z"}}}`
	if err := json.Unmarshal([]byte(payload), &result); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if result.Data.BillingMode != "allowance" || !result.Data.Configured {
		t.Errorf("data = %+v, want allowance configured", result.Data)
	}
	if result.Data.Hourly == nil || result.Data.Hourly.Remaining != nil {
		t.Errorf("hourly = %+v, want remaining nil", result.Data.Hourly)
	}
	if result.Data.Daily == nil || *result.Data.Daily.Remaining != 900 {
		t.Errorf("daily = %+v, want remaining 900", result.Data.Daily)
	}
}
