package middlewares

import (
	"errors"
	"slices"

	"github.com/golang-jwt/jwt/v5"

	"github.com/Molov30/bank_chat/internal/types"
)

var (
	ErrNoAllowedResources = errors.New("no allowed resources")
	ErrSubjectNotDefined  = errors.New(`"sub" is not defined`)
)

type claims struct {
	jwt.RegisteredClaims
	Subject        types.UserID `json:"sub"`
	ResourceAccess map[string]struct {
		Roles []string `json:"roles"`
	} `json:"resource_access"`
}

// Valid returns errors:
// - from StandardClaims validation;
// - ErrNoAllowedResources, if claims doesn't contain `resource_access` map or it's empty;
// - ErrSubjectNotDefined, if claims doesn't contain `sub` field or subject is zero UUID.
func (c claims) Valid() error {
	if err := jwt.NewValidator(jwt.WithIssuedAt()).Validate(c.RegisteredClaims); err != nil {
		return err
	}

	if len(c.ResourceAccess) == 0 {
		return ErrNoAllowedResources
	}

	if c.Subject.IsZero() {
		return ErrSubjectNotDefined
	}

	return nil
}

func (c claims) UserID() types.UserID {
	return c.Subject
}

func (c claims) HasResourceRole(resource, role string) bool {
	roles, exists := c.ResourceAccess[resource]
	if !exists {
		return false
	}

	return slices.Contains(roles.Roles, role)
}
