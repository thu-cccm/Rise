package oci

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"nova/internal/biz"
)

func NewOCIJFrog() *JFrog {
	return &JFrog{}
}

type JFrog struct {
}

// jfrogClient encapsulates JFrog REST API operations.
// It provides methods to interact with JFrog Artifactory repositories.
type jfrogClient struct {
	baseURL  string
	username string
	password string
	client   *http.Client
}

// NewJfrogClient creates a new jfrogClient instance with the specified configuration.
func NewJfrogClient(baseURL, username, password string) *jfrogClient {
	return &jfrogClient{
		baseURL:  baseURL + "/artifactory",
		username: username,
		password: password,
		client:   http.DefaultClient,
	}
}

// NewJfrogClientWithHTTPClient creates a new jfrogClient instance with a custom HTTP client.
func NewJfrogClientWithHTTPClient(baseURL, username, password string, httpClient *http.Client) *jfrogClient {
	return &jfrogClient{
		baseURL:  baseURL + "/artifactory",
		username: username,
		password: password,
		client:   httpClient,
	}
}

func (o *JFrog) GetType() biz.RegistryType {
	return biz.RegistryTypeJFrog
}

func (o *JFrog) CheckRepositoryAuth(ctx context.Context, repository *biz.Repository, registry *biz.Registry, secret *biz.Secret) error {
	jfrogClient := NewJfrogClient(registry.Domain, secret.Data.Account.Username, secret.Data.Account.Password)
	return jfrogClient.CheckAuth()
}

func (o *JFrog) GetRepositoryDetails(ctx context.Context, repository *biz.Repository, registry *biz.Registry, secret *biz.Secret) (infos []biz.ImageInfo, err error) {
	jfrogClient := NewJfrogClient(registry.Domain, secret.Data.Account.Username, secret.Data.Account.Password)
	if jfrogClient.CheckAuth() != nil {
		return nil, fmt.Errorf("authentication failed")
	}
	projectName, repositoryName, err := parseRepository(registry.Domain, repository.Name)
	if err != nil {
		return nil, err
	}
	images, err := jfrogClient.getImagesByRepo(projectName, repositoryName)
	if err != nil {
		return nil, err
	}
	parsedURL, err := url.Parse(registry.Domain)
	if err != nil {
		return nil, err
	}
	hostname := parsedURL.Host
	for _, image := range images {
		infos = append(infos, biz.ImageInfo{
			Artifact: fmt.Sprintf("%s/%s:%s", hostname, repository.Name, image.Tag),
			Arch:     image.Arch,
			Size:     image.Size,
			Detail:   image.Details,
		})
	}
	return infos, nil
}
func (o *JFrog) GetImageDetail(ctx context.Context, image *biz.Image, repository *biz.Repository, registry *biz.Registry, secret *biz.Secret) (info biz.ImageInfo, err error) {
	jfrogClient := NewJfrogClient(registry.Domain, secret.Data.Account.Username, secret.Data.Account.Password)
	if jfrogClient.CheckAuth() != nil {
		return biz.ImageInfo{}, fmt.Errorf("authentication failed")
	}
	projectName, repositoryName, reference, err := parseArtifact(registry.Domain, image.Artifact)
	if err != nil {
		return biz.ImageInfo{}, err
	}
	imageInfo, err := jfrogClient.getImageByTag(projectName, repositoryName, reference)
	if err != nil {
		return biz.ImageInfo{}, err
	}
	parsedURL, err := url.Parse(registry.Domain)
	if err != nil {
		return biz.ImageInfo{}, err
	}
	hostname := parsedURL.Host
	info = biz.ImageInfo{
		Artifact: fmt.Sprintf("%s/%s:%s", hostname, repository.Name, image.Name),
		Arch:     imageInfo.Arch,
		Size:     imageInfo.Size,
		Detail:   imageInfo.Details,
	}
	return info, nil
}

