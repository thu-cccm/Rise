package biz

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/kit/middleware/auth"
	"nova/internal/kit/resperms"
	"nova/internal/kit/sftp"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/wrapperspb"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

type SftpUser struct {
	ID   int64
	UUID uuid.UUID

	Username string
	Password string
	Edges    SftpEdges

	IsDeleted bool
	CreatedAt time.Time
	UpdatedAt time.Time

	// relative columns
	DataStorageIDs []int64
	SecretIDs      []int64
}

type SftpEdges struct {
	DataStorages []*DataStorage
	Secrets      []*Secret
}

type SftpUsecase struct {
	repo        SftpUserRepo
	dataStorage *DataStorageUsecase
	secret      *SecretUsecase

	log         *log.Helper
	handleError *cerrors.HandleError
}

type SftpUserRepo interface {
	Create(ctx context.Context, bizSftp *SftpUser) error
	Update(ctx context.Context, bizSftp *SftpUser) error
	Detail(ctx context.Context, uuid uuid.UUID) (*SftpUser, error)
	Exist(ctx context.Context, uuid uuid.UUID) (bool, error)
}

func NewSftpUsecase(
	logger log.Logger,

	repo SftpUserRepo,
	dataStorage *DataStorageUsecase,
	secret *SecretUsecase,
) *SftpUsecase {
	return &SftpUsecase{
		repo:        repo,
		dataStorage: dataStorage,
		secret:      secret,

		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

func (u *SftpUsecase) getSftpClient() *sftp.Client {
	port, err := strconv.Atoi(os.Getenv("SFTP_PORT"))
	if err != nil {
		return nil
	}
	return sftp.NewClient(os.Getenv("SFTP_HOST"), int32(port), os.Getenv("SFTP_API_KEY"))
}

func (u *SftpUsecase) GenerateUUID(sftp *SftpUser) uuid.UUID {
	return kit.GeneratorUUID(sftp.Username)
}

type CreateSftpVO struct {
	DataStorageUUIDs []uuid.UUID
	SecretUUIDs      []uuid.UUID
}

func (u *SftpUsecase) Create(ctx context.Context, vo *CreateSftpVO) (*SftpUser, error) {
	info, err := auth.GetUserInfo(ctx)
	if err != nil {
		return nil, u.handleError.ErrPermissionDenied(ctx, err)
	}

	bizSftp := &SftpUser{
		Username: info.Username,
		Password: u.generatePassword(),
	}
	bizSftp.UUID = u.GenerateUUID(bizSftp)

	bizSftp.DataStorageIDs, bizSftp.SecretIDs, err = u.relativeUUIDsToIds(ctx, vo.DataStorageUUIDs, vo.SecretUUIDs)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	if exist, err := u.repo.Exist(ctx, bizSftp.UUID); err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	} else if exist {
		return nil, u.handleError.ErrAlreadyExists(ctx, fmt.Errorf("username=%s", bizSftp.Username))
	}
	if err := u.repo.Create(ctx, bizSftp); err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	bizSftp, err = u.repo.Detail(ctx, bizSftp.UUID)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	if err := u.applySftp(ctx, bizSftp); err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	return bizSftp, nil
}

type UpdateSftpVO struct {
	DataStorageUUIDs []uuid.UUID
	SecretUUIDs      []uuid.UUID
}

func (u *SftpUsecase) Update(ctx context.Context, vo *UpdateSftpVO) (*SftpUser, error) {
	info, err := auth.GetUserInfo(ctx)
	if err != nil {
		return nil, u.handleError.ErrPermissionDenied(ctx, err)
	}

	uuid := u.GenerateUUID(&SftpUser{Username: info.Username})
	bizSftp, err := u.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, u.handleError.ErrInvalidInput(ctx, err)
	}

	bizSftp.DataStorageIDs, bizSftp.SecretIDs, err = u.relativeUUIDsToIds(ctx, vo.DataStorageUUIDs, vo.SecretUUIDs)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	if err := u.repo.Update(ctx, bizSftp); err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	bizSftp, err = u.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	if err := u.applySftp(ctx, bizSftp); err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}

	return bizSftp, nil
}

