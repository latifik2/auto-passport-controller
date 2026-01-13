package collector

import (
	"auto-passport/targets"
	"auto-passport/utils"
	"encoding/base64"
	"encoding/json"

	"github.com/latifik2/auto-passport-controller/types"
	"k8s.io/client-go/kubernetes"
)

type AirflowCollector struct {
	K8sClientSet *kubernetes.Clientset
	Config       *utils.Config
}

type AirflowVersion struct {
	GitVersion string `json:"git_version"`
	Version    string `json:"version"`
}

func (a AirflowCollector) GetStaticTargets() []targets.StaticTarget {
	return BuildStaticTargets(a.Config.StaticTargets.Airflow, "airflow")
}

func (a AirflowCollector) GetDynamicTargets() []targets.DynamicTarget {

	pattern := ".*airflow.*"

	return GetK8sTargets(a.K8sClientSet, pattern, a.Config)

}

func (a AirflowCollector) GetMetadata(airflowTargets []targets.Target) []types.CommonPassport {
	// Implement logic to generate metadata for the given targets

	v1Url := "/api/v1/version"
	v2Url := "/api/v2/version"

	username, password := utils.GetCredentials("airflow")

	creds := username + ":" + password
	b64Creds := base64.StdEncoding.EncodeToString([]byte(creds))

	fetcher := func(host string) (string, error) {
		var airflowVersion AirflowVersion // Структура специфична для Airflow

		// Попытка 1: API v1
		jsonResp, err := utils.MakeServiceApiCall(host, v1Url, b64Creds, "http")
		if err != nil {
			// Попытка 2: Fallback на API v2
			jsonResp, err = utils.MakeServiceApiCall(host, v2Url, b64Creds, "http")
			if err != nil {
				return "", err // Возвращаем ошибку наверх в Generic функцию
			}
		}

		// Парсинг (специфичен для Airflow)
		if err := json.Unmarshal(jsonResp, &airflowVersion); err != nil {
			return "", err
		}

		return airflowVersion.Version, nil
	}

	// Вызов универсального метода
	return CollectMetadataGeneric(airflowTargets, "Airflow", "critical", fetcher)
}
