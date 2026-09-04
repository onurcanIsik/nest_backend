package firebaseclient

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"nest_backend/internal/config"

	"os"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

func loadNestCredentials() ([]byte, error) {
	// CI / production: base64 secret
	if b64 := os.Getenv("NEST_SA_BASE64"); b64 != "" {
		return base64.StdEncoding.DecodeString(b64)
	}
	// lokal: diskteki dosya (mevcut akışın bozulmuyor)
	return os.ReadFile(config.Load().NestPath)
}

func InitServiceAccount(ctx context.Context, saJSON []byte, cfg *firebase.Config) (*firestore.Client, error) {
	opt := option.WithCredentialsJSON(saJSON)

	app, err := firebase.NewApp(ctx, cfg, opt)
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

	saBytes, err := loadNestCredentials()
	if err != nil {
		return nil, fmt.Errorf("nest credentials yüklenemedi: %w", err)
	}

	var nestResult map[string]interface{}
	if err := json.Unmarshal(saBytes, &nestResult); err != nil {
		return nil, fmt.Errorf("json çözümlenemedi (nest.json): %w", err)
	}

	firestoreClient, err := InitServiceAccount(ctx, saBytes, &firebase.Config{
		ProjectID: nestResult["project_id"].(string),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize Firestore client: %w", err)
	}

	return firestoreClient, nil
}