func (o *JFrog) GetProjects(ctx context.Context, registry *biz.Registry, secret *biz.Secret, nameFilter string) (projectNames []string, err error) {
	jfrogClient := NewJfrogClient(registry.Domain, secret.Data.Account.Username, secret.Data.Account.Password)
	if jfrogClient.CheckAuth() != nil {
		return nil, fmt.Errorf("authentication failed")
	}
	projects, err := jfrogClient.getProjects()
	if err != nil {
		return nil, err
	}
	for _, project := range projects {
		projectNames = append(projectNames, project.Key)
	}
	return projectNames, nil
}

func (o *JFrog) GetRepositories(ctx context.Context, registry *biz.Registry, secret *biz.Secret, projectName string) (repositoryNames []string, err error) {
	jfrogClient := NewJfrogClient(registry.Domain, secret.Data.Account.Username, secret.Data.Account.Password)
	if jfrogClient.CheckAuth() != nil {
		return nil, fmt.Errorf("authentication failed")
	}
	repositories, err := jfrogClient.getRepositories(projectName)
	if err != nil {
		return nil, err
	}
	for _, repository := range repositories {
		repositoryNames = append(repositoryNames, repository.Name)
	}
	return repositoryNames, nil
}

type JfrogProject struct {
	Key  string `json:"key"`
	Type string `json:"type"`
}

type JfrogRepository struct {
	Name string `json:"name"`
}

type JfrogImage struct {
	Repo    string   `json:"repo"`
	Tag     string   `json:"tag"`
	Arch    []string `json:"arch"`
	Size    int64    `json:"size"`
	Details string   `json:"details"`
}

// doRequest performs HTTP requests with authentication and custom headers.
func (c *jfrogClient) doRequest(method, url string, headers map[string]string) (*http.Response, error) {
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, err
	}

	req.SetBasicAuth(c.username, c.password)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// getProjects retrieves all projects/repositories from JFrog Artifactory.
func (c *jfrogClient) getProjects() ([]JfrogProject, error) {
	url := fmt.Sprintf("%s/api/repositories", c.baseURL)
	resp, err := c.doRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var projects []JfrogProject
	err = json.Unmarshal(data, &projects)
	if err != nil {
		return nil, err
	}
	return projects, nil
}

// getRepositories retrieves all repositories within a specific project.
func (c *jfrogClient) getRepositories(project string) ([]JfrogRepository, error) {
	url := fmt.Sprintf("%s/api/docker/%s/v2/_catalog", c.baseURL, project)
	resp, err := c.doRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var catalog struct {
		Repositories []string `json:"repositories"`
	}
	err = json.Unmarshal(data, &catalog)
	if err != nil {
		return nil, err
	}

	repositories := make([]JfrogRepository, len(catalog.Repositories))
	for i, repository := range catalog.Repositories {
		repositories[i] = JfrogRepository{Name: repository}
	}
	return repositories, nil
}

// getImagesByRepo retrieves all images within a specific repository.
func (c *jfrogClient) getImagesByRepo(project, repo string) ([]JfrogImage, error) {
	url := fmt.Sprintf("%s/api/docker/%s/v2/%s/tags/list", c.baseURL, project, repo)
	resp, err := c.doRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var tags struct {
		Name string   `json:"name"`
		Tags []string `json:"tags"`
	}
	err = json.Unmarshal(data, &tags)
	if err != nil {
		return nil, err
	}

	var images []JfrogImage
	for _, tag := range tags.Tags {
		image, err := c.getImageByTag(project, repo, tag)
		if err != nil {
			continue
		}
		images = append(images, image)

	}
	return images, nil
}

func (c *jfrogClient) getImageByTag(project, repo, tag string) (JfrogImage, error) {
	manifest, err := c.getManifestWithArch(project, repo, tag)
	if err != nil {
		return JfrogImage{}, err
	}
	details, err := json.Marshal(manifest.Manifest)
	if err != nil {
		return JfrogImage{}, err
	}

	return JfrogImage{
		Repo:    repo,
		Tag:     tag,
		Arch:    manifest.Archs,
		Size:    manifest.Size,
		Details: string(details),
	}, nil
}

// ManifestInfo contains detailed information about an image manifest.
type ManifestInfo struct {
	Manifest map[string]interface{} // Raw manifest JSON.
	Archs    []string               // List of architectures.
	Size     int64                  // Total image size.
}

