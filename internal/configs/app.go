package configs

import "os"

type AppConfig struct {
	GRPCPort string
}

func App() AppConfig {
	return AppConfig{
		GRPCPort: os.Getenv("APP_GRPC_PORT"),
	}
}
