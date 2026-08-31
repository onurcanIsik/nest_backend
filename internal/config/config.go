package config

type Config struct {
	CollectionName string
	NestPath       string
}

func Load() Config {
	return Config{
		CollectionName: "users",
		NestPath:       "nest-credentials/nest-abfcd-firebase-adminsdk-fbsvc-5c8517a623.json",
	}
}
