package utils

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/argon2"
)

const (
	argonTime    uint32 = 1
	argonMemory  uint32 = 64 * 1024
	argonThreads uint8  = 4
	argonKeyLen  uint32 = 32
	saltLen             = 16
)

const claimsCtxKey ctxKey = "auth_claims"

// AuthClaims holds validated JWT claims attached to request contexts.
type AuthClaims struct {
	UserID string   `json:"sub"`
	Email  string   `json:"email"`
	Roles  []string `json:"roles"`
	JTI    string   `json:"jti"`
	jwt.RegisteredClaims
}

// HashPassword hashes a plaintext password using Argon2id.
func HashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

// VerifyPassword performs a constant-time Argon2id password check.
func VerifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var mem, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &mem, &t, &p); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	wantHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	gotHash := argon2.IDKey([]byte(password), salt, t, mem, p, uint32(len(wantHash)))
	return subtle.ConstantTimeCompare(gotHash, wantHash) == 1
}

// IssueJWT signs a short-lived HS256 JWT token for an authenticated session.
func IssueJWT(secret, userID, email string, roles []string, ttl time.Duration) (tokenStr, jti string, exp time.Time, err error) {
	jti = uuid.NewString()
	now := time.Now().UTC()
	exp = now.Add(ttl)
	claims := AuthClaims{
		UserID: userID,
		Email:  email,
		Roles:  roles,
		JTI:    jti,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ID:        jti,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
			Issuer:    "orbital-nexus-platform-core",
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err = tok.SignedString([]byte(secret))
	return tokenStr, jti, exp, err
}

// ParseJWT validates signature and expiry and returns claims.
func ParseJWT(secret, tokenStr string) (*AuthClaims, error) {
	claims := &AuthClaims{}
	tok, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil || !tok.Valid {
		return nil, errors.New("invalid or expired token")
	}
	return claims, nil
}

// AuthMiddleware parses Authorization Bearer JWTs if present and attaches claims.
func AuthMiddleware(secret string, isRevoked func(jti string) bool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authz := strings.TrimSpace(c.Request().Header.Get("Authorization"))
			if strings.HasPrefix(strings.ToLower(authz), "bearer ") {
				raw := strings.TrimSpace(authz[7:])
				claims, err := ParseJWT(secret, raw)
				if err == nil && (isRevoked == nil || !isRevoked(claims.JTI)) {
					ctx := context.WithValue(c.Request().Context(), claimsCtxKey, claims)
					c.SetRequest(c.Request().WithContext(ctx))
				}
			}
			return next(c)
		}
	}
}

// ClaimsFromContext retrieves authenticated claims if present.
func ClaimsFromContext(ctx context.Context) *AuthClaims {
	if v, ok := ctx.Value(claimsCtxKey).(*AuthClaims); ok {
		return v
	}
	return nil
}

// HasAnyRole returns true when claims include at least one allowed role.
func HasAnyRole(claims *AuthClaims, allowed ...string) bool {
	if claims == nil {
		return false
	}
	for _, have := range claims.Roles {
		for _, need := range allowed {
			if strings.EqualFold(have, need) {
				return true
			}
		}
	}
	return false
}
