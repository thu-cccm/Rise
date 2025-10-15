package biz

import (
	"context"
)

type ImageInfo struct {
	Artifact string
	Arch     []string
	Size     int64
	Detail   string
	Tag      string
}

type OCI interface {
	GetType() RegistryType
	CheckRepositoryAuth(ctx context.Context, repository *Repository, registry *Registry, secret *Secret) error
	GetRepositoryDetails(ctx context.Context, repository *Repository, registry *Registry, secret *Secret) (infos []ImageInfo, err error)
	GetImageDetail(ctx context.Context, image *Image, repository *Repository, registry *Registry, secret *Secret) (info ImageInfo, err error)
	GetProjects(ctx context.Context, registry *Registry, secret *Secret, nameFilter string) (projectNames []string, err error)
	GetRepositories(ctx context.Context, registry *Registry, secret *Secret, projectName string) (repositoryNames []string, err error)
}

type OCIFactory interface {
	GetOCI(registryType RegistryType) (oci OCI, err error)
}
