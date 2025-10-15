package auth

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"nova/internal/kit/middleware/header"
	pb "nova/protos/auc/v1"

	"github.com/golang-jwt/jwt/v5"
)

const (
	TwoFASecretEnvVariable = "TWO_FA_SECRET"
	DefaultTwoFASecret     = "20f9d30c7ed1cee7c7476dc489f6694285eccab0f3111f094a2d2ab249e9657d"
	DefaultExpirationMin   = 30
)

type TwoFAPayload struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type TwoFA struct {
}

func (t TwoFA) getTwoFAToken(ctx context.Context) (string, error) {
	tokenString := header.GetValuesFromContext(ctx, XTwoFAToken)
	if tokenString != "" {
		return tokenString, nil
	}
	return "", pb.ErrorTwoFaError("未二次验证，请二次验证后重试")
}

// 从环境变量中取出密钥
func (t TwoFA) getTwoFASecret() []byte {
	secret := os.Getenv(TwoFASecretEnvVariable)
	if secret == "" {
		secret = DefaultTwoFASecret
	}

	return []byte(secret)
}

func (t TwoFA) Validate(ctx context.Context) error {
	// 获取token字符串
	tokenString, err := t.getTwoFAToken(ctx)
	if err != nil {
		return err
	}

	token, err := jwt.ParseWithClaims(tokenString, &TwoFAPayload{}, func(token *jwt.Token) (interface{}, error) {
		return t.getTwoFASecret(), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		if strings.Contains(err.Error(), jwt.ErrTokenExpired.Error()) {
			return pb.ErrorTwoFaError("二次验证已过期，请重新验证")
		}
		return pb.ErrorTwoFaError("二次验证 token解析失败: %w", err)
	}

	if !token.Valid {
		return pb.ErrorTwoFaError("二次验证 token非法")
	}

	tokenUsername := token.Claims.(*TwoFAPayload).Username
	username := header.GetValuesFromContext(ctx, XUsername)
	if username != tokenUsername {
		return pb.ErrorTwoFaError("二次验证 token和登录用户不匹配，请重新二次验证")
	}
	header.SetValuesToContext(ctx, XTwoFAToken, tokenString)
	return nil
}

func (t TwoFA) GenerateToken(playload Playload, expireTime int64) (*AccessToken, error) {
	if expireTime == -1 {
		expireTime = DefaultExpirationMin
	}
	twoFASecret := t.getTwoFASecret()
	now := time.Now()
	expiresAt := now.Add(time.Duration(expireTime) * time.Second)

	claims := TwoFAPayload{
		Username: playload.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    Issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(twoFASecret)
	if err != nil {
		return nil, pb.ErrorTwoFaError("二次验证失败：: %s", err.Error())
	}

	return &AccessToken{
		Username:  playload.Username,
		Token:     tokenStr,
		ExpiresIn: expiresAt.Unix(),
	}, nil
}

func (t TwoFA) GetUsernameFromToken(ctx context.Context) (string, error) {
	xToken, err := getXToken(ctx)
	if err != nil {
		return "", err
	}
	token, err := jwt.ParseWithClaims(xToken, &JWTClaims{},
		func(token *jwt.Token) (interface{}, error) {
			return t.getTwoFASecret(), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)

	if err != nil {
		return "", fmt.Errorf("token verification failed: %w", err)
	}

	if !token.Valid {
		return "", fmt.Errorf("token is invalid")
	}

	return token.Claims.(*JWTClaims).Username, nil
}
