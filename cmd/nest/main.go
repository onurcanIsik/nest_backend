package main

import (
	"nest_backend/internal/job"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	job.RunJob()
}
