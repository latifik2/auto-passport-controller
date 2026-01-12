package collector

import (
	"auto-passport/utils"

	"k8s.io/client-go/kubernetes"
)

type SupersetCollector struct {
	K8sClientSet *kubernetes.Clientset
	Config       *utils.Config
}

type SupersetVersion struct {
	Version         string `json:"version"`
	UpstreamVersion string `json:"upstream_version"`
	GitSHA          string `json:"GIT_SHA"`
}
