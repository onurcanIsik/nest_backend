package config

type Config struct {
	CollectionName string
	NestPath       string
}

func Load() Config {
	return Config{
		CollectionName: "users",
		NestPath:       "internal/nest-credentials/nest-abfcd-firebase-adminsdk-fbsvc-c46f75ac34.json",
	}
}
