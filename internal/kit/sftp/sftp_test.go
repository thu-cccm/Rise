package sftp

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestSftp(t *testing.T) {
	clean := false

	c := NewClient("http://localhost", 8080, "2tbG4NxiwWzfLDqZt3hwzR.4bYi4HWJALACmVkV7mjSae.admin")
	ctx := context.Background()

	randName := uuid.NewString()[:8]
	folderName := "test-public-" + randName
	groupName := folderName
	username := folderName
	folder := &VirtualFolder{
		Name:       folderName,
		MappedPath: "/tmp/" + folderName,
	}
	newFolder, err := c.AddFolder(ctx, folder)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if clean {
			if err = c.DeleteFolder(ctx, folderName); err != nil {
				t.Error(err)
			}
		}
	}()
	t.Log(newFolder)

	virtualPath := "/test_" + groupName
	group := &Group{
		Name: groupName,
		UserSettings: UserSetting{
			HomeDir: EmptyHomeDir,
			Permissions: Permission{
				virtualPath: PublicPermissions,
			},
		},
		VirtualFolders: []VirtualFolder{{Name: folderName, VirtualPath: virtualPath}},
	}
	newGroup, err := c.AddGroup(ctx, group)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if clean {
			if err = c.DeleteGroup(ctx, groupName); err != nil {
				t.Error(err)
			}
		}
	}()
	t.Log(newGroup)

	user := &User{
		Status:   1,
		Username: username,
		Password: randName,
		HomeDir:  "/",
		Permissions: Permission{
			"/": {"*"},
		},
	}
	newUser, err := c.AddUser(ctx, user)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if clean {
			if err = c.DeleteUser(ctx, username); err != nil {
				t.Error(err)
			}
		}
	}()
	t.Log(newUser)
}

func TestGetUserDirs(t *testing.T) {
	c := NewClient("http://10.100.121.67", 31821, "xGtHwd4MPiqAYketyEni3n.vCeNrJomYXBFUcj2fJ42U9.admin")
	ctx := context.Background()

	dirs, err := c.GetUserDirs(ctx, "admin", "a72a2d8039", "/model")
	if err != nil {
		t.Fatal(err)
	}
	t.Log(dirs)
}
