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
