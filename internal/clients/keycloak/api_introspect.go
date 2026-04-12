package keycloakclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-resty/resty/v2"
)

type IntrospectTokenResult struct {
	Exp    int      `json:"exp"`
	Iat    int      `json:"iat"`
	Aud    []string `json:"aud"`
	Active bool     `json:"active"`
}

func (r *IntrospectTokenResult) UnmarshalJSON(data []byte) error {
	type Alias IntrospectTokenResult
	aux := struct {
		Aud json.RawMessage `json:"aud"`
		*Alias
	}{
		Alias: (*Alias)(r),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if aux.Aud == nil || string(aux.Aud) == "null" {
		return nil
	}

	var arr []string
	if err := json.Unmarshal(aux.Aud, &arr); nil == err {
		r.Aud = arr
		return nil
	}

	var str string
	if err := json.Unmarshal(aux.Aud, &str); nil == err {
		r.Aud = []string{str}
		return nil
	}
	return errors.New("unexpected aud field type")
}

// IntrospectToken implements
// https://www.keycloak.org/docs/latest/authorization_services/index.html#obtaining-information-about-an-rpt
func (c *Client) IntrospectToken(ctx context.Context, token string) (*IntrospectTokenResult, error) {
	url := fmt.Sprintf("realms/%s/protocol/openid-connect/token/introspect", c.realm)

	var result IntrospectTokenResult

	resp, err := c.auth(ctx).
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetFormData(map[string]string{
			"token_type_hind": "requesting_party_token",
			"token":           token,
		}).
		SetResult(&result).
		Post(url)
	if err != nil {
		return nil, fmt.Errorf("failed to send introspect request to keycloack: %v", err)
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf(" keycloak introspect request bad status code: %d", resp.StatusCode())
	}

	return &result, nil
}

func (c *Client) auth(ctx context.Context) *resty.Request {
	return c.cli.R().SetContext(ctx).SetBasicAuth(c.clientID, c.clientSecret)
}
