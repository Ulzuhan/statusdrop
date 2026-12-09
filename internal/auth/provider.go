package auth

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// Talking to the identity provider by the short way.
//
// Two containers on the same host that speak through the public hostname
// send traffic out to the internet and back through the tunnel to reach a
// neighbour — slow, and dead the moment the tunnel is. So only the
// server-to-server calls take the internal address; the browser keeps the
// public one, which is the only one it can reach and the one the token's
// `iss` must match.

// discoverProvider resolves the provider, over internalBase when given.
func discoverProvider(ctx context.Context, issuer, internalBase string) (*oidc.Provider, error) {
	if internalBase == "" {
		return oidc.NewProvider(ctx, issuer)
	}
	internalURL, err := replaceOrigin(issuer, internalBase)
	if err != nil {
		return nil, fmt.Errorf("OIDC internal base is not a usable URL: %w", err)
	}
	// Fetch inside, keep validating `iss` as the public one: the token is
	// signed for the public issuer and must stay that way.
	return oidc.NewProvider(oidc.InsecureIssuerURLContext(ctx, issuer), internalURL)
}

// isValidIssuer accepts the public issuer and, when discovery goes inside,
// the internal one too: the provider derives `iss` from the Host it was
// asked on, and the code exchange is made over the internal address. Both
// are the same provider. Anything else is rejected.
func isValidIssuer(received, issuer, internalBase string) bool {
	accepted := []string{issuer}
	if internalBase != "" {
		if internalURL, err := replaceOrigin(issuer, internalBase); err == nil && internalURL != issuer {
			accepted = append(accepted, internalURL)
		}
	}
	for _, expected := range accepted {
		// Providers disagree about the trailing slash; the rest must match.
		if strings.TrimRight(received, "/") == strings.TrimRight(expected, "/") {
			return true
		}
	}
	return false
}

// publicAuthEndpoint rewrites the authorization URL back to the public
// origin: discovery answered with internal addresses because that is
// where it was asked, and the browser cannot reach those. The token
// endpoint stays internal — that call is made by this server.
func publicAuthEndpoint(endpoint oauth2.Endpoint, issuer string) (oauth2.Endpoint, error) {
	publicURL, err := url.Parse(issuer)
	if err != nil {
		return endpoint, err
	}
	rewritten, err := replaceOrigin(endpoint.AuthURL, publicURL.Scheme+"://"+publicURL.Host)
	if err != nil {
		return endpoint, err
	}
	endpoint.AuthURL = rewritten
	return endpoint, nil
}

// replaceOrigin swaps the origin of a URL while keeping its path.
func replaceOrigin(target, origin string) (string, error) {
	u, err := url.Parse(target)
	if err != nil {
		return "", err
	}
	o, err := url.Parse(origin)
	if err != nil {
		return "", err
	}
	if o.Host == "" {
		return "", fmt.Errorf("origin %q has no host", origin)
	}
	u.Scheme = o.Scheme
	u.Host = o.Host
	return u.String(), nil
}
