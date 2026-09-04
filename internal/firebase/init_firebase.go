package firebaseclient

import (
	"context"
	"encoding/json"
	"fmt"
	"nest_backend/internal/config"

	"os"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

func InitServiceAccount(ctx context.Context, path string, config *firebase.Config) (*firestore.Client, error) {
	opt := option.WithCredentialsFile(path)

	app, err := firebase.NewApp(ctx, config, opt)
	if err != nil {
		return nil, err
	}

	firestoreClient, err := app.Firestore(ctx)
	if err != nil {
		return nil, err
	}

	return firestoreClient, nil
}

func InitOtherServiceAccounts(ctx context.Context, p []byte, config *firebase.Config) (*firestore.Client, error) {
	opt := option.WithCredentialsJSON(p)

	app, err := firebase.NewApp(ctx, config, opt)
	if err != nil {
		return nil, err
	}

	firestoreClient, err := app.Firestore(ctx)
	if err != nil {
		return nil, err
	}

	return firestoreClient, nil
}

func ConnectToNestStore(ctx context.Context) (*firestore.Client, error) {

	var nestPath = config.Load().NestPath
	var nestResult map[string]interface{}
	readFile, err := os.ReadFile(nestPath)
	if err != nil {
		return nil, fmt.Errorf("dosya okunamadı (nest.json): %w", err)
	}

	if err := json.Unmarshal(readFile, &nestResult); err != nil {
		return nil, fmt.Errorf("json çözümlenemedi (nest.json): %w", err)
	}

	firestoreClient, err := InitServiceAccount(ctx, nestPath, &firebase.Config{
		ProjectID: nestResult["project_id"].(string),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Firestore client: %w", err)
	}

	return firestoreClient, nil
}
