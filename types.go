package smtpsdk

import "encoding/json"

type APIResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

type Credential struct {
	ID           int64  `json:"id"`
	UserSMTPGUID string `json:"user_smtp_guid"`
	Username     string `json:"username"`
	CreatedAt    int64  `json:"created_at"`
	ModifiedAt   int64  `json:"modified_at"`
}

type CredentialCreateRequest struct {
	Username string `json:"username"`
}

type CredentialCreateResponse struct {
	APIResponse
	Data struct {
		Credential   Credential  `json:"credential"`
		Password     string      `json:"password"`
		RemoteSynced bool        `json:"remote_synced"`
		StrengthInfo interface{} `json:"strength_info"`
	} `json:"data"`
}

type CredentialListResponse struct {
	APIResponse
	Data   []Credential `json:"data"`
	Domain string       `json:"domain"`
}

type CredentialResetPasswordResponse struct {
	APIResponse
	Data struct {
		Credential   Credential  `json:"credential"`
		NewPassword  string      `json:"new_password"`
		StrengthInfo interface{} `json:"strength_info"`
		RemoteSynced bool        `json:"remote_synced"`
	} `json:"data"`
}

type Domain struct {
	ID                 int64   `json:"id"`
	Domain             string  `json:"domain"`
	TracklinkDomain    string  `json:"tracklink_domain"`
	TracklinkVerified  bool    `json:"tracklink_domain_is_verified"`
	AuthVerified       bool    `json:"auth_domain_is_verified"`
	DNSSelector        string  `json:"dns_selector"`
	VerificationCode   string  `json:"verification_code"`
	DNSRecord          string  `json:"dns_record"`
	DNSSelectorEd25519 *string `json:"dns_selector_ed25519"`
	DNSRecordEd25519   *string `json:"dns_record_ed25519"`
	ClickTrack         bool    `json:"click_track"`
	OpenTrack          bool    `json:"open_track"`
	UnsubTrack         bool    `json:"unsub_track"`
	IsVerified         bool    `json:"is_verified"`
	Status             bool    `json:"status"`
	CreatedAt          int64   `json:"created_at"`
	ModifiedAt         int64   `json:"modified_at"`
	SPFRecord          string  `json:"spf_record"`
}

type DomainCreateRequest struct {
	Domain        string `json:"domain"`
	DKIMKeyLength int    `json:"dkim_key_length"`
}

type DomainCreateResponse struct {
	APIResponse
	Data struct {
		Domain           string `json:"domain"`
		VerificationCode string `json:"verification_code"`
	} `json:"data"`
}

type DomainListResponse struct {
	APIResponse
	Data       []Domain   `json:"data"`
	Pagination Pagination `json:"pagination"`
}

type DomainUpdateRequest struct {
	OpenTrack  *bool `json:"open_track,omitempty"`
	ClickTrack *bool `json:"click_track,omitempty"`
	UnsubTrack *bool `json:"unsub_track,omitempty"`
}

type DomainUpdateResponse struct {
	APIResponse
	Data struct {
		OpenTrack  bool `json:"open_track"`
		ClickTrack bool `json:"click_track"`
		UnsubTrack bool `json:"unsub_track"`
	} `json:"data"`
}

type AuthDomainSetupRequest struct {
	AuthDomain    string `json:"auth_domain,omitempty"`
	DKIMKeyLength int    `json:"dkim_key_length"`
}

type AuthDomainSetupResponse struct {
	APIResponse
	Data struct {
		AuthDomain string `json:"auth_domain"`
	} `json:"data"`
}

type DNSVerificationResponse struct {
	Records struct {
		DKIM      bool `json:"dkim"`
		SPF       bool `json:"spf"`
		Ownership bool `json:"ownership"`
		MX        bool `json:"mx"`
		A         bool `json:"a"`
		Dmarc     bool `json:"dmarc"`
	} `json:"records"`
}

type AuthDomainVerificationResponse struct {
	Records struct {
		AuthDKIM bool `json:"auth_dkim"`
		AuthSPF  bool `json:"auth_spf"`
		AuthMX   bool `json:"auth_mx"`
	} `json:"records"`
}

type TracklinkSetupRequest struct {
	TrackingDomain string `json:"tracking_domain"`
}

type TracklinkSetupResponse struct {
	APIResponse
	Data struct {
		TrackingDomain string `json:"tracking_domain"`
	} `json:"data"`
}

type TracklinkVerificationResponse struct {
	Records struct {
		CNAME          bool   `json:"cname"`
		TrackingDomain string `json:"tracking_domain"`
	} `json:"records"`
}

