package biz

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

type NameAndNamespace struct {
	Name      string
	Namespace string
}

func buildTensorboardValues(
	nameAndNamespaces []NameAndNamespace,
	tensorboardVO TensorboardVO,
	storage *DataStorage,
) ([]byte, error) {
	if len(nameAndNamespaces) == 0 {
		return nil, nil
	}
	namespace := os.Getenv("NAMESPACE")
	if namespace == "" {
		namespace = DefaultNamespace
	}

	spec := taskv1.NovaTensorboardSpec{
		Port:             6006,
		ExpirationTime:   metav1.Time{Time: time.Now().Add(time.Hour * 1)},
		HttpServerDomain: tensorboardVO.HTTPServerDomain,
		DataStorages:     []taskv1.DataStorage{storage.ToCRD()},
	}
	for _, nameAndNamespace := range nameAndNamespaces {
		name, namespace := nameAndNamespace.Name, nameAndNamespace.Namespace
		spec.LogDirs = append(spec.LogDirs, taskv1.LogDirs{
			Name: name,
			Path: filepath.Join(DataStorageTensorboardPath, namespace, name),
		})
	}

	tensorboard := taskv1.NovaTensorboard{
		ObjectMeta: metav1.ObjectMeta{
			Name:      tensorboardVO.Creator,
			Namespace: namespace,
		},
		Spec: spec,
	}
	return json.Marshal(tensorboard)
}
