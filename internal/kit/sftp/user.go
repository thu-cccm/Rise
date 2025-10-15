package sftp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const EmptyHomeDir string = "/var/lib/sftpgo/_empty_home_dir"

type Permission map[string][]string

var PublicPermissions = []string{"list", "download", "upload", "overwrite", "rename", "rename_files", "rename_dirs", "create_dirs", "create_symlinks"}

type UserSetting struct {
	HomeDir     string     `json:"home_dir"`
	QuotaSize   int64      `json:"quota_size"`
	QuotaFiles  int32      `json:"quota_files"`
	Permissions Permission `json:"permissions"`
}

type UserGroup struct {
	Name string `json:"name"`
	Type int    `json:"type"`
}

type UserFilter struct {
	MaxUploadFileSize int64 `json:"max_upload_file_size"`
}

type User struct {
	Status         int             `json:"status"`
	Username       string          `json:"username"`
	Password       string          `json:"password"`
	PublicKeys     []string        `json:"public_keys"`
	HomeDir        string          `json:"home_dir"`
	VirtualFolders []VirtualFolder `json:"virtual_folders"`
	QuotaSize      int64           `json:"quota_size"`
	QuotaFiles     int32           `json:"quota_files"`
	Permissions    Permission      `json:"permissions"`
	Filters        UserFilter      `json:"filters"`
	Groups         []UserGroup     `json:"groups"`
}

// BuildBasicAuthHeader 根据用户名和密码生成 Authorization 头
func BuildBasicAuthHeader(username, password string) string {
	auth := username + ":" + password
	encoded := base64.StdEncoding.EncodeToString([]byte(auth))
	return "Basic " + encoded
}

func (c *Client) AddUser(ctx context.Context, user *User) (*User, error) {
	b, err := json.Marshal(user)
	if err != nil {
		return nil, err
	}
	err = c.post(ctx, "/users", nil, bytes.NewBuffer(b), nil, user)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (c *Client) GetUserByName(ctx context.Context, name string) (user *User, err error) {
	err = c.get(ctx, fmt.Sprintf("/users/%s", name), nil, nil, &user)
	return
}

func (c *Client) UpdateUser(ctx context.Context, user *User) (*User, error) {
	b, err := json.Marshal(user)
	if err != nil {
		return nil, err
	}
	err = c.put(ctx, fmt.Sprintf("/users/%s", user.Username), nil, bytes.NewBuffer(b), nil, user)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (c *Client) DeleteUser(ctx context.Context, name string) error {
	return c.delete(ctx, fmt.Sprintf("/users/%s", name), nil, nil, nil)
}

func (c *Client) GetUserToken(ctx context.Context, username, password string) (string, error) {
	basicAuthToken := BuildBasicAuthHeader(username, password)
	header := http.Header{}
	header.Set("Authorization", basicAuthToken)

	type TokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresAt   string `json:"expires_at"`
	}
	var token TokenResp
	err := c.get(ctx, "/user/token", nil, header, &token)
	if err != nil {
		return "", err
	}
	return token.AccessToken, nil
}

func (c *Client) GetUserDirs(ctx context.Context, username, password, path string) ([]string, error) {
	var subDirs []string
	query := url.Values{}
	query.Add("path", path)

	token, err := c.GetUserToken(ctx, username, password)
	if err != nil {
		return nil, err
	}
	header := http.Header{}
	header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	type DirResp struct {
		Name string `json:"name"`
	}
	var dirs []DirResp
	err = c.get(ctx, "/user/dirs", query, header, &dirs)
	if err != nil {
		return nil, err
	}
	for _, dir := range dirs {
		subDirs = append(subDirs, dir.Name)
	}
	return subDirs, nil
}
