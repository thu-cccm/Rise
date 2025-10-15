package manager

import (
	"context"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	"github.com/go-kratos/kratos/v2/log"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	RiseAppLabelKey = "rise.io/app"
)

type DataStorageManager struct {
	k8sClient   rpc.IK8SClient
	log         *log.Helper
	handleError *cerrors.HandleError
}

func NewDataStorageManager(logger log.Logger, k8sClient rpc.IK8SClient) *DataStorageManager {
	return &DataStorageManager{
		k8sClient:   k8sClient,
		log:         kit.LogHelper(logger),
		handleError: cerrors.NewHandleError(logger),
	}
}

// hasRiseAppLabel 检查PVC是否包含产品标签
func (r *DataStorageManager) hasRiseAppLabel(pvc *corev1.PersistentVolumeClaim) bool {
	if pvc == nil || pvc.Labels == nil {
		return false
	}
	for key := range pvc.Labels {
		if key == RiseAppLabelKey {
			return true
		}
	}
	return false
}

func (r *DataStorageManager) DeleteStorage(ctx context.Context, pvcName, namespace string) error {
	client, err := r.k8sClient.Client()
	if err != nil {
		r.log.Errorf("Failed to get k8s client: %v", err)
		return r.handleError.ErrInternal(ctx, err)
	}

	// 先查询PVC
	pvc, err := client.CoreV1().PersistentVolumeClaims(namespace).Get(ctx, pvcName, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			r.log.Warnf("PVC %s not found in namespace %s", pvcName, namespace)
			return nil
		}
		r.log.Errorf("Failed to get PVC %s: %v", pvcName, err)
		return r.handleError.ErrInternal(ctx, err)
	}

	if !r.hasRiseAppLabel(pvc) {
		r.log.Infof("PVC %s does not have %s label, skipping deletion", pvcName, RiseAppLabelKey)
		return nil
	}
	r.log.Infof("PVC %s has %s label, proceeding with deletion", pvcName, RiseAppLabelKey)

	// 删除PVC
	err = client.CoreV1().PersistentVolumeClaims(namespace).Delete(ctx, pvcName, metav1.DeleteOptions{})
	if err != nil {
		r.log.Errorf("Failed to delete PVC %s: %v", pvcName, err)
		return r.handleError.ErrInternal(ctx, err)
	}
	r.log.Infof("Successfully deleted PVC %s in namespace %s", pvcName, namespace)
	return nil
}