func (u *SftpUsecase) ResetPassword(ctx context.Context) error {
	info, err := auth.GetUserInfo(ctx)
	if err != nil {
		return u.handleError.ErrPermissionDenied(ctx, err)
	}

	uuid := u.GenerateUUID(&SftpUser{Username: info.Username})

	// 更新密码
	bizSftp, err := u.repo.Detail(ctx, uuid)

	if err != nil {
		return u.handleError.ErrInternal(ctx, err)
	}

	bizSftp.Password = u.generatePassword()

	if err := u.applySftp(ctx, bizSftp); err != nil {
		return u.handleError.ErrInternal(ctx, err)
	}

	for _, ds := range bizSftp.Edges.DataStorages {
		bizSftp.DataStorageIDs = append(bizSftp.DataStorageIDs, ds.ID)
	}

	for _, secret := range bizSftp.Edges.Secrets {
		bizSftp.SecretIDs = append(bizSftp.SecretIDs, secret.ID)
	}

	if err := u.repo.Update(ctx, bizSftp); err != nil {
		return u.handleError.ErrInternal(ctx, err)
	}

	return nil
}

func (u *SftpUsecase) generatePassword() string {
	return strings.ReplaceAll(kit.GeneratorUUID(time.Now().String()).String(), "-", "")[:10]
}

func (u *SftpUsecase) Search(ctx context.Context) ([]*SftpUser, error) {
	info, err := auth.GetUserInfo(ctx)
	if err != nil {
		return nil, u.handleError.ErrPermissionDenied(ctx, err)
	}
	uuid := u.GenerateUUID(&SftpUser{Username: info.Username})
	bizSftp, err := u.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, nil
	}

	return []*SftpUser{bizSftp}, nil
}

func (u *SftpUsecase) TotalCount(ctx context.Context) (int64, error) {
	info, err := auth.GetUserInfo(ctx)
	if err != nil {
		return 0, u.handleError.ErrPermissionDenied(ctx, err)
	}
	uuid := u.GenerateUUID(&SftpUser{Username: info.Username})
	exist, err := u.repo.Exist(ctx, uuid)
	if err != nil {
		return 0, u.handleError.ErrInternal(ctx, err)
	}
	if !exist {
		return 0, nil
	}
	return 1, nil
}

func (u *SftpUsecase) Detail(ctx context.Context, uuid uuid.UUID) (*SftpUser, error) {
	bizSftp, err := u.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	return bizSftp, nil
}

type SftpSecret struct {
	Username string
	Password string
}

func (u *SftpUsecase) SecretInfo(ctx context.Context) (*SftpSecret, error) {
	info, err := auth.GetUserInfo(ctx)
	if err != nil {
		return nil, u.handleError.ErrPermissionDenied(ctx, err)
	}
	uuid := u.GenerateUUID(&SftpUser{Username: info.Username})
	bizSftp, err := u.repo.Detail(ctx, uuid)
	if err != nil {
		return nil, u.handleError.ErrInternal(ctx, err)
	}
	return kit.AutoCopy(new(SftpSecret), bizSftp)
}

func (u *SftpUsecase) relativeUUIDsToIds(ctx context.Context, dataStorageUUIDs []uuid.UUID, secretUUIDs []uuid.UUID) ([]int64, []int64, error) {
	var dataStorageIDs, secretIDs []int64
	if len(dataStorageUUIDs) > 0 {
		dataStorages, err := u.dataStorage.List(ctx, &ListDataStorageParams{
			UUIDs: dataStorageUUIDs,
		}, nil)
		if err != nil {
			return nil, nil, u.handleError.ErrInternal(ctx, err)
		}
		dataStorages = kit.FilterFunc(dataStorages, func(ds *DataStorage) bool {
			if ds.Mode != taskv1.StorageEngineModeStatic || ds.RemotePath == "" {
				return false
			}
			return ds.Scope == taskv1.StorageEngineScopePublic || resperms.CheckUserProject(ctx, ds.Namespace) == nil
		})
		dataStorageIDs = kit.MapFunc(dataStorages, func(ds *DataStorage) int64 { return ds.ID })
	}

	if len(secretUUIDs) > 0 {
		secrets, err := u.secret.List(ctx, &ListSecretParams{
			UUIDs: secretUUIDs,
			Type:  wrapperspb.String(string(SecretTypeSSH)),
		}, nil)
		if err != nil {
			return nil, nil, u.handleError.ErrInternal(ctx, err)
		}
		secrets = kit.FilterFunc(secrets, func(s *Secret) bool {
			user, err := auth.GetUserInfo(ctx)
			if err != nil {
				return false
			}
			return s.Scope == string(SecretPersonal) && user.Username == s.Creator
		})
		secretIDs = kit.MapFunc(secrets, func(s *Secret) int64 { return s.ID })
	}

	return dataStorageIDs, secretIDs, nil
}

