package store

import (
	"context"
	"fmt"
	"nest_backend/internal/model"

	"cloud.google.com/go/firestore"
)

func WriteSnapshotToNestStore(ctx context.Context, snapshot model.Snapshot, firestoreClient *firestore.Client) error {

	_, _, err := firestoreClient.Collection("snapshots").Add(ctx, snapshot)
	if err != nil {
		return fmt.Errorf("snapshot yazma hatası: %w", err)
	}

	return nil
}

func ReadCredentialsFromNest(ctx context.Context, firestoreClient *firestore.Client) ([]*model.Credential, error) {
	credentials, err := firestoreClient.Collection("credentials").Documents(ctx).GetAll()
	if err != nil {
		return nil, fmt.Errorf("credential okuma hatası: %w", err)
	}
	var result []*model.Credential

	fmt.Println("Credentials:")
	for _, credential := range credentials {
		var cred model.Credential
		if err := credential.DataTo(&cred); err != nil {
			fmt.Printf("Error converting document to credential: %v\n", err)
			continue
		}
		result = append(result, &cred)

	}

	return result, nil
}
