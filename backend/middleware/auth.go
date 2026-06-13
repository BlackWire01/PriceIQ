package middleware

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"priceiq-backend/config"
	"priceiq-backend/utils"

	jwt "github.com/golang-jwt/jwt/v4"
)

type contextKey string

const (
	UserIDKey contextKey = "user_id"
	EmailKey  contextKey = "user_email"
	RoleKey   contextKey = "user_role"
)

// jwksCache caches the JWKS keys fetched from Supabase
var (
	jwksCache    map[string]*ecdsa.PublicKey
	jwksMu       sync.RWMutex
	jwksExpiry   time.Time
	jwksCacheTTL = 1 * time.Hour
)

type jwksResponse struct {
	Keys []jwkKey `json:"keys"`
}

type jwkKey struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

func Auth(jwtSecret, supabaseURL string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				utils.ErrorResponseWithCode(w, http.StatusUnauthorized,
					"Authorization header required", config.ErrorAuthentication)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				utils.ErrorResponseWithCode(w, http.StatusUnauthorized,
					"Invalid authorization header format", config.ErrorAuthentication)
				return
			}

			token, err := parseAndValidateJWT(parts[1], jwtSecret, supabaseURL)
			if err != nil {
				utils.ErrorResponseWithCode(w, http.StatusUnauthorized,
					fmt.Sprintf("Invalid token: %v", err), config.ErrorAuthentication)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				utils.ErrorResponseWithCode(w, http.StatusUnauthorized,
					"Invalid token claims", config.ErrorAuthentication)
				return
			}

			sub, _ := claims["sub"].(string)
			email, _ := claims["email"].(string)
			role, _ := claims["role"].(string)

			ctx := context.WithValue(r.Context(), UserIDKey, sub)
			ctx = context.WithValue(ctx, EmailKey, email)
			ctx = context.WithValue(ctx, RoleKey, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func OptionalAuth(jwtSecret, supabaseURL string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader != "" {
				parts := strings.SplitN(authHeader, " ", 2)
				if len(parts) == 2 && parts[0] == "Bearer" {
					if token, err := parseAndValidateJWT(parts[1], jwtSecret, supabaseURL); err == nil {
						if claims, ok := token.Claims.(jwt.MapClaims); ok {
							sub, _ := claims["sub"].(string)
							email, _ := claims["email"].(string)
							role, _ := claims["role"].(string)

							ctx := context.WithValue(r.Context(), UserIDKey, sub)
							ctx = context.WithValue(ctx, EmailKey, email)
							ctx = context.WithValue(ctx, RoleKey, role)
							r = r.WithContext(ctx)
						}
					}
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func GetUserID(ctx context.Context) string {
	if v, ok := ctx.Value(UserIDKey).(string); ok {
		return v
	}
	return ""
}

func GetUserEmail(ctx context.Context) string {
	if v, ok := ctx.Value(EmailKey).(string); ok {
		return v
	}
	return ""
}

func parseAndValidateJWT(tokenString, hmacSecret, supabaseURL string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		switch token.Method.(type) {
		case *jwt.SigningMethodHMAC:
			return []byte(hmacSecret), nil
		case *jwt.SigningMethodECDSA:
			kid, _ := token.Header["kid"].(string)
			if kid == "" {
				return nil, fmt.Errorf("ES256 token missing kid header")
			}
			key, err := getJWKSKey(supabaseURL, kid)
			if err != nil {
				return nil, fmt.Errorf("failed to get signing key: %w", err)
			}
			return key, nil
		default:
			return nil, fmt.Errorf("unsupported signing method: %v", token.Header["alg"])
		}
	})
}

func getJWKSKey(supabaseURL, kid string) (*ecdsa.PublicKey, error) {
	// Check cache first
	jwksMu.RLock()
	if jwksCache != nil && time.Now().Before(jwksExpiry) {
		if key, ok := jwksCache[kid]; ok {
			jwksMu.RUnlock()
			return key, nil
		}
	}
	jwksMu.RUnlock()

	// Fetch JWKS
	jwksURL := supabaseURL + "/auth/v1/.well-known/jwks.json"
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(jwksURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch JWKS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("JWKS endpoint returned status %d", resp.StatusCode)
	}

	var jwks jwksResponse
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return nil, fmt.Errorf("failed to parse JWKS: %w", err)
	}

	// Parse and cache keys
	keys := make(map[string]*ecdsa.PublicKey)
	for _, k := range jwks.Keys {
		if k.Kty != "EC" {
			continue
		}
		pubKey, err := parseECPublicKey(k)
		if err != nil {
			continue
		}
		keys[k.Kid] = pubKey
	}

	jwksMu.Lock()
	jwksCache = keys
	jwksExpiry = time.Now().Add(jwksCacheTTL)
	jwksMu.Unlock()

	key, ok := keys[kid]
	if !ok {
		return nil, fmt.Errorf("key %s not found in JWKS", kid)
	}
	return key, nil
}

func parseECPublicKey(k jwkKey) (*ecdsa.PublicKey, error) {
	xBytes, err := base64.RawURLEncoding.DecodeString(k.X)
	if err != nil {
		return nil, err
	}
	yBytes, err := base64.RawURLEncoding.DecodeString(k.Y)
	if err != nil {
		return nil, err
	}

	var curve elliptic.Curve
	switch k.Crv {
	case "P-256":
		curve = elliptic.P256()
	case "P-384":
		curve = elliptic.P384()
	case "P-521":
		curve = elliptic.P521()
	default:
		return nil, fmt.Errorf("unsupported curve: %s", k.Crv)
	}

	return &ecdsa.PublicKey{
		Curve: curve,
		X:     new(big.Int).SetBytes(xBytes),
		Y:     new(big.Int).SetBytes(yBytes),
	}, nil
}
