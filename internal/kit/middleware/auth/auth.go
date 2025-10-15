package auth

import (
	"context"
	"nova/internal/kit/middleware/header"

	"strings"

	"github.com/go-kratos/kratos/v2/middleware"
	"google.golang.org/grpc/metadata"
)

const (
	XProjects   = "x-projects"   //Header项目名称列表
	XRoles      = "x-roles"      //Header角色名称列表
	XUsername   = "x-username"   //Header用户名
	XWorkspaces = "x-workspaces" //Header租户名称列表
	XToken      = "x-token"      //HeaderToken
	XTwoFAToken = "x-twofa-token" //Header 二次验证token
)

type UserInfo struct {
	Projects   []string
	Roles      []string
	Workspaces []string
	Username   string
}

type AccessToken struct {
	Username  string `json:"username"`
	Status    uint32 `json:"status"`
	Token     string `json:"token"`
	ExpiresIn int64  `json:"expires_in"` // 秒级时间戳
}

type IAuth interface {
	Validate(ctx context.Context) error
	GenerateToken(playload Playload, expireTime int64) (*AccessToken, error)
	GetUsernameFromToken(ctx context.Context) (string, error)
}

func getValidator() IAuth {
	return JwtAuth{}
}

func Auth() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			err := getValidator().Validate(ctx)
			if err != nil {
				return nil, err
			}
			return handler(ctx, req)
		}
	}
}

func getTwoFAValidator() IAuth {
	return TwoFA{}
}

func AuthTwoFA() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			err := getTwoFAValidator().Validate(ctx)
			if err != nil {
				return nil, err
			}
			return handler(ctx, req)
		}
	}
}

func GetUserInfo(ctx context.Context) (*UserInfo, error) {
	userInfoKey := []string{XProjects, XRoles, XWorkspaces, XUsername}
	userInfo := &UserInfo{}
	for _, key := range userInfoKey {
		value := header.GetValuesFromContext(ctx, key)
		if key == XUsername && value == "" {
			username, err := getValidator().GetUsernameFromToken(ctx)
			if err != nil {
				return nil, err
			}
			value = username
		}
		if value == "" {
			continue
		}
		switch key {
		case XProjects:
			userInfo.Projects = strings.Split(value, ",")
		case XRoles:
			userInfo.Roles = strings.Split(value, ",")
		case XWorkspaces:
			userInfo.Workspaces = strings.Split(value, ",")
		case XUsername:
			userInfo.Username = value
		}
	}
	return userInfo, nil
}

func IsAdmin(ctx context.Context) bool {
	userInfo, err := GetUserInfo(ctx)
	if err != nil {
		return false
	}
	if userInfo.Username == "admin" {
		return true
	}

	return false
}

func getXToken(ctx context.Context) (string, error) {
	xToken := header.GetValuesFromContext(ctx, XToken)
	if xToken != "" {
		return xToken, nil
	}
	md, ok := metadata.FromOutgoingContext(ctx)
	if !ok {
		return "", nil
	}
	token := md.Get(XToken)
	if len(token) == 0 {
		return "", nil
	}
	return token[0], nil
}
