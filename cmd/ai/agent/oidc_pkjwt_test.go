package agent

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"software.sslmate.com/src/go-pkcs12"
)

func testP12(t *testing.T, password string) (*rsa.PrivateKey, []byte) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	certDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		t.Fatal(err)
	}
	p12, err := pkcs12.Modern.Encode(key, cert, nil, password)
	if err != nil {
		t.Fatal(err)
	}
	return key, p12
}

func TestParseOIDCCredentialsDetection(t *testing.T) {
	key, p12 := testP12(t, "secret")
	p12B64 := base64.StdEncoding.EncodeToString(p12)

	creds, err := parseOIDCCredentials(p12B64, "secret\n")
	if err != nil || creds.kind != "p12" || !creds.key.Equal(key) {
		t.Fatalf("p12: kind=%v err=%v", creds, err)
	}

	// base64 twice
	if creds, err = parseOIDCCredentials(base64.StdEncoding.EncodeToString([]byte(p12B64)), "secret"); err != nil || creds.kind != "p12" {
		t.Fatalf("p12 double base64: %v", err)
	}

	if _, err = parseOIDCCredentials(p12B64, "wrong"); err == nil {
		t.Fatal("wrong password must fail")
	}

	wrapped := strings.Join(splitEvery(p12B64, 64), "\n")
	doc, _ := json.Marshal(map[string]string{"client_id": "cid", "kid": "k1", "pkcs12": wrapped, "password": "secret", "scope": "a b", "uid": "account"})
	for _, raw := range []string{string(doc), base64.StdEncoding.EncodeToString(doc)} {
		creds, err = parseOIDCCredentials(raw, "")
		if err != nil || creds.kind != "json" || creds.clientID != "cid" || creds.keyID != "k1" || creds.scope != "a b" || !creds.key.Equal(key) {
			t.Fatalf("json: %+v err=%v", creds, err)
		}
	}

	pkcs8, _ := x509.MarshalPKCS8PrivateKey(key)
	pemKey := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})
	for _, raw := range []string{string(pemKey), base64.StdEncoding.EncodeToString(pemKey)} {
		if creds, err = parseOIDCCredentials(raw, ""); err != nil || creds.kind != "pem" || !creds.key.Equal(key) {
			t.Fatalf("pem: %v", err)
		}
	}

	for _, raw := range []string{"", "not base64 !!", base64.StdEncoding.EncodeToString([]byte("hello")), `{"kid":"k"}`} {
		if _, err = parseOIDCCredentials(raw, ""); err == nil {
			t.Fatalf("%q must be rejected", raw)
		}
	}
}

func splitEvery(s string, n int) []string {
	var out []string
	for len(s) > n {
		out = append(out, s[:n])
		s = s[n:]
	}
	return append(out, s)
}

func TestOIDCClientAssertionClaims(t *testing.T) {
	key, p12 := testP12(t, "pw")
	auth, err := newOIDCAuth(oidcSettings{
		TokenURL:    "https://idp.example.com/token",
		Credentials: base64.StdEncoding.EncodeToString(p12),
		ClientID:    "client",
		KeyID:       "kid-1",
		P12Password: "pw",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1700000000, 0)
	auth.now = func() time.Time { return now }

	jwt, err := auth.clientAssertion()
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("jwt parts: %d", len(parts))
	}
	var header map[string]string
	var claims map[string]any
	h, _ := base64.RawURLEncoding.DecodeString(parts[0])
	c, _ := base64.RawURLEncoding.DecodeString(parts[1])
	_ = json.Unmarshal(h, &header)
	_ = json.Unmarshal(c, &claims)
	if header["alg"] != "RS256" || header["kid"] != "kid-1" {
		t.Fatalf("header: %v", header)
	}
	if claims["iss"] != "client" || claims["sub"] != "client" || claims["aud"] != "https://idp.example.com/token" ||
		claims["iat"].(float64) != 1700000000 || claims["nbf"].(float64) != 1700000000 || claims["exp"].(float64) != 1700000300 ||
		len(claims["jti"].(string)) != 32 {
		t.Fatalf("claims: %v", claims)
	}
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, digest[:], sig); err != nil {
		t.Fatalf("signature: %v", err)
	}
}

func TestNewOIDCAuthRequiresClientAndKeyID(t *testing.T) {
	_, p12 := testP12(t, "pw")
	s := oidcSettings{TokenURL: "https://idp.example.com/token", Credentials: base64.StdEncoding.EncodeToString(p12), P12Password: "pw"}
	if _, err := newOIDCAuth(s, nil); err == nil {
		t.Fatal("missing client ID must fail")
	}
	s.ClientID = "c"
	if _, err := newOIDCAuth(s, nil); err == nil {
		t.Fatal("missing key ID must fail")
	}
}

func TestOIDCV1RootAndStandard(t *testing.T) {
	for in, want := range map[string]string{
		"https://gw.example.com":      "https://gw.example.com/v1",
		"https://gw.example.com/":     "https://gw.example.com/v1",
		"https://gw.example.com/v1":   "https://gw.example.com/v1",
		"https://gw.example.com/v1/ ": "https://gw.example.com/v1",
	} {
		if got := oidcV1Root(in); got != want {
			t.Errorf("oidcV1Root(%q) = %q, want %q", in, got, want)
		}
	}
	if s, _ := normalizeOIDCStandard(""); s != "openai" {
		t.Error("default standard must be openai")
	}
	if s, _ := normalizeOIDCStandard("Anthropic"); s != "anthropic" {
		t.Error("anthropic")
	}
	if _, err := normalizeOIDCStandard("gemini"); err == nil {
		t.Error("gemini must be rejected")
	}
}

