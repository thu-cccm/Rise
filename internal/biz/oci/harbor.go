package oci

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"nova/internal/biz"

	goharbor "github.com/mittwald/goharbor-client/v5/apiv2"
	"github.com/mittwald/goharbor-client/v5/apiv2/model"
)

type Harbor struct{}

func NewOCIHarbor() *Harbor {
	return &Harbor{}
}

func (o *Harbor) GetType() biz.RegistryType {
	return biz.RegistryTypeHarbor
}

func (o *Harbor) CheckRepositoryAuth(
	ctx context.Context,
	_ *biz.Repository,
	registry *biz.Registry,
	secret *biz.Secret,
) error {
	account := secret.Data.Account
	username, password := account.Username, account.Password

	ociClient, err := o.ociClient(registry.Domain, username, password, registry.InsecureSkipVerify)
	if err != nil {
		return err
	}

	_, err = ociClient.GetCurrentUserInfo(ctx)
	return err
}

func (o *Harbor) GetRepositoryDetails(
	ctx context.Context,
	repository *biz.Repository,
	registry *biz.Registry,
	secret *biz.Secret,
) (infos []biz.ImageInfo, err error) {
	account := secret.Data.Account
	username, password := account.Username, account.Password

	ociClient, err := o.ociClient(registry.Domain, username, password, registry.InsecureSkipVerify)
	if err != nil {
		return nil, err
	}

	projectName, repositoryName, err := parseRepository(registry.Domain, repository.Name)
	if err != nil {
		return nil, err
	}

	details, err := ociClient.ListArtifacts(ctx, projectName, url.PathEscape(repositoryName))
	if err != nil {
		return nil, err
	}

	parsedURL, err := url.Parse(registry.Domain)
	if err != nil {
		return nil, err
	}
	hostname := parsedURL.Host

	for _, detail := range details {
		if len(detail.Tags) == 0 {
			continue
		}

		detailBytes, err := json.Marshal(detail)
		if err != nil {
			return nil, err
		}

		for _, tag := range detail.Tags {
			infos = append(infos, biz.ImageInfo{
				Artifact: fmt.Sprintf("%s/%s:%s", hostname, repository.Name, tag.Name),
				Arch:     o.getArch(detail),
				Size:     detail.Size,
				Detail:   string(detailBytes),
			})
		}
	}
	return infos, nil
}

func (o *Harbor) getArch(artifact *model.Artifact) []string {
	arch := []string{}
	if len(artifact.References) > 0 {
		for _, reference := range artifact.References {
			arch = append(arch, reference.Platform.Architecture)
		}
	} else {
		archIntr, ok := artifact.ExtraAttrs["architecture"]
		if ok {
			arch = append(arch, archIntr.(string))
		}
	}
	return arch
}

func (o *Harbor) GetImageDetail(
	ctx context.Context,
	image *biz.Image,
	_ *biz.Repository,
	registry *biz.Registry,
	secret *biz.Secret,
) (info biz.ImageInfo, err error) {
	account := secret.Data.Account
	username, password := account.Username, account.Password
	ociClient, err := o.ociClient(registry.Domain, username, password, registry.InsecureSkipVerify)
	if err != nil {
		return info, err
	}

	projectName, repositoryName, reference, err := parseArtifact(registry.Domain, image.Artifact)
	if err != nil {
		return info, err
	}
	detail, err := ociClient.GetArtifact(ctx, projectName, url.PathEscape(repositoryName), reference)
	if err != nil {
		return info, err
	}

	detailBytes, err := json.Marshal(detail)
	if err != nil {
		return info, err
	}

	return biz.ImageInfo{
		Artifact: image.Artifact,
		Arch:     o.getArch(detail),
		Size:     detail.Size,
		Detail:   string(detailBytes),
	}, nil
}

func (o *Harbor) GetProjects(
	ctx context.Context,
	registry *biz.Registry,
	secret *biz.Secret,
	nameFilter string,
) (projectNames []string, err error) {
	ociClient, err := o.ociClient(registry.Domain,
		secret.Data.Account.Username,
		secret.Data.Account.Password,
		registry.InsecureSkipVerify)
	if err != nil {
		return nil, err
	}

	originalProjects, err := ociClient.ListProjects(ctx, nameFilter)
	if err != nil {
		return nil, err
	}

	projectNames = make([]string, 0, len(originalProjects))
	for _, project := range originalProjects {
		projectNames = append(projectNames, project.Name)
	}
	return projectNames, nil
}

func (o *Harbor) GetRepositories(
	ctx context.Context,
	registry *biz.Registry,
	secret *biz.Secret,
	projectName string,
) (repositoryNames []string, err error) {
	ociClient, err := o.ociClient(registry.Domain,
		secret.Data.Account.Username,
		secret.Data.Account.Password,
		registry.InsecureSkipVerify)
	if err != nil {
		return nil, err
	}

	originalRepositories, err := ociClient.ListRepositories(ctx, projectName)
	if err != nil {
		return nil, err
	}

	repositoryNames = make([]string, 0, len(originalRepositories))
	for _, repository := range originalRepositories {
		repositoryName := repository.Name
		if strings.HasPrefix(repository.Name, projectName+"/") {
			repositoryName = repository.Name[len(projectName)+1:]
		}
		repositoryNames = append(repositoryNames, repositoryName)
	}
	return repositoryNames, nil
}

func (o *Harbor) ociClient(
	domain, username, password string, insecureSkipVerify bool,
) (*goharbor.RESTClient, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: insecureSkipVerify}
	httpClient := &http.Client{Transport: transport}

	return goharbor.NewRESTClientForHostWithClient(fmt.Sprintf("%s/api", domain), username, password, nil, httpClient)
}
