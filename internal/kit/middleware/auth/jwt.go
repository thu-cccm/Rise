package auth

import (
	"context"
	"fmt"
	"nova/internal/kit/middleware/header"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	JwtSecretEnvVariable = "JWT_SECRET"

	DefaultJwtSecret    = "life_is_patience"
	HeaderAuthorization = "Authorization"
	BearerPrefix        = "Bearer "
	Issuer              = "auc-ai"

	OneYear = 365 * 24 * 60 * 60
)

type JWTClaims struct {
	Playload
	jwt.RegisteredClaims
}

type Playload struct {
	Username string `json:"username"`
	Status   uint32 `json:"status"`
}

func (c JWTClaims) Validate() error {
	if c.Username == "" {
		return fmt.Errorf("username is required in token claims")
	}

	return nil
}

type JwtAuth struct {
}

// 从环境变量中取出密钥
func (j JwtAuth) getJwtSecret() []byte {
	secret := os.Getenv(JwtSecretEnvVariable)
	if secret == "" {
		secret = DefaultJwtSecret
	}

	return []byte(secret)
}

// 校验JWT token
func (j JwtAuth) Validate(ctx context.Context) error {
	// 获取token字符串
	tokenString, err := getXToken(ctx)
	if err != nil {
		return fmt.Errorf("failed to get token: %w", err)
	}

	username, err := j.GetUsernameFromToken(ctx)
	if err != nil {
		return fmt.Errorf("failed to get username: %w", err)
	}

	header.SetValuesToContext(ctx, XUsername, username)
	header.SetValuesToContext(ctx, XToken, tokenString)
	return nil
}

func (j JwtAuth) GenerateToken(playload Playload, expireTime int64) (*AccessToken, error) {
	if expireTime == -1 {
		expireTime = OneYear
	}
	jwtSecret := j.getJwtSecret()
	now := time.Now()
	expiresAt := now.Add(time.Duration(expireTime) * time.Second)

	claims := JWTClaims{
		Playload: playload,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    Issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("token generation failed: %s", err.Error())
	}

	return &AccessToken{
		Username:  playload.Username,
		Status:    playload.Status,
		Token:     tokenStr,
		ExpiresIn: expiresAt.Unix(),
	}, nil
}

func (j JwtAuth) GetUsernameFromToken(ctx context.Context) (string, error) {
	xToken, err := getXToken(ctx)
	if err != nil {
		return "", err
	}
	token, err := jwt.ParseWithClaims(xToken, &JWTClaims{},
		func(token *jwt.Token) (interface{}, error) {
			return j.getJwtSecret(), nil
		},
		jwt.WithLeeway(30*time.Second), jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)

	if err != nil {
		return "", fmt.Errorf("token verification failed: %w", err)
	}

	if !token.Valid {
		return "", fmt.Errorf("token is invalid")
	}

	return token.Claims.(*JWTClaims).Username, nil
}
