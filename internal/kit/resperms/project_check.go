package resperms

import (
	"context"
	"fmt"
	"nova/internal/kit/middleware/auth"
)

// 检查用户是否有该项目权限
func CheckUserProject(ctx context.Context, projectName string) error {
	if auth.IsAdmin(ctx) {
		return nil
	}
	userInfo, err := auth.GetUserInfo(ctx)
	if err != nil {
		return fmt.Errorf("获取用户信息失败: %v", err)
	}

	// 检查用户是否有该项目权限
	for _, userProject := range userInfo.Projects {
		if userProject == projectName {
			return nil
		}
	}

	return fmt.Errorf("用户没有访问项目 %s 的权限", projectName)
}
