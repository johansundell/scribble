// Package routertest helps tests build a router.
package routertest

import "context"

// Tokens is a stub router.TokenValidator that accepts exactly the access
// tokens in it. Tests put it in router.Config.Tokens in place of an OAuth
// login (#223).
type Tokens []string

// Token accepts the one access token tok.
func Token(tok string) Tokens { return Tokens{tok} }

// ValidAccessToken reports whether access is one of t.
func (t Tokens) ValidAccessToken(_ context.Context, access string) bool {
	for _, tok := range t {
		if tok != "" && access == tok {
			return true
		}
	}
	return false
}
