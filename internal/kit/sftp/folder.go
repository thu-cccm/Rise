package sftp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

type FileSystem struct {
	Provider int
}

type VirtualFolder struct {
	Name        string     `json:"name"`
	MappedPath  string     `json:"mapped_path"`
	Filesystem  FileSystem `json:"filesystem"`
	VirtualPath string     `json:"virtual_path"`
}

func (c *Client) AddFolder(ctx context.Context, folder *VirtualFolder) (*VirtualFolder, error) {
	b, err := json.Marshal(folder)
	if err != nil {
		return nil, err
	}
	err = c.post(ctx, "/folders", nil, bytes.NewBuffer(b), nil, folder)
	if err != nil {
		return nil, err
	}
	return folder, nil
}

func (c *Client) GetFolderByName(ctx context.Context, name string) (*VirtualFolder, error) {
	var folder VirtualFolder
	err := c.get(ctx, fmt.Sprintf("/folders/%s", name), nil, nil, &folder)
	if err != nil {
		return nil, err
	}
	return &folder, nil
}

func (c *Client) UpdateFolder(ctx context.Context, folder *VirtualFolder) (*VirtualFolder, error) {
	b, err := json.Marshal(folder)
	if err != nil {
		return nil, err
	}
	err = c.put(ctx, fmt.Sprintf("/folders/%s", folder.Name), nil, bytes.NewBuffer(b), nil, folder)
	if err != nil {
		return nil, err
	}
	return folder, nil
}

func (c *Client) DeleteFolder(ctx context.Context, name string) error {
	return c.delete(ctx, fmt.Sprintf("/folders/%s", name), nil, nil, nil)
}
