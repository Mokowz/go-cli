package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"k8s.io/client-go/kubernetes"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func namespaces(clientset *kubernetes.Clientset) error {
	namespaces, err := clientset.CoreV1().Namespaces().List(context.TODO(), metav1.ListOptions{})
	if err != nil {
		return err
	}

	for _, ns := range namespaces.Items {
		fmt.Println(ns.Name)
	}

	return nil
}

func NewNamespaceCmd(app *App) *cobra.Command {
	namespace := &cobra.Command{
		Use: "namespace",
		Short: "Get Kubernetes Namespaces",
		Aliases: []string{"ns", "npaces"},
		RunE: func(cmd *cobra.Command, args []string) error {
			return namespaces(app.Clientset)
		},
	}

	return namespace
}