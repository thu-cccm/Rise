package resperms

import (
	"context"
	"fmt"
	"nova/internal/kit/middleware/auth"
)

const (
	RoleAiAdmin    = "ai_admin"    //智算平台管理员
	RoleSuperAdmin = "super_admin" //超级管理员
)

func IsAdminPermission(ctx context.Context) error {
	if auth.IsAdmin(ctx) {
		return nil
	}
	userInfo, err := auth.GetUserInfo(ctx)
	if err != nil {
		return fmt.Errorf("获取用户信息失败: %v", err)
	}
	for _, r := range userInfo.Roles {
		if r == RoleAiAdmin || r == RoleSuperAdmin {
			return nil
		}
	}
	return fmt.Errorf("用户没有操作的权限")
}
