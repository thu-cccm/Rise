package oci

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"nova/internal/biz"

	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	coreConfig "github.com/huaweicloud/huaweicloud-sdk-go-v3/core/config"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"
	swr "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/swr/v2"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/swr/v2/model"
	swrModel "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/swr/v2/model"
	swrRegion "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/swr/v2/region"
)

type Swr struct{}

type Platform struct {
	Architecture string `json:"architecture"`
	OS           string `json:"os"`
}
type Manifest struct {
	Platform Platform `json:"platform"`
}
type Manifests struct {
	Manifests []Manifest `json:"manifests"`
}

func NewOCISwr() *Swr {
	return &Swr{}
}

func (o *Swr) GetType() biz.RegistryType {
	return biz.RegistryTypeSWR
}

func (o *Swr) CheckRepositoryAuth(
	_ context.Context,
	_ *biz.Repository,
	registry *biz.Registry,
	secret *biz.Secret,
) error {
	swr := secret.Data.SWR
	_, err := o.swrClient(
		swr.AccessKey,
		swr.SecretKey,
		swr.RegionID,
		registry.InsecureSkipVerify,
	)

	return err
}

func (o *Swr) GetRepositoryDetails(
	_ context.Context,
	repository *biz.Repository,
	registry *biz.Registry,
	secret *biz.Secret,
) (infos []biz.ImageInfo, err error) {
	swr := secret.Data.SWR
	client, err := o.swrClient(
		swr.AccessKey,
		swr.SecretKey,
		swr.RegionID,
		registry.InsecureSkipVerify,
	)
	if err != nil {
		return nil, err
	}

	projectName, repositoryName, err := parseRepository(registry.Domain, repository.Name)
	if err != nil {
		return nil, err
	}

	response, err := client.ListRepositoryTags(&swrModel.ListRepositoryTagsRequest{
		Namespace:  projectName,
		Repository: strings.ReplaceAll(repositoryName, "/", "$"),
	})
	if err != nil {
		return nil, err
	}

	parsedURL, err := url.Parse(registry.Domain)
	if err != nil {
		return nil, err
	}
	hostname := parsedURL.Host

	for _, detail := range *response.Body {
		detailBytes, err := utils.Marshal(detail)
		if err != nil {
			return nil, err
		}

		infos = append(infos, biz.ImageInfo{
			Artifact: fmt.Sprintf("%s/%s:%s", hostname, repository.Name, detail.Tag),
			Arch:     o.getArchsFromManifest(detail.Manifest, detail.TagType),
			Size:     detail.Size,
			Detail:   string(detailBytes),
		})
	}
	return infos, nil
}

func (o *Swr) getArchsFromManifest(manifest string, tagType int64) []string {
	var archs []string
	if tagType == 1 {
		var manifestList Manifests
		err := json.Unmarshal([]byte(manifest), &manifestList)
		if err != nil {
			return archs
		}
		for _, m := range manifestList.Manifests {
			archs = append(archs, m.Platform.Architecture)
		}
		return archs
	}
	return archs
}

func (o *Swr) GetImageDetail(
	_ context.Context,
	image *biz.Image,
	_ *biz.Repository,
	registry *biz.Registry,
	secret *biz.Secret,
) (info biz.ImageInfo, err error) {
	swr := secret.Data.SWR
	client, err := o.swrClient(
		swr.AccessKey,
		swr.SecretKey,
		swr.RegionID,
		registry.InsecureSkipVerify,
	)
	if err != nil {
		return info, err
	}

	projectName, repositoryName, reference, err := parseArtifact(registry.Domain, image.Artifact)
	if err != nil {
		return info, err
	}

	filter := fmt.Sprint("tag::", reference)

	response, err := client.ListRepositoryTags(&model.ListRepositoryTagsRequest{
		Namespace:  projectName,
		Repository: strings.ReplaceAll(repositoryName, "/", "$"),
		Filter:     &filter,
	})
	if err != nil {
		return info, err
	}
	if response.Body == nil || len(*response.Body) == 0 {
		return info, biz.ErrImageNotFound
	}
	detail := (*response.Body)[0]

	detailBytes, err := utils.Marshal(detail)
	if err != nil {
		return info, err
	}

	return biz.ImageInfo{
		Artifact: image.Artifact,
		Arch:     o.getArchsFromManifest(detail.Manifest, detail.TagType),
		Size:     detail.Size,
		Detail:   string(detailBytes),
	}, nil
}

func (o *Swr) GetProjects(
	ctx context.Context,
	registry *biz.Registry,
	secret *biz.Secret,
	nameFilter string,
) (projectNames []string, err error) {
	swr := secret.Data.SWR
	client, err := o.swrClient(
		swr.AccessKey,
		swr.SecretKey,
		swr.RegionID,
		registry.InsecureSkipVerify,
	)
	if err != nil {
		return nil, err
	}

	namespacesResponse, err := client.ListNamespaces(&model.ListNamespacesRequest{})
	if err != nil {
		return nil, err
	}

	namespaces := *namespacesResponse.Namespaces
	projectNames = make([]string, 0, len(namespaces))
	for _, namespace := range namespaces {
		projectNames = append(projectNames, namespace.Name)
	}
	return projectNames, nil
}

func (o *Swr) GetRepositories(
	ctx context.Context,
	registry *biz.Registry,
	secret *biz.Secret,
	projectName string,
) (repositoryNames []string, err error) {
	swr := secret.Data.SWR
	client, err := o.swrClient(
		swr.AccessKey,
		swr.SecretKey,
		swr.RegionID,
		registry.InsecureSkipVerify,
	)
	if err != nil {
		return nil, err
	}

	repositoriesResponse, err := client.ListReposDetails(&model.ListReposDetailsRequest{
		Namespace: &projectName,
	})
	if err != nil {
		return nil, err
	}

	repositories := *repositoriesResponse.Body
	repositoryNames = make([]string, 0, len(repositories))
	for _, repository := range repositories {
		repositoryNames = append(repositoryNames, repository.Name)
	}
	return repositoryNames, nil
}

func (o *Swr) swrClient(ak, sk, regionID string, insecureSkipVerify bool) (*swr.SwrClient, error) {
	auth, err := basic.NewCredentialsBuilder().
		WithAk(ak).
		WithSk(sk).
		SafeBuild()
	if err != nil {
		return nil, err
	}

	region, err := swrRegion.SafeValueOf(regionID)
	if err != nil {
		return nil, err
	}

	httpConfig := coreConfig.DefaultHttpConfig().
		WithIgnoreSSLVerification(insecureSkipVerify)

	hcClient, err := swr.SwrClientBuilder().
		WithRegion(region).
		WithCredential(auth).
		WithHttpConfig(httpConfig).
		SafeBuild()
	if err != nil {
		return nil, err
	}

	return swr.NewSwrClient(hcClient), nil
}
