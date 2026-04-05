package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWTService provides methods to generate, verify, and manage JWT tokens.
type JWTService struct {
	secret []byte
	expire time.Duration
}

// NewJWTService creates a new instance of JWTService with the given secret key.
func NewJWTService(secret string, expire time.Duration) JWTService {
	return JWTService{
		secret: []byte(secret),
		expire: expire,
	}
}

// GenerateToken creates a signed JWT token with the provided claims.
func (s *JWTService) GenerateToken(claims map[string]interface{}) (string, error) {
	mapClaims := jwt.MapClaims{}

	for k, v := range claims {
		mapClaims[k] = v
	}

	mapClaims["exp"] = time.Now().Add(s.expire).Unix()

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, mapClaims)
	return token.SignedString(s.secret)
}

// VerifyToken parses and validates the given JWT string.
func (s *JWTService) VerifyToken(tokenStr string) (map[string]interface{}, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		result := make(map[string]interface{})
		for k, v := range claims {
			result[k] = v
		}
		return result, nil
	}

	return nil, errors.New("invalid token")
}