// getManifestWithArch retrieves manifest information with architecture details.
func (c *jfrogClient) getManifestWithArch(project, repo, tag string) (*ManifestInfo, error) {
	url := fmt.Sprintf("%s/api/docker/%s/v2/%s/manifests/%s", c.baseURL, project, repo, tag)
	reqHeader := map[string]string{
		"Accept": "application/vnd.docker.distribution.manifest.list.v2+json," +
			"application/vnd.docker.distribution.manifest.v2+json," +
			"application/vnd.oci.image.index.v1+json," +
			"application/vnd.oci.image.manifest.v1+json",
	}
	resp, err := c.doRequest("GET", url, reqHeader)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var manifest map[string]interface{}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}

	info := &ManifestInfo{
		Manifest: manifest,
		Archs:    []string{},
		Size:     0,
	}

	mediaType, _ := manifest["mediaType"].(string)

	// Check if it's a multi-architecture manifest list.
	if mediaType == "application/vnd.docker.distribution.manifest.list.v2+json" ||
		mediaType == "application/vnd.oci.image.index.v1+json" {
		if manifests, ok := manifest["manifests"].([]interface{}); ok {
			for _, m := range manifests {
				if mMap, ok := m.(map[string]interface{}); ok {
					if platform, ok := mMap["platform"].(map[string]interface{}); ok {
						if arch, ok := platform["architecture"].(string); ok {
							info.Archs = append(info.Archs, arch)
						}
					}
					if digest, ok := mMap["digest"].(string); ok {
						subManifest, err := c.getManifestJSON(project, repo, digest)
						if err == nil {
							info.Size += c.getImageSize(subManifest)
						}
					}
				}
			}
		}
	} else {
		// Single architecture.
		if config, ok := manifest["config"].(map[string]interface{}); ok {
			if digest, ok := config["digest"].(string); ok {
				info.Archs = c.getArchitectureFromBlob(project, repo, digest)
			}
		}
		info.Size = c.getImageSize(manifest)
	}

	return info, nil
}

// getArchitectureFromBlob retrieves architecture information from a single-architecture blob.
func (c *jfrogClient) getArchitectureFromBlob(project, repo, digest string) []string {
	url := fmt.Sprintf("%s/api/docker/%s/v2/%s/blobs/%s", c.baseURL, project, repo, digest)
	resp, err := c.doRequest("GET", url, nil)
	if err != nil {
		return []string{}
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return []string{}
	}

	var config map[string]interface{}
	if err := json.Unmarshal(data, &config); err != nil {
		return []string{}
	}

	if arch, ok := config["architecture"].(string); ok {
		return []string{arch}
	}
	return []string{}
}

// getImageSize calculates the total size of an image from its manifest.
func (c *jfrogClient) getImageSize(manifest map[string]interface{}) int64 {
	total := int64(0)

	if config, ok := manifest["config"].(map[string]interface{}); ok {
		if size, ok := config["size"].(float64); ok {
			total += int64(size)
		}
	}

	if layers, ok := manifest["layers"].([]interface{}); ok {
		for _, l := range layers {
			if layer, ok := l.(map[string]interface{}); ok {
				if size, ok := layer["size"].(float64); ok {
					total += int64(size)
				}
			}
		}
	}

	return total
}

func (c *jfrogClient) getManifestJSON(project, repo, digest string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s/api/docker/%s/v2/%s/manifests/%s", c.baseURL, project, repo, digest)
	reqHeader := map[string]string{
		"Accept": "application/vnd.docker.distribution.manifest.v2+json," +
			"application/vnd.oci.image.manifest.v1+json",
	}
	resp, err := c.doRequest("GET", url, reqHeader)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var manifest map[string]interface{}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	return manifest, nil
}

// CheckAuth checks whether the configured username and password are valid.
func (c *jfrogClient) CheckAuth() error {
	url := fmt.Sprintf("%s/api/system/ping", c.baseURL) // JFrog 官方推荐 ping 接口
	resp, err := c.doRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// 200 表示认证成功
	if resp.StatusCode == http.StatusOK {
		return nil
	}

	// 401/403 表示认证失败
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("authentication failed: status %d", resp.StatusCode)
	}

	// 其他状态码
	return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
}
