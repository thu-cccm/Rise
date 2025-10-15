package manager

import (
	"context"
	"encoding/json"

	"nova/internal/kit"
	"nova/internal/kit/cerrors"
	"nova/internal/rpc"

	"github.com/go-kratos/kratos/v2/log"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	taskv1 "rise.io/novanotebook/api/v1alpha1"
)

type NovaTensorboardManager struct {
	rpc         rpc.IRpcClient
	log         *log.Helper
	handleError *cerrors.HandleError
}

func NewNovaTensorboardManager(logger log.Logger, rpc rpc.IRpcClient) *NovaTensorboardManager {
	log := kit.LogHelper(logger)
	return &NovaTensorboardManager{
		rpc:         rpc,
		log:         log,
		handleError: cerrors.NewHandleError(logger),
	}
}

func (r *NovaTensorboardManager) Apply(ctx context.Context, values string) error {
	tensorboard := &taskv1.NovaTensorboard{}
	err := json.Unmarshal([]byte(values), tensorboard)
	if err != nil {
		return err
	}

	client, err := r.rpc.NovaTensorboardClient()
	if err != nil {
		return err
	}

	found, err := client.ApiV1alpha1().NovaTensorboards(tensorboard.Namespace).Get(ctx, tensorboard.Name, metav1.GetOptions{})
	if err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	if apierrors.IsNotFound(err) {
		_, err = client.ApiV1alpha1().NovaTensorboards(tensorboard.Namespace).Create(ctx, tensorboard, metav1.CreateOptions{})
		return err
	}

	found.Spec = tensorboard.Spec
	_, err = client.ApiV1alpha1().NovaTensorboards(tensorboard.Namespace).Update(ctx, found, metav1.UpdateOptions{})
	return err
}
