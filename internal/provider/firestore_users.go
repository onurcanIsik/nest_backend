package provider

import (
	"context"
	"fmt"

	"cloud.google.com/go/firestore"
	"cloud.google.com/go/firestore/apiv1/firestorepb"
)

func CountDocuments(ctx context.Context, client *firestore.Client, collectionName string) (int64, error) {
	collectionRef := client.Collection(collectionName)

	result, err := collectionRef.NewAggregationQuery().WithCount("all").Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to count documents: %w", err)
	}
	value := result["all"]
	count := value.(*firestorepb.Value).GetIntegerValue()

	return count, nil
}
