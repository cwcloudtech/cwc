package agent

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"software.sslmate.com/src/go-pkcs12"
)

// LiteLLMOIDCProvider is the provider that calls an AI gateway (typically LiteLLM, OpenAI or Anthropic API
// flavour) with an OIDC access token obtained by the client credentials grant, the client being authenticated
// by a private_key_jwt assertion (RFC 7523) signed with the key of a PKCS#12 bundle or a credentials JSON.
// The token URL is optional: without it there is no token request, the same JWT is signed with aud = the base
// URL and sent directly as the Bearer token.
const LiteLLMOIDCProvider = "litellm-oidc-pkjwt"

const (
	oidcAssertionType = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer"
	oidcAssertionTTL  = 5 * time.Minute
	oidcExpiryDelta   = 60 * time.Second
	oidcMaxResponse   = 1 << 20
)

// oidcSettings is the litellm-oidc-pkjwt configuration (litellm_oidc_pkjwt_* config keys).
type oidcSettings struct {
	Standard    string // openai | anthropic
	BaseURL     string
	TokenURL    string
	Credentials string // P12 (base64), credentials JSON (raw or base64) or PEM private key
	ClientID    string
	KeyID       string
	P12Password string
	Scopes      string
}

// oidcCredentialsJSON is the credentials JSON; unknown fields (e.g. uid) are ignored and never used as the client ID.
type oidcCredentialsJSON struct {
	ClientID string `json:"client_id"`
	Scope    string `json:"scope"`
	KID      string `json:"kid"`
	Password string `json:"password"`
	PKCS12   string `json:"pkcs12"`
}

// oidcAuth fetches and caches the OIDC access token.
type oidcAuth struct {
	clientID   string
	keyID      string
	tokenURL   string
	audience   string // base URL: aud of the JWT sent directly when there is no token URL
	scopes     []string
	key        *rsa.PrivateKey
	httpClient *http.Client
	now        func() time.Time
	secrets    []string // credentials and P12 password, masked in the troubleshooting details

	mu     sync.Mutex
	token  string
	expiry time.Time
}

func normalizeOIDCStandard(standard string) (string, error) {
	switch s := strings.ToLower(strings.TrimSpace(standard)); s {
	case "", "openai":
		return "openai", nil
	case "anthropic":
		return "anthropic", nil
	default:
		return "", fmt.Errorf("litellm_oidc_pkjwt_standard must be openai or anthropic, got %q", standard)
	}
}

// oidcV1Root returns the gateway base URL ending with /v1 (never doubled), to which the existing adapters append
// /chat/completions (openai) or /messages (anthropic).
func oidcV1Root(base string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if strings.HasSuffix(base, "/v1") {
		return base
	}
	return base + "/v1"
}

func parseOIDCScopes(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' })
}

// newOIDCAuth decodes the credentials and validates the settings.
func newOIDCAuth(s oidcSettings, httpClient *http.Client) (*oidcAuth, error) {
	// The token URL is optional: empty = the signed JWT is sent directly as Bearer.
	if tokenURL := strings.TrimSpace(s.TokenURL); tokenURL != "" {
		if _, err := url.ParseRequestURI(tokenURL); err != nil {
			return nil, fmt.Errorf("litellm_oidc_pkjwt_token_url is invalid: %w", err)
		}
	}
	creds, err := parseOIDCCredentials(s.Credentials, s.P12Password)
	if err != nil {
		return nil, err
	}
	clientID := firstNonBlank(s.ClientID, creds.clientID)
	keyID := firstNonBlank(s.KeyID, creds.keyID)
	if clientID == "" {
		return nil, errors.New("OIDC client ID missing: set litellm_oidc_pkjwt_client_id or client_id in the credentials JSON")
	}
	if keyID == "" {
		return nil, errors.New("OIDC key ID missing: set litellm_oidc_pkjwt_key_id or kid in the credentials JSON")
	}
	scopes := parseOIDCScopes(s.Scopes)
	if len(scopes) == 0 {
		scopes = parseOIDCScopes(creds.scope)
	}
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &oidcAuth{
		clientID:   clientID,
		keyID:      keyID,
		tokenURL:   strings.TrimSpace(s.TokenURL),
		audience:   strings.TrimSpace(s.BaseURL),
		scopes:     scopes,
		key:        creds.key,
		httpClient: httpClient,
		now:        time.Now,
		secrets:    []string{s.Credentials, s.P12Password},
	}, nil
}

