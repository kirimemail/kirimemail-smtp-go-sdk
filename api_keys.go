package smtpsdk

import (
	"fmt"
)

// APIKeysService manages the API key configured for a domain.
type APIKeysService struct {
	client *Client
}

// APIKeys returns a service for domain API key operations.
func (c *Client) APIKeys() *APIKeysService {
	return &APIKeysService{client: c}
}

// Get returns the API key status of a domain. The secret is never included;
// only the prefix is exposed so a key can be identified.
func (s *APIKeysService) Get(domain string) (*DomainAPIKeyResponse, error) {
	resp, err := s.client.doGet(fmt.Sprintf("/api/domains/%s/api-key", domain), nil)
	if err != nil {
		return nil, err
	}

	var result DomainAPIKeyResponse
	if err := s.client.decodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Create generates a new API key for a domain and returns its secret. The
// secret is only returned by this call.
func (s *APIKeysService) Create(domain string, req *DomainAPIKeyGenerateRequest) (*DomainAPIKeyGenerateResponse, error) {
	resp, err := s.client.doPost(fmt.Sprintf("/api/domains/%s/api-key", domain), req)
	if err != nil {
		return nil, err
	}

	var result DomainAPIKeyGenerateResponse
	if err := s.client.decodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// UpdateScopes replaces the permission scopes of a domain API key. Pass nil to
// restore unrestricted access, or a pointer to an empty slice to deny every
// scoped endpoint while keeping the key valid for authentication.
func (s *APIKeysService) UpdateScopes(domain string, req DomainAPIKeyScopesRequest) (*DomainAPIKeyScopesResponse, error) {
	resp, err := s.client.doPut(fmt.Sprintf("/api/domains/%s/api-key/scopes", domain), req)
	if err != nil {
		return nil, err
	}

	var result DomainAPIKeyScopesResponse
	if err := s.client.decodeResponse(resp, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Revoke revokes the API key of a domain until a new key is generated.
func (s *APIKeysService) Revoke(domain string) error {
	resp, err := s.client.doDelete(fmt.Sprintf("/api/domains/%s/api-key", domain))
	if err != nil {
		return err
	}

	var result APIResponse
	if err := s.client.decodeResponse(resp, &result); err != nil {
		return err
	}

	return nil
}
