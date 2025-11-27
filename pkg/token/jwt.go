package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type User struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
	Role  string    `json:"role"`
}

type Claims struct {
	User User `json:"user"`
	jwt.RegisteredClaims
}

type JWT struct {
	appName   string
	secretKey []byte
	duration  int
}

type IJWT interface {
	Encode(id uuid.UUID, email, role string) (string, error)
	Decode(signedToken string) (*Claims, error)
}

func New(appName, secretKey string, duration int) *JWT {
	return &JWT{
		appName:   appName,
		secretKey: []byte(secretKey),
		duration:  duration,
	}
}

func (j *JWT) Encode(id uuid.UUID, email, role string) (string, error) {
	claims := &Claims{
		User: User{
			ID:    id,
			Email: email,
			Role:  role,
		},
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%s:%s", role, id),
			Issuer:    j.appName,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(j.duration) * time.Minute)),
		},
	}

	unsignedToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := unsignedToken.SignedString(j.secretKey)
	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func (j *JWT) Decode(signedToken string) (*Claims, error) {
	decoded, err := jwt.ParseWithClaims(signedToken, &Claims{}, func(_ *jwt.Token) (any, error) {
		return j.secretKey, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return &Claims{}, fmt.Errorf("token expired")
		}

		return &Claims{}, fmt.Errorf("invalid signature")
	}

	if !decoded.Valid {
		return &Claims{}, fmt.Errorf("invalid token")
	}

	claims, ok := decoded.Claims.(*Claims)
	if !ok {
		return &Claims{}, fmt.Errorf("error parse claims")
	}

	return claims, nil
}