func firstNonBlank(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

// oidcCredentials is the result of the credentials auto-detection.
type oidcCredentials struct {
	kind     string // json | p12 | pem
	key      *rsa.PrivateKey
	clientID string
	keyID    string
	scope    string
}

// parseOIDCCredentials auto-detects the credentials: a credentials JSON (raw or base64), a PKCS#12 bundle in base64
// (possibly base64 twice), or a PEM private key (raw or base64).
func parseOIDCCredentials(raw string, password string) (*oidcCredentials, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("litellm_oidc_pkjwt_credentials_b64 config is not set")
	}

	if strings.HasPrefix(raw, "{") {
		return parseOIDCCredentialsJSON([]byte(raw), password)
	}
	if strings.Contains(raw, "-----BEGIN ") {
		key, err := parseOIDCPrivateKeyPEM([]byte(raw))
		if err != nil {
			return nil, err
		}
		return &oidcCredentials{kind: "pem", key: key}, nil
	}

	decoded, err := decodeOIDCBase64(raw)
	if err != nil {
		return nil, errors.New("invalid OIDC credentials: expected a base64 PKCS#12 bundle, a credentials JSON (raw or base64) or a PEM private key")
	}
	if trimmed := bytes.TrimSpace(decoded); bytes.HasPrefix(trimmed, []byte("{")) {
		return parseOIDCCredentialsJSON(trimmed, password)
	}
	if bytes.Contains(decoded, []byte("-----BEGIN ")) {
		key, err := parseOIDCPrivateKeyPEM(decoded)
		if err != nil {
			return nil, err
		}
		return &oidcCredentials{kind: "pem", key: key}, nil
	}
	der, ok := asn1Sequence(decoded)
	if !ok {
		return nil, errors.New("invalid OIDC credentials: expected a base64 PKCS#12 bundle, a credentials JSON (raw or base64) or a PEM private key")
	}
	key, err := decodeOIDCPKCS12(der, password)
	if err != nil {
		return nil, err
	}
	return &oidcCredentials{kind: "p12", key: key}, nil
}

func parseOIDCCredentialsJSON(data []byte, password string) (*oidcCredentials, error) {
	var c oidcCredentialsJSON
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("invalid OIDC credentials JSON: %w", err)
	}
	if strings.TrimSpace(c.PKCS12) == "" {
		return nil, errors.New("invalid OIDC credentials JSON: pkcs12 is missing")
	}
	decoded, err := decodeOIDCBase64(c.PKCS12)
	if err != nil {
		return nil, fmt.Errorf("invalid OIDC credentials JSON: pkcs12 is not base64: %w", err)
	}
	der, ok := asn1Sequence(decoded)
	if !ok {
		return nil, errors.New("invalid OIDC credentials JSON: pkcs12 is not a PKCS#12 bundle")
	}
	if strings.TrimSpace(password) == "" {
		password = c.Password
	}
	key, err := decodeOIDCPKCS12(der, password)
	if err != nil {
		return nil, err
	}
	return &oidcCredentials{kind: "json", key: key, clientID: c.ClientID, keyID: c.KID, scope: c.Scope}, nil
}

// asn1Sequence returns der when it starts like an ASN.1 SEQUENCE, else tries one more base64 layer.
func asn1Sequence(der []byte) ([]byte, bool) {
	if len(der) > 0 && der[0] == 0x30 {
		return der, true
	}
	if inner, err := decodeOIDCBase64(string(der)); err == nil && len(inner) > 0 && inner[0] == 0x30 {
		return inner, true
	}
	return nil, false
}

