package smtpsdk

import (
	"fmt"
	"strconv"
)

type UserService struct {
	client *Client
}

func (c *Client) User() *UserService {
	return &UserService{client: c}
}

func (s *UserService) GetQuota() (*QuotaResponse, error) {
	resp, err := s.client.doGet("/api/quota", nil)
	if err != nil {
		return nil, err
	}

	var result QuotaResponse
	if err := s.client.decodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ListAPITokens returns the additional API tokens of the authenticated user.
// Secrets are never included.
func (s *UserService) ListAPITokens() (*UserAPITokenListResponse, error) {
	resp, err := s.client.doGet("/api/user/api-tokens", nil)
	if err != nil {
		return nil, err
	}

	var result UserAPITokenListResponse
	if err := s.client.decodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CreateAPIToken creates a new user API token and returns its secret. The
// secret is only returned by this call.
func (s *UserService) CreateAPIToken(req UserAPITokenCreateRequest) (*UserAPITokenCreateResponse, error) {
	resp, err := s.client.doPost("/api/user/api-tokens", req)
	if err != nil {
		return nil, err
	}

	var result UserAPITokenCreateResponse
	if err := s.client.decodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateAPITokenScopes replaces the permission scopes and/or domain allowlist of
// a token. Pass nil scopes to restore unrestricted access, or a pointer to an
// empty slice to deny every scoped endpoint. Pass nil domains to leave the
// allowlist unchanged.
func (s *UserService) UpdateAPITokenScopes(id int64, req UserAPITokenScopesRequest) (*UserAPITokenScopesResponse, error) {
	resp, err := s.client.doPut(fmt.Sprintf("/api/user/api-tokens/%s/scopes", strconv.FormatInt(id, 10)), req)
	if err != nil {
		return nil, err
	}

	var result UserAPITokenScopesResponse
	if err := s.client.decodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// RegenerateAPIToken issues a new secret for a token, keeping its name, scopes,
// domains and expiry. The secret is only returned by this call.
func (s *UserService) RegenerateAPIToken(id int64) (*UserAPITokenRegenerateResponse, error) {
	resp, err := s.client.doPost(fmt.Sprintf("/api/user/api-tokens/%s/regenerate", strconv.FormatInt(id, 10)), nil)
	if err != nil {
		return nil, err
	}

	var result UserAPITokenRegenerateResponse
	if err := s.client.decodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// RevokeAPIToken revokes a token. The record is kept for auditing but the secret
// stops working immediately.
func (s *UserService) RevokeAPIToken(id int64) error {
	resp, err := s.client.doDelete(fmt.Sprintf("/api/user/api-tokens/%s", strconv.FormatInt(id, 10)))
	if err != nil {
		return err
	}

	var result APIResponse
	if err := s.client.decodeResponse(resp, &result); err != nil {
		return err
	}

	return nil
}