func (u *SftpUsecase) applySftp(ctx context.Context, bizSftp *SftpUser) error {
	client := u.getSftpClient()

	groups := make(map[string]*sftp.Group)
	for _, ds := range bizSftp.Edges.DataStorages {
		name := ds.UUID.String()
		if ds.RemotePath == "" {
			continue
		}
		// todo: fy 不在这个项目里面的时候
		if err := u.sftpApplyFolder(ctx, client, &sftp.VirtualFolder{
			Name:       name,
			MappedPath: ds.RemotePath,
		}); err != nil {
			return err
		}

		groupName := ds.UUID.String()
		var virtualPath string
		var permissions []string
		switch ds.Scope {
		case taskv1.StorageEngineScopeTenant:
			virtualPath = "/" + ds.Name + "_" + ds.WorkspaceName + "_" + ds.Namespace
			permissions = []string{"*"}
		case taskv1.StorageEngineScopePublic:
			virtualPath = "/" + ds.Name
			permissions = []string{"*"}
			groupName = groupName + "-public"
		}

		group, ok := groups[groupName]
		if !ok {
			group = &sftp.Group{
				Name: groupName,
				UserSettings: sftp.UserSetting{
					HomeDir:     fmt.Sprintf("%s/%s", sftp.EmptyHomeDir, bizSftp.Username),
					Permissions: sftp.Permission{},
				},
			}
			groups[groupName] = group
		}
		group.UserSettings.Permissions[virtualPath] = permissions
		group.VirtualFolders = append(group.VirtualFolders, sftp.VirtualFolder{
			Name:        name,
			VirtualPath: virtualPath,
		})
	}

	groupList := make([]sftp.UserGroup, 0, len(groups))
	for _, group := range groups {
		if err := u.sftpApplyGroup(ctx, client, group); err != nil {
			return err
		}
		groupList = append(groupList, sftp.UserGroup{
			Name: group.Name,
			Type: 2,
		})
	}

	if err := u.sftpApplyUser(ctx, client, &sftp.User{
		Status:      1,
		Username:    bizSftp.Username,
		Password:    bizSftp.Password,
		PublicKeys:  kit.MapFunc(bizSftp.Edges.Secrets, func(s *Secret) string { return s.Data.SSH.PublicKey }),
		HomeDir:     fmt.Sprintf("%s/%s", sftp.EmptyHomeDir, bizSftp.Username),
		Permissions: sftp.Permission{"/": []string{"*"}},
		Groups:      groupList,
	}); err != nil {
		return err
	}

	return nil
}

func (u *SftpUsecase) sftpApplyFolder(ctx context.Context, client *sftp.Client, folder *sftp.VirtualFolder) error {
	findFolder, err := client.GetFolderByName(ctx, folder.Name)
	if err == nil {
		findFolder.MappedPath = folder.MappedPath
		_, err = client.UpdateFolder(ctx, findFolder)
		return err
	}
	_, err = client.AddFolder(ctx, folder)
	return err
}

func (u *SftpUsecase) sftpApplyGroup(ctx context.Context, client *sftp.Client, group *sftp.Group) error {
	findGroup, err := client.GetGroupByName(ctx, group.Name)
	if err == nil {
		findGroup.UserSettings.Permissions = kit.MergeMap(findGroup.UserSettings.Permissions, group.UserSettings.Permissions)
		findGroup.VirtualFolders = append(findGroup.VirtualFolders, group.VirtualFolders...)
		findGroup.VirtualFolders = kit.UniqBy(findGroup.VirtualFolders, func(folder sftp.VirtualFolder) string {
			return folder.Name
		})
		_, err = client.UpdateGroup(ctx, findGroup)
		return err
	}
	_, err = client.AddGroup(ctx, group)
	return err
}

func (u *SftpUsecase) sftpApplyUser(ctx context.Context, client *sftp.Client, user *sftp.User) error {
	findUser, err := client.GetUserByName(ctx, user.Username)
	if err == nil {
		findUser.Password = user.Password
		findUser.PublicKeys = user.PublicKeys
		findUser.Groups = user.Groups
		_, err = client.UpdateUser(ctx, findUser)
		return err
	}
	_, err = client.AddUser(ctx, user)
	return err
}

func (u *SftpUsecase) ListModelNames(ctx context.Context) ([]string, error) {
	user, err := u.Detail(ctx, u.GenerateUUID(&SftpUser{Username: "admin"}))
	if err != nil {
		return nil, err
	}
	dirs, err := u.getSftpClient().GetUserDirs(ctx, user.Username, user.Password, "/model")
	if err != nil {
		return nil, err
	}
	filteredDirs := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		if len(dir) > 0 && dir[0] == '.' {
			continue
		}
		filteredDirs = append(filteredDirs, dir)
	}
	return filteredDirs, nil
}