// decodeOIDCPKCS12 tries the password as given, trimmed, then trimmed with a trailing newline.
func decodeOIDCPKCS12(der []byte, password string) (*rsa.PrivateKey, error) {
	trimmed := strings.TrimSpace(password)
	passwords := []string{password}
	for _, p := range []string{trimmed, trimmed + "\n"} {
		if p != password {
			passwords = append(passwords, p)
		}
	}
	var (
		key any
		err error
	)
	for _, p := range passwords {
		key, _, _, err = pkcs12.DecodeChain(der, p)
		if !errors.Is(err, pkcs12.ErrIncorrectPassword) {
			break
		}
	}
	if err != nil {
		return nil, fmt.Errorf("invalid OIDC PKCS#12 bundle: %w", err)
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("OIDC PKCS#12 private key is %T, RSA required", key)
	}
	return rsaKey, nil
}

func parseOIDCPrivateKeyPEM(data []byte) (*rsa.PrivateKey, error) {
	for {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			return nil, errors.New("invalid OIDC credentials: no PEM private key block found")
		}
		if block.Type != "PRIVATE KEY" && block.Type != "RSA PRIVATE KEY" {
			continue
		}
		if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
			return key, nil
		}
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("invalid OIDC private key: %w", err)
		}
		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("OIDC private key is %T, RSA required", key)
		}
		return rsaKey, nil
	}
}

func decodeOIDCBase64(s string) ([]byte, error) {
	s = strings.Join(strings.Fields(s), "")
	if der, err := base64.StdEncoding.DecodeString(s); err == nil {
		return der, nil
	}
	return base64.RawStdEncoding.DecodeString(strings.TrimRight(s, "="))
}

// clientAssertion builds the RS256 private_key_jwt assertion (aud = token URL).
func (a *oidcAuth) clientAssertion() (string, error) {
	return a.signJWT(a.tokenURL, nil)
}

