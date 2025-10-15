package rpc

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/kubectl/pkg/describe"

	"github.com/go-logr/logr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/restmapper"
	ctrl "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/config"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

type SvcInfo struct {
	Port int32
	Name string
	Host string
}

type IK8SClient interface {
	Client() (*kubernetes.Clientset, error)
	RuntimeClient() (ctrl.Client, error)
	GetReadyNodes(ctx context.Context) ([]corev1.Node, error)
	SvcInfo(ctx context.Context, name string, namespace string) ([]*SvcInfo, error)
	Describer(resourceOrKindArg string) (describe.ResourceDescriber, error)
}

type K8sClient struct {
	clientOnce        sync.Once
	runtimeClientOnce sync.Once
	k8sClient         *kubernetes.Clientset
	runtimeClient     ctrl.Client
	clientErr         error
	runtimeClientErr  error
}

func NewK8sClient(rpc IRpcClient) IK8SClient {
	// Initialize controller-runtime logger
	log.SetLogger(logr.New(log.NullLogSink{}))

	return &K8sClient{}
}

func (r *K8sClient) Describer(resourceOrKindArg string) (describe.ResourceDescriber, error) {
	mapping, err := r.mappingFor(resourceOrKindArg)
	if err != nil {
		return nil, err
	}
	kind := mapping.GroupVersionKind.GroupKind()
	describer, ok := describe.DescriberFor(kind, config.GetConfigOrDie())
	if ok {
		return describer, nil
	}
	describer, ok = describe.GenericDescriberFor(mapping, config.GetConfigOrDie())
	if ok {
		return describer, nil
	}
	return nil, fmt.Errorf("no description has been implemented for %s", mapping.GroupVersionKind.String())
}

// todo fy 需要增加重试和单例模式
func (r *K8sClient) Client() (*kubernetes.Clientset, error) {
	r.clientOnce.Do(func() {
		r.k8sClient, r.clientErr = kubernetes.NewForConfig(config.GetConfigOrDie())
	})
	return r.k8sClient, r.clientErr
}

func (r *K8sClient) RuntimeClient() (ctrl.Client, error) {
	r.runtimeClientOnce.Do(func() {
		r.runtimeClient, r.runtimeClientErr = ctrl.New(config.GetConfigOrDie(), ctrl.Options{Scheme: scheme.Scheme})
	})
	return r.runtimeClient, r.runtimeClientErr
}

func (r *K8sClient) GetReadyNodes(ctx context.Context) ([]corev1.Node, error) {
	client, err := r.Client()
	if err != nil {
		return nil, err
	}

	nodeList, err := client.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	if len(nodeList.Items) == 0 {
		return nil, fmt.Errorf("no nodes available")
	}

	// Filter out NotReady nodes
	readyNodes := []corev1.Node{}
	for _, node := range nodeList.Items {
		for _, condition := range node.Status.Conditions {
			if condition.Type == corev1.NodeReady && condition.Status == corev1.ConditionTrue {
				readyNodes = append(readyNodes, node)
				break
			}
		}
	}

	if len(readyNodes) == 0 {
		return nil, fmt.Errorf("no ready nodes available")
	}

	return readyNodes, nil
}

func (r *K8sClient) SvcInfo(ctx context.Context, name string, namespace string) ([]*SvcInfo, error) {
	info := make([]*SvcInfo, 0)

	client, err := r.Client()
	if err != nil {
		return info, err
	}

	readyNodes, err := r.GetReadyNodes(ctx)
	if err != nil {
		return info, err
	}

	index := rand.Intn(len(readyNodes))
	node := readyNodes[index]
	address := node.Status.Addresses[0].Address

	svc, err := client.CoreV1().Services(namespace).Get(ctx, name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return nil, errors.New("service not found")
	}
	if err != nil {
		return nil, err
	}
	for _, port := range svc.Spec.Ports {
		if port.Name == "ssh" {
			continue
		}
		info = append(info, &SvcInfo{
			Port: port.NodePort,
			Name: port.Name,
			Host: address,
		})
	}

	return info, nil
}

func (r *K8sClient) mappingFor(resourceOrKindArg string) (*meta.RESTMapping, error) {
	fullySpecifiedGVR, groupResource := schema.ParseResourceArg(resourceOrKindArg)
	gvk := schema.GroupVersionKind{}
	kubeClient, err := r.Client()
	if err != nil {
		return nil, err
	}
	runtimeClient, err := r.RuntimeClient()
	if err != nil {
		return nil, err
	}
	restMapper := restmapper.NewShortcutExpander(runtimeClient.RESTMapper(), kubeClient, nil)
	if fullySpecifiedGVR != nil {
		gvk, _ = restMapper.KindFor(*fullySpecifiedGVR)
	}
	if gvk.Empty() {
		gvk, _ = restMapper.KindFor(groupResource.WithVersion(""))
	}
	if !gvk.Empty() {
		return restMapper.RESTMapping(gvk.GroupKind(), gvk.Version)
	}

	fullySpecifiedGVK, groupKind := schema.ParseKindArg(resourceOrKindArg)
	if fullySpecifiedGVK == nil {
		gvk := groupKind.WithVersion("")
		fullySpecifiedGVK = &gvk
	}

	if !fullySpecifiedGVK.Empty() {
		if mapping, err := restMapper.RESTMapping(fullySpecifiedGVK.GroupKind(), fullySpecifiedGVK.Version); err == nil {
			return mapping, nil
		}
	}

	mapping, err := restMapper.RESTMapping(groupKind, gvk.Version)
	if err != nil {
		// if we error out here, it is because we could not match a resource or a kind
		// for the given argument. To maintain consistency with previous behavior,
		// announce that a resource type could not be found.
		// if the error is _not_ a *meta.NoKindMatchError, then we had trouble doing discovery,
		// so we should return the original error since it may help a user diagnose what is actually wrong
		if meta.IsNoMatchError(err) {
			return nil, fmt.Errorf("the server doesn't have a resource type %q", groupResource.Resource)
		}
		return nil, err
	}

	return mapping, nil
}
