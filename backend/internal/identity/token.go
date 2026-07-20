package identity

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenManager struct {
	secret                []byte
	issuer                string
	accessTTL, refreshTTL time.Duration
}

type jwtClaims struct {
	Role      Role   `json:"role"`
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

func NewTokenManager(secret string, accessTTL, refreshTTL time.Duration) *TokenManager {
	return &TokenManager{secret: []byte(secret), issuer: "hamasah-exam", accessTTL: accessTTL, refreshTTL: refreshTTL}
}

func (m *TokenManager) Access(user User, sessionID string, now time.Time) (string, error) {
	claims := jwtClaims{Role: user.Role, SessionID: sessionID, RegisteredClaims: jwt.RegisteredClaims{
		Issuer: m.issuer, Subject: user.ID, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)), ID: uuid.NewString(),
	}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

func (m *TokenManager) ParseAccess(raw string) (Claims, error) {
	parsed, err := jwt.ParseWithClaims(raw, &jwtClaims{}, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithExpirationRequired(), jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !parsed.Valid {
		return Claims{}, ErrInvalidToken
	}
	claims, ok := parsed.Claims.(*jwtClaims)
	if !ok || claims.Subject == "" || claims.SessionID == "" {
		return Claims{}, ErrInvalidToken
	}
	return Claims{UserID: claims.Subject, Role: claims.Role, SessionID: claims.SessionID}, nil
}

func (m *TokenManager) NewRefresh() (raw, hash, id string, expiresAt time.Time, err error) {
	buf := make([]byte, 48)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", time.Time{}, err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	hash = Hash(raw)
	id = uuid.NewString()
	expiresAt = time.Now().UTC().Add(m.refreshTTL)
	return
}

func (m *TokenManager) AccessTTL() time.Duration { return m.accessTTL }
func Hash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
