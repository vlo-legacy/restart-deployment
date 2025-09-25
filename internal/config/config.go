package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	KubeConfig  string
	Environment string
	Port        string
}

func Load() *Config {
	cfg := &Config{
		Environment: getEnv("ENVIRONMENT", "development"),
		Port:        getEnv("PORT", "8080"),
	}

	// Set kubeconfig path
	if kubeconfig := os.Getenv("KUBECONFIG"); kubeconfig != "" {
		cfg.KubeConfig = kubeconfig
	} else {
		// Default to in-cluster config or ~/.kube/config
		if home := homeDir(); home != "" {
			cfg.KubeConfig = filepath.Join(home, ".kube", "config")
		}
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func homeDir() string {
	if h := os.Getenv("HOME"); h != "" {
		return h
	}
	return os.Getenv("USERPROFILE") // Windows
}
