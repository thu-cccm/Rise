package sftp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

type Group struct {
	Name           string          `json:"name"`
	UserSettings   UserSetting     `json:"user_settings"`
	VirtualFolders []VirtualFolder `json:"virtual_folders"`
}

func (c *Client) AddGroup(ctx context.Context, group *Group) (*Group, error) {
	b, err := json.Marshal(group)
	if err != nil {
		return nil, err
	}
	err = c.post(ctx, "/groups", nil, bytes.NewBuffer(b), nil, group)
	if err != nil {
		return nil, err
	}
	return group, nil
}

func (c *Client) GetGroupByName(ctx context.Context, name string) (*Group, error) {
	var group Group
	err := c.get(ctx, fmt.Sprintf("/groups/%s", name), nil, nil, &group)
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (c *Client) UpdateGroup(ctx context.Context, group *Group) (*Group, error) {
	b, err := json.Marshal(group)
	if err != nil {
		return nil, err
	}
	err = c.put(ctx, fmt.Sprintf("/groups/%s", group.Name), nil, bytes.NewBuffer(b), nil, group)
	if err != nil {
		return nil, err
	}
	return group, nil
}

func (c *Client) DeleteGroup(ctx context.Context, name string) error {
	return c.delete(ctx, fmt.Sprintf("/groups/%s", name), nil, nil, nil)
}
