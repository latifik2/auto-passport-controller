package collector

import (
	"auto-passport/targets"
	"fmt"
	"log/slog"

	"github.com/latifik2/auto-passport-controller/types"
)

func BuildStaticTargets(hosts []string, serviceName string) []targets.StaticTarget {
	if hosts == nil {
		// Log level можно понизить до Debug или Warn, если это ожидаемое поведение
		slog.Debug("Config section is nil", "service", serviceName)
		return []targets.StaticTarget{}
	}

	if len(hosts) == 0 {
		slog.Info("No static targets found in config", "service", serviceName)
		return []targets.StaticTarget{}
	}

	var staticTargets []targets.StaticTarget
	for _, host := range hosts {
		staticTargets = append(staticTargets, targets.StaticTarget{Host: host})
	}
	return staticTargets
}

type VersionFetcher func(host string) (string, error)

// CollectMetadataGeneric — каркас, одинаковый для Airflow, Superset и всех остальных.
func CollectMetadataGeneric(
	serviceTargets []targets.Target,
	serviceName string,
	severity string,
	fetchVersion VersionFetcher, // <--- Сюда мы передадим специфичную логику
) []types.CommonPassport {

	var passports []types.CommonPassport
	var infrastructure types.Infrastructure
	var host string

	for _, target := range serviceTargets {
		// --- Начало общей логики определения инфраструктуры ---
		switch t := target.(type) {
		case targets.StaticTarget:
			host = t.Host
			infrastructure = types.Infrastructure{
				InfrastructureType: "VM",
				Host:               host,
			}
		case targets.DynamicTarget:
			host = t.Host
			infrastructure = types.Infrastructure{
				InfrastructureType: "K8s",
				Cluster:            t.Cluster,
				Namespace:          t.Namespace,
				Host:               host,
			}
		default:
			slog.Warn("Unknown target type", "service", serviceName)
			continue
		}
		// --- Конец общей логики ---

		// Вызываем специфичную функцию (Стратегию)
		version, err := fetchVersion(host)
		if err != nil {
			slog.Error(fmt.Sprintf("Failed to get version for %s at %s: %v. Skipping host", serviceName, host, err))
			continue
		}

		// Формируем паспорт
		passport := types.CommonPassport{
			ServiceType:    serviceName,
			Infrastructure: infrastructure,
			Version:        version,
			Severity:       severity,
		}
		passports = append(passports, passport)
	}

	return passports
}
