package oci

import (
	"errors"

	"nova/internal/biz"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewOCI,
	NewOCIHarbor,
	NewOCISwr,
	NewOCIJFrog,
)

type FactoryImpl struct {
	list []biz.OCI
}

func NewOCI(
	harbor *Harbor,
	swr *Swr,
	jfrog *JFrog,
) biz.OCIFactory {
	return &FactoryImpl{
		list: []biz.OCI{
			harbor,
			swr,
			jfrog,
		},
	}
}

func (f *FactoryImpl) GetOCI(registryType biz.RegistryType) (oci biz.OCI, err error) {
	for _, o := range f.list {
		if o.GetType() == registryType {
			return o, nil
		}
	}
	return nil, errors.New("no match registry type oci")
}
