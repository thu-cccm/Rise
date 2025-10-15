package manager

import (
	"context"

	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	cloudshellv1alpha1 "github.com/cloudtty/cloudtty/pkg/apis/cloudshell/v1alpha1"
	"github.com/go-kratos/kratos/v2/log"
	"k8s.io/apimachinery/pkg/labels"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
	ctrl "sigs.k8s.io/controller-runtime/pkg/client"
)

type CloudShellManagerInterface interface {
	Reset(ctx context.Context, namespace, appName string) error
}

type CloudShellManager struct {
	handleError *cerrors.HandleError
	k8sClient   rpc.IK8SClient
}

func NewCloudShellManager(logger log.Logger, k8sClient rpc.IK8SClient) CloudShellManagerInterface {
	return &CloudShellManager{
		handleError: cerrors.NewHandleError(logger),
		k8sClient:   k8sClient,
	}
}

func (r *CloudShellManager) client() (ctrl.Client, error) {
	ctx := context.Background()
	client, err := r.k8sClient.RuntimeClient()
	if err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}
	if err = cloudshellv1alpha1.AddToScheme(client.Scheme()); err != nil {
		return nil, r.handleError.ErrInternal(ctx, err)
	}

	return client, nil
}

func (r *CloudShellManager) Reset(ctx context.Context, namespace, appName string) error {
	cloudShells := &cloudshellv1alpha1.CloudShellList{}
	client, err := r.client()
	if err != nil {
		return err
	}
	if err := client.List(ctx, cloudShells, &ctrl.ListOptions{
		Namespace:     namespace,
		LabelSelector: labels.SelectorFromSet(map[string]string{taskv1.ManagedBy: appName}),
	}); err != nil {
		return err
	}
	for _, cloudShell := range cloudShells.Items {
		cloudShell.Spec.Cleanup = !cloudShell.Spec.Cleanup
		if err := client.Update(ctx, &cloudShell); err != nil {
			return err
		}
	}
	return nil
}
