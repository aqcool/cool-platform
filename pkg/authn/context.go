package authn

import "context"

type claimsKey struct{}

// NewContext stores an authenticated identity in a derived context.
func NewContext(parent context.Context, claims Claims) context.Context {
	if parent == nil {
		parent = context.Background()
	}
	return context.WithValue(parent, claimsKey{}, claims.clone())
}

// FromContext returns the authenticated identity stored in ctx.
func FromContext(ctx context.Context) (Claims, bool) {
	if ctx == nil {
		return Claims{}, false
	}
	claims, ok := ctx.Value(claimsKey{}).(Claims)
	if !ok {
		return Claims{}, false
	}
	if err := claims.Validate(); err != nil {
		return Claims{}, false
	}
	return claims.clone(), true
}
