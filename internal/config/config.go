package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	JWTTTL      time.Duration

	XrayConfigPath        string
	XrayContainerName     string
	XrayDockerSock        string
	XrayRealityPrivateKey string
	XrayRealityPublicKey  string
	XrayServerHost        string
	XrayServerPort        string
	XraySNI               string
	XrayShortID           string
}

func Load() Config {
	return Config{
		DatabaseURL:           getenv("DATABASE_URL", "postgres://postgres:postgres@postgres:5432/vpn_admin?sslmode=disable"),
		JWTSecret:             getenv("JWT_SECRET", "change-me-in-prod-min-32-chars-please-1234567"),
		JWTTTL:                getDurationHours("JWT_TTL_HOURS", 24*time.Hour),
		XrayConfigPath:        getenv("XRAY_CONFIG_PATH", "/etc/xray/config.json"),
		XrayContainerName:     getenv("XRAY_CONTAINER_NAME", "xray"),
		XrayDockerSock:        getenv("XRAY_DOCKER_SOCK", "/var/run/docker.sock"),
		XrayRealityPrivateKey: os.Getenv("XRAY_REALITY_PRIVATE_KEY"),
		XrayRealityPublicKey:  os.Getenv("XRAY_REALITY_PUBLIC_KEY"),
		XrayServerHost:        getenv("XRAY_SERVER_HOST", "127.0.0.1"),
		XrayServerPort:        getenv("XRAY_SERVER_PORT", "8443"),
		XraySNI:               getenv("XRAY_SNI", "www.microsoft.com"),
		XrayShortID:           os.Getenv("XRAY_SHORT_ID"),
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getDurationHours(k string, def time.Duration) time.Duration {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return time.Duration(n) * time.Hour
}
