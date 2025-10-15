package oci

import (
	"net/url"
	"strings"

	"nova/internal/biz"
)

func parseRepository(domain, artifact string) (projectName, repositoryName string, err error) {
	parsedURL, err := url.Parse(domain)
	if err != nil {
		return "", "", err
	}
	trimmed := strings.TrimPrefix(artifact, parsedURL.Hostname()+"/")
	projectIndex := strings.Index(trimmed, "/")
	if projectIndex != -1 {
		projectName = trimmed[:projectIndex]
		repositoryName = trimmed[projectIndex+1:]
	}

	if projectName == "" || repositoryName == "" {
		err = biz.ErrRepositoryNotFound
		return
	}

	return
}

func parseArtifact(domain, artifact string) (projectName, repositoryName, reference string, err error) {
	parsedURL, err := url.Parse(domain)
	if err != nil {
		return "", "", "", err
	}
	trimmed := strings.TrimPrefix(artifact, parsedURL.Host+"/")
	projectIndex := strings.Index(trimmed, "/")
	tagIndex := strings.Index(trimmed, ":")
	if tagIndex != -1 && projectIndex != -1 {
		projectName = trimmed[:projectIndex]
		repositoryName = trimmed[projectIndex+1 : tagIndex]
		reference = trimmed[tagIndex+1:]
	}

	if projectName == "" || repositoryName == "" || reference == "" {
		err = biz.ErrImageNotFound
		return
	}

	return
}