type Ed25519StatusResponse struct {
	APIResponse
	Data struct {
		Configured bool    `json:"configured"`
		Selector   *string `json:"selector"`
		Record     *string `json:"record"`
	} `json:"data"`
}

type Ed25519GenerateResponse struct {
	APIResponse
	Data struct {
		Selector string `json:"selector"`
		Record   string `json:"record"`
	} `json:"data"`
}

type RSAKeyRegenerateRequest struct {
	DKIMKeyLength *int `json:"dkim_key_length,omitempty"`
}

type RSAKeyRegenerateResponse struct {
	APIResponse
	Data struct {
		Domain    string `json:"domain"`
		Selector  string `json:"selector"`
		DNSRecord string `json:"dns_record"`
		KeyLength int    `json:"key_length"`
	} `json:"data"`
}

type VerificationCodeRegenerateResponse struct {
	APIResponse
	Data struct {
		Domain           string `json:"domain"`
		VerificationCode string `json:"verification_code"`
	} `json:"data"`
}

type Pagination struct {
	Total  int `json:"total"`
	Page   int `json:"page"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type EmailValidationRequest struct {
	Email string `json:"email"`
}

type EmailValidationResult struct {
	Email         string   `json:"email"`
	IsValid       bool     `json:"is_valid"`
	Error         *string  `json:"error"`
	Warnings      []string `json:"warnings"`
	Cached        bool     `json:"cached"`
	ValidatedAt   string   `json:"validated_at"`
	IsSpamtrap    bool     `json:"is_spamtrap"`
	SpamtrapScore float64  `json:"spamtrap_score"`
}

type EmailValidationResponse struct {
	APIResponse
	Data EmailValidationResult `json:"data"`
}

type EmailValidationBatchRequest struct {
	Emails []string `json:"emails"`
}

type EmailValidationBatchSummary struct {
	Total     int `json:"total"`
	Valid     int `json:"valid"`
	Invalid   int `json:"invalid"`
	Cached    int `json:"cached"`
	Validated int `json:"validated"`
}

type EmailValidationBatchResult struct {
	Results []EmailValidationResult     `json:"results"`
	Summary EmailValidationBatchSummary `json:"summary"`
}

type EmailValidationBatchResponse struct {
	APIResponse
	Data EmailValidationBatchResult `json:"data"`
}

type MessageSendRequest struct {
	From              string      `json:"from"`
	FromName          string      `json:"from_name,omitempty"`
	To                interface{} `json:"to"`
	Subject           string      `json:"subject"`
	Text              string      `json:"text"`
	HTML              string      `json:"html,omitempty"`
	Headers           interface{} `json:"headers,omitempty"`
	ReplyTo           string      `json:"reply_to,omitempty"`
	Attachments       interface{} `json:"attachments,omitempty"`
	AttachmentOptions string      `json:"attachment_options,omitempty"`
}

// MessageRecipient is the per-recipient delivery identifier returned when an
// email is accepted for sending. The same GUID is also sent as the
// X-Message-Guid header on each email for delivery tracking and log correlation.
type MessageRecipient struct {
	To          string `json:"to"`
	MessageGUID string `json:"message_guid"`
}

type MessageSendResponse struct {
	APIResponse
	Message  string             `json:"message"`
	Messages []MessageRecipient `json:"messages,omitempty"`
}

type MessageTemplateRequest struct {
	TemplateGUID      string      `json:"template_guid"`
	To                interface{} `json:"to"`
	From              string      `json:"from,omitempty"`
	FromName          string      `json:"from_name,omitempty"`
	Variables         interface{} `json:"variables,omitempty"`
	Headers           interface{} `json:"headers,omitempty"`
	ReplyTo           string      `json:"reply_to,omitempty"`
	Attachments       interface{} `json:"attachments,omitempty"`
	AttachmentOptions string      `json:"attachment_options,omitempty"`
}

type MessageTemplateResponse struct {
	APIResponse
	Message      string             `json:"message"`
	TemplateGUID string             `json:"template_guid,omitempty"`
	TemplateName string             `json:"template_name,omitempty"`
	Messages     []MessageRecipient `json:"messages,omitempty"`
}

type LogEntry struct {
	ID             string `json:"id"`
	UserGUID       string `json:"user_guid"`
	UserDomainGUID string `json:"user_domain_guid"`
	EventType      string `json:"event_type"`
	MessageGUID    string `json:"message_guid"`
	Timestamp      int64  `json:"timestamp"`
}

const (
	LogEventTypeQueued        = "queued"
	LogEventTypeSend          = "send"
	LogEventTypeDelivered     = "delivered"
	LogEventTypeBounced       = "bounced"
	LogEventTypeFailed        = "failed"
	LogEventTypeOpened        = "opened"
	LogEventTypeClicked       = "clicked"
	LogEventTypeUnsubscribed  = "unsubscribed"
	LogEventTypeTemporaryFail = "temporary_fail"
	LogEventTypePermanentFail = "permanent_fail"
	LogEventTypeDeferred      = "deferred"
)

var LogEventTypes = []string{
	LogEventTypeQueued,
	LogEventTypeSend,
	LogEventTypeDelivered,
	LogEventTypeBounced,
	LogEventTypeFailed,
	LogEventTypeOpened,
	LogEventTypeClicked,
	LogEventTypeUnsubscribed,
	LogEventTypeTemporaryFail,
	LogEventTypePermanentFail,
	LogEventTypeDeferred,
}

func IsValidLogEventType(eventType string) bool {
	for _, et := range LogEventTypes {
		if et == eventType {
			return true
		}
	}
	return false
}

type LogListResponse struct {
	Data       []LogEntry `json:"data"`
	Count      int        `json:"count"`
	Offset     int        `json:"offset"`
	Limit      int        `json:"limit"`
	Pagination struct {
		Total       int `json:"total"`
		PerPage     int `json:"per_page"`
		CurrentPage int `json:"current_page"`
		LastPage    int `json:"last_page"`
	} `json:"pagination"`
}

type LogMessageResponse struct {
	Data []LogEntry `json:"data"`
}

type QuotaWindow struct {
	Limit     int    `json:"limit"`
	Used      int    `json:"used"`
	Remaining *int   `json:"remaining"`
	ResetAt   string `json:"reset_at"`
}

type Quota struct {
	CurrentQuota    int          `json:"current_quota"`
	MaxQuota        int          `json:"max_quota"`
	UsagePercentage float64      `json:"usage_percentage"`
	BillingMode     string       `json:"billing_mode"`
	Configured      bool         `json:"configured"`
	Hourly          *QuotaWindow `json:"hourly"`
	Daily           *QuotaWindow `json:"daily"`
}

type QuotaResponse struct {
	APIResponse
	Data Quota `json:"data"`
}

type Suppression struct {
	ID            int64   `json:"id"`
	Type          string  `json:"type"`
	RecipientType string  `json:"recipient_type"`
	Recipient     string  `json:"recipient"`
	Tags          *string `json:"tags"`
	Description   *string `json:"description"`
	Source        *string `json:"source"`
	CreatedAt     int64   `json:"created_at"`
}

type SuppressionListResponse struct {
	APIResponse
	Data       []Suppression `json:"data"`
	Pagination interface{}   `json:"pagination,omitempty"`
	Filters    interface{}   `json:"filters,omitempty"`
}

type WhitelistCreateRequest struct {
	Recipient     string `json:"recipient"`
	RecipientType string `json:"recipient_type"`
	Description   string `json:"description,omitempty"`
}

type WhitelistCreateResponse struct {
	APIResponse
	Data Suppression `json:"data"`
}

type SuppressionDeleteRequest struct {
	IDs []int `json:"ids"`
}

type SuppressionDeleteResponse struct {
	APIResponse
	Message      string `json:"message"`
	DeletedCount int    `json:"deleted_count"`
}

type Webhook struct {
	WebhookGUID    string `json:"webhook_guid"`
	UserGUID       string `json:"user_guid"`
	UserDomainGUID string `json:"user_domain_guid"`
	UserSMTPGUID   string `json:"user_smtp_guid"`
	Type           string `json:"type"`
	URL            string `json:"url"`
	IsDeleted      bool   `json:"is_deleted"`
	CreatedAt      int64  `json:"created_at"`
	ModifiedAt     int64  `json:"modified_at"`
}

type WebhookCreateRequest struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type WebhookCreateResponse struct {
	APIResponse
	Message string  `json:"message"`
	Data    Webhook `json:"data"`
}

type WebhookUpdateRequest struct {
	Type *string `json:"type,omitempty"`
	URL  *string `json:"url,omitempty"`
}

type WebhookUpdateResponse struct {
	APIResponse
	Message string  `json:"message"`
	Data    Webhook `json:"data"`
}

type WebhookListResponse struct {
	APIResponse
	Data  []Webhook `json:"data"`
	Count int       `json:"count"`
}

type WebhookTestRequest struct {
	URL       string `json:"url"`
	EventType string `json:"event_type"`
}

type WebhookTestResponse struct {
	APIResponse
	Message string `json:"message"`
	Data    struct {
		URL            string `json:"url"`
		EventType      string `json:"event_type"`
		ResponseStatus int    `json:"response_status"`
		ResponseTime   int    `json:"response_time"`
	} `json:"data"`
}

// DomainAPIKey describes the API key configured for a domain. The secret itself
// is only ever returned when the key is generated.
type DomainAPIKey struct {
	HasKey          bool     `json:"has_key"`
	APIKeyPrefix    *string  `json:"api_key_prefix"`
	APIScopes       []string `json:"api_scopes"`
	FullAccess      bool     `json:"full_access"`
	AvailableScopes []string `json:"available_scopes"`
}

// DomainAPIKeyResponse is returned when reading the API key status of a domain.
type DomainAPIKeyResponse struct {
	APIResponse
	Data DomainAPIKey `json:"data"`
}

// DomainAPIKeyGenerateRequest generates a domain API key. Omit Scopes (or pass
// a nil pointer) to keep the legacy unrestricted key; pass a pointer to an empty
// slice to create a key that can authenticate but is denied every scoped endpoint.
type DomainAPIKeyGenerateRequest struct {
	Scopes *[]string `json:"scopes,omitempty"`
}

// DomainAPIKeyGenerateResponse carries the only copy of the generated secret.
type DomainAPIKeyGenerateResponse struct {
	APIResponse
	APIKey    string    `json:"api_key"`
	APISecret string    `json:"api_secret"`
	APIScopes *[]string `json:"api_scopes"`
}

// DomainAPIKeyScopesRequest replaces the scopes of a domain API key. A nil
// Scopes pointer restores unrestricted access.
type DomainAPIKeyScopesRequest struct {
	Scopes *[]string `json:"scopes,omitempty"`
}

// DomainAPIKeyScopesResponse is returned after the scopes are replaced.
type DomainAPIKeyScopesResponse struct {
	APIResponse
	APIScopes *[]string `json:"api_scopes"`
}

// UserAPIToken describes an additional API token of the authenticated user. The
// secret is only ever returned when the token is created or regenerated.
type UserAPIToken struct {
	ID               int64    `json:"id"`
	Name             string   `json:"name"`
	TokenPrefix      string   `json:"token_prefix"`
	Scopes           []string `json:"scopes"`
	Domains          []string `json:"domains"`
	FullDomainAccess bool     `json:"full_domain_access"`
	FullAccess       bool     `json:"full_access"`
	IsActive         bool     `json:"is_active"`
	ExpiresAt        *string  `json:"expires_at"`
	LastUsedAt       *string  `json:"last_used_at"`
	AvailableScopes  []string `json:"available_scopes"`
}

// UserAPITokenCreateRequest creates a user API token. Name is required. Omit
// Scopes/Domains (nil pointers) for an unrestricted token that may use every
// domain of the user.
type UserAPITokenCreateRequest struct {
	Name      string    `json:"name"`
	Scopes    *[]string `json:"scopes,omitempty"`
	Domains   *[]string `json:"domains,omitempty"`
	ExpiresAt *string   `json:"expires_at,omitempty"`
}

// UserAPITokenCreateResponse carries the only copy of the new token secret.
type UserAPITokenCreateResponse struct {
	APIResponse
	Token string       `json:"token"`
	Data  UserAPIToken `json:"data"`
}

// UserAPITokenListResponse lists the user API tokens without secrets.
type UserAPITokenListResponse struct {
	APIResponse
	Data []UserAPIToken `json:"data"`
}

// UserAPITokenRegenerateResponse carries the only copy of the rotated secret.
type UserAPITokenRegenerateResponse struct {
	APIResponse
	Token string       `json:"token"`
	Data  UserAPIToken `json:"data"`
}

// UserAPITokenScopesRequest replaces the scopes and/or domain allowlist of a
// token. A nil Scopes pointer restores unrestricted access; a nil Domains
// pointer leaves the allowlist unchanged.
type UserAPITokenScopesRequest struct {
	Scopes  *[]string `json:"scopes,omitempty"`
	Domains *[]string `json:"domains,omitempty"`
}

// UserAPITokenScopesResponse is returned after the scopes are replaced.
type UserAPITokenScopesResponse struct {
	APIResponse
	Data UserAPIToken `json:"data"`
}

// UserAPITokenRevokeResponse is returned when a token is revoked.
type UserAPITokenRevokeResponse struct {
	APIResponse
}

type Headers map[string]string

func (h Headers) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string(h))
}

func (h *Headers) UnmarshalJSON(data []byte) error {
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	*h = Headers(m)
	return nil
}
