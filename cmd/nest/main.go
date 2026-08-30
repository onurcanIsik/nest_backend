package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

var jsonPaths []string
var ctx context.Context

func main() {
	ctx := context.Background()
	files, err := os.ReadDir("credentials")
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		allPaths, err := filepath.Abs(file.Name())
		if err != nil {
			log.Fatal(err)
		}
		jsonPaths = append(jsonPaths, allPaths)
		log.Println(jsonPaths)

	}

	initServiceAccount(ctx, jsonPaths[0])
}

func initServiceAccount(ctx context.Context, path string) {
	opt := option.WithCredentialsFile(path)

	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		log.Fatalf("error initializing app: %v\n", err)
	}

	firestoreClient, err := app.Firestore(ctx)
	if err != nil {
		log.Fatalf("error getting Firestore client: %v\n", err)
	}
	defer firestoreClient.Close()

	_ = firestoreClient
}