func TestOIDCTokenCacheAndRetryOn401(t *testing.T) {
	_, p12 := testP12(t, "pw")
	tokenCalls, apiCalls := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			tokenCalls++
			_ = r.ParseForm()
			if r.Form.Get("grant_type") != "client_credentials" || r.Form.Get("client_assertion_type") != oidcAssertionType ||
				r.Form.Get("client_assertion") == "" || r.Form.Has("scope") {
				t.Errorf("token form: %v", r.Form)
			}
			_, _ = w.Write([]byte(`{"access_token":"at` + string(rune('0'+tokenCalls)) + `","expires_in":3600}`))
		case "/v1/messages":
			apiCalls++
			if r.Header.Get("x-api-key") != "" || r.Header.Get("anthropic-version") != "2023-06-01" {
				t.Errorf("headers: %v", r.Header)
			}
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), `"model":"m"`) {
				t.Errorf("body: %s", body)
			}
			if r.Header.Get("Authorization") != "Bearer at2" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"hi"}]}`))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	auth, err := newOIDCAuth(oidcSettings{
		TokenURL: srv.URL + "/token", Credentials: base64.StdEncoding.EncodeToString(p12),
		ClientID: "c", KeyID: "k", P12Password: "pw",
	}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	agent := &LLMAgent{modelName: "m", provider: LiteLLMOIDCProvider, standard: "anthropic", httpClient: srv.Client(),
		providerBaseUrl: oidcV1Root(srv.URL), oidc: auth}

	resp, err := agent.callClaude(context.Background(), ClaudeRequest{Model: "m", MaxTokens: 10, Messages: []ClaudeMessage{{Role: "user", Content: "x"}}})
	if err != nil || resp.Content[0].Text != "hi" {
		t.Fatalf("callClaude: %v", err)
	}
	if tokenCalls != 2 || apiCalls != 2 {
		t.Fatalf("tokenCalls=%d apiCalls=%d", tokenCalls, apiCalls)
	}
	// cached token reused
	if _, err = agent.callClaude(context.Background(), ClaudeRequest{Model: "m", MaxTokens: 10, Messages: []ClaudeMessage{{Role: "user", Content: "x"}}}); err != nil || tokenCalls != 2 {
		t.Fatalf("cache: tokenCalls=%d err=%v", tokenCalls, err)
	}
}

func TestOIDCTokenErrorSurfacesOAuthError(t *testing.T) {
	_, p12 := testP12(t, "pw")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("scope") != "a b" {
			t.Errorf("scope: %q", r.Form.Get("scope"))
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_client","error_description":"bad assertion"}`))
	}))
	defer srv.Close()
	auth, err := newOIDCAuth(oidcSettings{
		TokenURL: srv.URL, Credentials: base64.StdEncoding.EncodeToString(p12),
		ClientID: "c", KeyID: "k", P12Password: "pw", Scopes: "a,b",
	}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	_, err = auth.Token(context.Background())
	if err == nil || !strings.Contains(err.Error(), "401 invalid_client: bad assertion") {
		t.Fatalf("err = %v", err)
	}
}

// TestOIDCDirectJWTWithoutTokenURL checks the empty token URL path: no token request, the Bearer is an RS256 JWT
// signed with aud = the base URL (and the scope claim), cached, and re-signed once on a 401.
func TestOIDCDirectJWTWithoutTokenURL(t *testing.T) {
	key, p12 := testP12(t, "pw")
	var bearers []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		bearers = append(bearers, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if len(bearers) == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer srv.Close()

	auth, err := newOIDCAuth(oidcSettings{
		BaseURL: srv.URL, Credentials: base64.StdEncoding.EncodeToString(p12),
		ClientID: "client", KeyID: "kid-1", P12Password: "pw", Scopes: "openid, llm",
	}, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	agent := &LLMAgent{modelName: "m", provider: LiteLLMOIDCProvider, standard: "openai", httpClient: srv.Client(),
		providerBaseUrl: oidcV1Root(srv.URL), oidc: auth}
	for i := 0; i < 2; i++ {
		if _, err := agent.callOpenAI(context.Background(), OpenAIChatCompletionRequest{Model: "m"}); err != nil {
			t.Fatal(err)
		}
	}
	if len(bearers) != 3 || bearers[0] == bearers[1] || bearers[1] != bearers[2] {
		t.Fatalf("bearers not re-signed after 401 / not cached (%d requests)", len(bearers))
	}

	parts := strings.Split(bearers[1], ".")
	if len(parts) != 3 {
		t.Fatalf("jwt parts: %d", len(parts))
	}
	var header map[string]string
	var claims map[string]any
	h, _ := base64.RawURLEncoding.DecodeString(parts[0])
	c, _ := base64.RawURLEncoding.DecodeString(parts[1])
	_ = json.Unmarshal(h, &header)
	_ = json.Unmarshal(c, &claims)
	if header["alg"] != "RS256" || header["kid"] != "kid-1" {
		t.Fatalf("header: %v", header)
	}
	if claims["iss"] != "client" || claims["sub"] != "client" || claims["aud"] != srv.URL || claims["scope"] != "openid llm" ||
		claims["exp"].(float64)-claims["iat"].(float64) != 300 || claims["nbf"] != claims["iat"] {
		t.Fatalf("claims: %v", claims)
	}
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, digest[:], sig); err != nil {
		t.Fatalf("signature: %v", err)
	}

	// cached until 60 s before exp, re-signed then.
	auth.now = func() time.Time { return time.Now().Add(4*time.Minute + 30*time.Second) }
	again, err := auth.Token(context.Background())
	if err != nil || again == bearers[2] {
		t.Fatalf("JWT not re-signed near its expiry (err %v)", err)
	}
}
