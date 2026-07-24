package cmd

import (
	"os"
	"path/filepath"
	"github.com/spf13/cobra"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

type App struct {
	Clientset *kubernetes.Clientset
}


// Create a clientset from the kubeconfig file since
// the application runs outside the kubernetes cluster
func getCurrentClientset() *kubernetes.Clientset {
	// Kubeconfig is stored in the home directory
	var kubeconfig string
	if home := os.Getenv("HOME"); home != "" {
		kubeconfig = filepath.Join(home, ".kube", "config")
	} else {
		kubeconfig = ""
	}

	// use the current context
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		panic(err.Error())
	}

	// Create the clientset from the config
	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		panic(err.Error())
	}

	return clientset
}


// Use contructor functions
func NewRootCmd() *cobra.Command {
	app := &App{}
	
	root := &cobra.Command{
		Use: "kubehelper",
		Short: "kubernetes helper",
		Aliases: []string{"kubehlp", "klp"},
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			clientset := getCurrentClientset()
			app.Clientset = clientset
		},
	}

	root.AddCommand(NewNamespaceCmd(app))
	
	return root
}