// signJWT signs the RS256 JWT: iss = sub = client ID, aud = audience, iat/nbf = now, exp = now + 5 min, random
// jti, kid header, and a scope claim only when scopes are given.
func (a *oidcAuth) signJWT(audience string, scopes []string) (string, error) {
	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		return "", fmt.Errorf("OIDC assertion: generate jti: %w", err)
	}
	now := a.now().Unix()
	header, err := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": a.keyID})
	if err != nil {
		return "", err
	}
	claimSet := map[string]any{
		"iss": a.clientID,
		"sub": a.clientID,
		"aud": audience,
		"iat": now,
		"nbf": now,
		"exp": now + int64(oidcAssertionTTL/time.Second),
		"jti": hex.EncodeToString(jti),
	}
	if len(scopes) > 0 {
		claimSet["scope"] = strings.Join(scopes, " ")
	}
	claims, err := json.Marshal(claimSet)
	if err != nil {
		return "", err
	}
	signingInput := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, a.key, crypto.SHA256, digest[:])
	if err != nil {
		return "", fmt.Errorf("OIDC assertion: sign: %w", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

// Token returns the cached access token, or requests a new one when there is none or it expires within 60 s.
func (a *oidcAuth) Token(ctx context.Context) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.token != "" && (a.expiry.IsZero() || a.expiry.Sub(a.now()) > oidcExpiryDelta) {
		return a.token, nil
	}
	token, expiry, err := a.fetch(ctx)
	if err != nil {
		return "", err
	}
	a.token, a.expiry = token, expiry
	return token, nil
}

// Invalidate drops the cached token (after a 401 from the AI API): a new one is requested (or re-signed).
func (a *oidcAuth) Invalidate() {
	a.mu.Lock()
	a.token, a.expiry = "", time.Time{}
	a.mu.Unlock()
}

func (a *oidcAuth) fetch(ctx context.Context) (string, time.Time, error) {
	if a.tokenURL == "" {
		signed := a.now()
		jwt, err := a.signJWT(a.audience, a.scopes)
		if err != nil {
			return "", time.Time{}, err
		}
		return jwt, signed.Add(oidcAssertionTTL), nil
	}
	assertion, err := a.clientAssertion()
	if err != nil {
		return "", time.Time{}, err
	}
	form := url.Values{
		"grant_type":            {"client_credentials"},
		"client_assertion_type": {oidcAssertionType},
		"client_assertion":      {assertion},
	}
	if len(a.scopes) > 0 {
		form.Set("scope", strings.Join(a.scopes, " "))
	}

	encoded := form.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.tokenURL, strings.NewReader(encoded))
	if err != nil {
		return "", time.Time{}, fmt.Errorf("OIDC token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	// failure is the token step's troubleshooting details: the token request as sent, assertion masked.
	failure := func(message string, code int, answer string) error {
		secrets := collectSecrets(req.Header, append([]string{assertion}, a.secrets...)...)
		return &ProviderError{
			Message:      MaskBody(message, secrets),
			HTTPCode:     code,
			Endpoint:     maskText(maskURL(a.tokenURL), secrets),
			Step:         StepToken,
			Body:         MaskBody(answer, secrets),
			TokenRequest: MaskTokenRequest(req.Method, a.tokenURL, req.Header, []byte(encoded), secrets),
		}
	}

	sent := a.now()
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return "", time.Time{}, failure(fmt.Sprintf("OIDC token request: %v", err), 0, err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, oidcMaxResponse))
	if err != nil {
		return "", time.Time{}, failure(fmt.Sprintf("OIDC token response: %v", err), resp.StatusCode, err.Error())
	}
	if resp.StatusCode != http.StatusOK {
		var oauthErr struct {
			Code        string `json:"error"`
			Description string `json:"error_description"`
		}
		if json.Unmarshal(body, &oauthErr) == nil && oauthErr.Code != "" {
			return "", time.Time{}, failure(fmt.Sprintf("OIDC token endpoint: %d %s: %s", resp.StatusCode, oauthErr.Code, oauthErr.Description), resp.StatusCode, string(body))
		}
		return "", time.Time{}, failure(fmt.Sprintf("OIDC token endpoint: %d: %s", resp.StatusCode, strings.TrimSpace(string(body))), resp.StatusCode, string(body))
	}

	var tr struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tr); err != nil {
		return "", time.Time{}, failure(fmt.Sprintf("OIDC token response: %v", err), resp.StatusCode, string(body))
	}
	if tr.AccessToken == "" {
		return "", time.Time{}, failure("OIDC token response has no access_token", resp.StatusCode, string(body))
	}
	var expiry time.Time
	if tr.ExpiresIn > 0 {
		expiry = sent.Add(time.Duration(tr.ExpiresIn) * time.Second)
	}
	return tr.AccessToken, expiry, nil
}

// doLLM sends a provider request and returns the request actually sent (for the troubleshooting details). With
// litellm-oidc-pkjwt it authenticates with the OIDC access token (Bearer, replacing any API key header) and, on a
// 401, invalidates the token and retries once. A token failure is returned as is (a *ProviderError, step token).
func (agent *LLMAgent) doLLM(httpReq *http.Request, body []byte) (*http.Response, *http.Request, error) {
	if agent.oidc == nil {
		resp, err := agent.httpClient.Do(httpReq)
		return resp, httpReq, err
	}
	for attempt := 0; ; attempt++ {
		token, err := agent.oidc.Token(httpReq.Context())
		if err != nil {
			return nil, nil, err
		}
		req := httpReq.Clone(httpReq.Context())
		req.Body = io.NopCloser(bytes.NewReader(body))
		req.ContentLength = int64(len(body))
		req.Header.Del("x-api-key")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := agent.httpClient.Do(req)
		if err != nil || resp.StatusCode != http.StatusUnauthorized || attempt > 0 {
			return resp, req, err
		}
		_ = resp.Body.Close()
		agent.oidc.Invalidate()
	}
}
