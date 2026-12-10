# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.5.0] - 2026-12-10

### Added
- ed25519 DKIM support on the `Domains()` service
  - `GetEd25519Status(domain)` - Read whether a keypair exists, plus the selector and TXT record to publish
  - `GenerateEd25519Keys(domain)` - Generate (or return the existing) keypair, returning `selector` and `record`
- Types: `Ed25519StatusResponse`, `Ed25519GenerateResponse`

## [1.4.0] - 2026-12-02

### Added
- `APIKeys()` service for domain API keys: `Get()`, `Create()`, `UpdateScopes()`, `Revoke()`
- User API token management on the `User()` service: `ListAPITokens()`, `CreateAPIToken()`, `UpdateAPITokenScopes()`, `RegenerateAPIToken()`, `RevokeAPIToken()`
- Permission scope support (`messages:write`, `logs:read`) for domain API keys and user API tokens, including `available_scopes` discovery
- Domain allowlists and expiry timestamps for user API tokens
- Types: `DomainAPIKey`, `DomainAPIKeyResponse`, `DomainAPIKeyGenerateRequest`, `DomainAPIKeyGenerateResponse`, `DomainAPIKeyScopesRequest`, `DomainAPIKeyScopesResponse`, `UserAPIToken`, `UserAPITokenCreateRequest`, `UserAPITokenCreateResponse`, `UserAPITokenListResponse`, `UserAPITokenRegenerateResponse`, `UserAPITokenScopesRequest`, `UserAPITokenScopesResponse`, `UserAPITokenRevokeResponse`

### Changed
- `DNSVerificationResponse.Records` now reports `A` and `Dmarc` in addition to DKIM, SPF and MX; MX validation is optional
- DNS verification endpoints may now return `503` when the DNS lookup temporarily fails
- Adding a domain may now return `409 DomainConflict`

### Fixed
- Empty-string wrapper key removed from the `MessageValidationError` schema

## [1.3.0] - 2026-03-29

### Added
- `event_type` filter parameter for log retrieval (`Get()`, `Stream()`)
- `tags` filter parameter for log retrieval with partial match support
- `subject` filter parameter for log retrieval with partial match
- `GetByEventType()` helper method to filter logs by event type
- `GetByTags()` helper method to filter logs by tags
- Event type constants: `LogEventTypeQueued`, `LogEventTypeSend`, `LogEventTypeDelivered`, `LogEventTypeBounced`, `LogEventTypeFailed`, `LogEventTypeOpened`, `LogEventTypeClicked`, `LogEventTypeUnsubscribed`, `LogEventTypeTemporaryFail`, `LogEventTypePermanentFail`, `LogEventTypeDeferred`
- `IsValidLogEventType()` validation function

### Changed
- `Get()` method signature updated to include new filter parameters
- `Stream()` method signature updated to include new filter parameters

### Fixed
- None

### Deprecated
- None

## [1.0.0] - 2024-01-01

### Added
- Initial release with full API support
- Domain management (list, create, update, delete)
- Credential management (list, create, get, delete, reset password)
- Email sending (send, send with attachments, send with templates)
- Email validation (single, batch, strict mode)
- Logs retrieval and streaming
- Suppressions management (unsubscribe, bounce, whitelist)
- Webhooks management (create, list, get, update, delete, test)
- User quota information
