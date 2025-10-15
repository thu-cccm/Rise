package resperms

import (
	"context"
	"fmt"
	"nova/internal/kit/middleware/auth"
)

// 检查用户是否有该工作空间权限
func CheckUserWorkspace(ctx context.Context, workspaceName string) error {
	if auth.IsAdmin(ctx) {
		return nil
	}
	userInfo, err := auth.GetUserInfo(ctx)
	if err != nil {
		return fmt.Errorf("获取用户信息失败: %v", err)
	}

	// 检查用户是否有该工作空间权限
	for _, userWorkspaces := range userInfo.Workspaces {
		if userWorkspaces == workspaceName {
			return nil
		}
	}

	return fmt.Errorf("用户没有操作命名空间 %s 的权限", workspaceName)
}
