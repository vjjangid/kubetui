package k8s

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type ResourceManager struct {
	client *Client
}

func NewResourceManager(client *Client) *ResourceManager {
	return &ResourceManager{client: client}
}

func (rm *ResourceManager) GetNamespaces() ([]corev1.Namespace, error) {
	namespaces, err := rm.client.Clientset.CoreV1().Namespaces().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get namespaces: %w", err)
	}
	return namespaces.Items, nil
}

func (rm *ResourceManager) GetPods(namespace string) ([]corev1.Pod, error) {
	pods, err := rm.client.Clientset.CoreV1().Pods(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get pods in namespace %s: %w", namespace, err)
	}
	return pods.Items, nil
}

func (rm *ResourceManager) GetServices(namespace string) ([]corev1.Service, error) {
	services, err := rm.client.Clientset.CoreV1().Services(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get services in namespace %s: %w", namespace, err)
	}
	return services.Items, nil
}

func (rm *ResourceManager) GetDeployments(namespace string) ([]appsv1.Deployment, error) {
	deployments, err := rm.client.Clientset.AppsV1().Deployments(namespace).List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get deployments in namespace %s: %w", namespace, err)
	}
	return deployments.Items, nil
}

func (rm *ResourceManager) GetNodes() ([]corev1.Node, error) {
	nodes, err := rm.client.Clientset.CoreV1().Nodes().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get nodes: %w", err)
	}
	return nodes.Items, nil
}

func (rm *ResourceManager) GetAllPods() ([]corev1.Pod, error) {
	pods, err := rm.client.Clientset.CoreV1().Pods("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get pods from all namespaces: %w", err)
	}
	return pods.Items, nil
}

func (rm *ResourceManager) GetAllServices() ([]corev1.Service, error) {
	services, err := rm.client.Clientset.CoreV1().Services("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get services from all namespaces: %w", err)
	}
	return services.Items, nil
}

func (rm *ResourceManager) GetAllDeployments() ([]appsv1.Deployment, error) {
	deployments, err := rm.client.Clientset.AppsV1().Deployments("").List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get deployments from all namespaces: %w", err)
	}
	return deployments.Items, nil
}