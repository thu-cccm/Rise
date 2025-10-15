package manager

import (
	"context"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	"github.com/go-kratos/kratos/v2/log"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type StorageClassDetail struct {
	Name        string `json:"name"`
	Provisioner string `json:"provisioner"`
}

type StorageClassManager struct {
	k8sClient   rpc.IK8SClient
	log         *log.Helper
	handleError *cerrors.HandleError
}

func NewStorageClassManager(logger log.Logger, k8sClient rpc.IK8SClient) *StorageClassManager {
	return &StorageClassManager{
		k8sClient:   k8sClient,
		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *StorageClassManager) ListStorageClass(ctx context.Context) ([]StorageClassDetail, error) {
	client, err := r.k8sClient.Client()
	if err != nil {
		r.log.Errorf("Failed to get k8s client: %v", err)
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	// 查询所有StorageClass
	storageClasses, err := client.StorageV1().StorageClasses().List(ctx, metav1.ListOptions{})
	if err != nil {
		r.log.Errorf("Failed to list storage classes: %v", err)
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	// 转换为StorageClassDetail
	var result []StorageClassDetail
	for _, sc := range storageClasses.Items {
		detail := StorageClassDetail{
			Name:        sc.Name,
			Provisioner: sc.Provisioner,
		}
		result = append(result, detail)
	}

	r.log.Infof("Successfully listed %d storage classes", len(result))
	return result, nil
}
