package job

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	firebaseclient "nest_backend/internal/firebase"
	"nest_backend/internal/model"
	"nest_backend/internal/provider"
	"nest_backend/internal/store"
	"time"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"golang.org/x/sync/errgroup"
)

func RunJob() {
	ctx := context.Background()
	var credentials []*model.Credential
	g, ctx := errgroup.WithContext(context.Background())

	//-----------------------------------------  Connect & Read from Nest Store  -----------------------------

	nestClient, err := firebaseclient.ConnectToNestStore(ctx)
	if err != nil {
		log.Printf("nest client bağlantısı kurulamadı: %v", err)
		return
	}
	defer nestClient.Close()

	credentials, err = store.ReadCredentialsFromNest(ctx, nestClient)
	if err != nil {
		log.Printf("credential okuma hatası: %v", err)
		return
	}

	//-------------------------------------------------------------------------------------------------------

	//-----------------------------------------  Process Each Credential  --------------------------------------

	g.SetLimit(10) // Set the concurrency limit to 10

	for _, credential := range credentials {
		cred := credential
		g.Go(func() error {
			if err := processOneCredential(ctx, cred, nestClient); err != nil {
				log.Printf("processOneCredential hatası (user %s): %v", cred.UserId, err)
			}
			return nil // bir kullanıcının hatası turu bozmasın
		})
	}

	if err := g.Wait(); err != nil {
		log.Printf("credential işleme hatası: %v", err)
	}

	//-------------------------------------------------------------------------------------------------------

}

func processOneCredential(ctx context.Context, credential *model.Credential, nestClient *firestore.Client) error {
	var sa model.UserServiceAccount
	if err := json.Unmarshal([]byte(credential.UserServiceAccount), &sa); err != nil {
		log.Printf("SA parse hatası (user %s): %v", credential.UserId, err)
		return fmt.Errorf("SA parse hatası (user %s): %w", credential.UserId, err)
	}

	firebaseInitToOtherApps, err := firebaseclient.InitOtherServiceAccounts(ctx, []byte(credential.UserServiceAccount), &firebase.Config{
		ProjectID: sa.ProjectId,
	})
	if err != nil {
		log.Printf("Firebase client initialization error (user %s): %v", credential.UserId, err)
		return fmt.Errorf("Firebase client initialization error (user %s): %w", credential.UserId, err)
	}
	defer firebaseInitToOtherApps.Close()

	fmt.Printf("Initilize done: %v", firebaseInitToOtherApps)

	fmt.Printf("User: %s | Project: %s\n", credential.UserName, sa.ProjectId)

	x, err := provider.CountDocuments(ctx, firebaseInitToOtherApps, credential.CollectionName)
	if err != nil {
		log.Printf("Document count error (user %s): %v", credential.UserId, err)
		return fmt.Errorf("Document count error (user %s): %w", credential.UserId, err)
	}

	//------------------------------- Create a snapshot and write it to the Nest store & Write the snapshot to the Nest store -------------------------------

	snapshot := model.Snapshot{
		UserId:    credential.UserId,
		UserName:  credential.UserName,
		UserEmail: credential.UserEmail,
		Timestamp: time.Now(),
		Total:     x,
		Apps:      []model.AppMetric{{AppName: sa.ProjectId, UserCount: x}},
	}
	if err := store.WriteSnapshotToNestStore(ctx, snapshot, nestClient); err != nil {
		log.Printf("Snapshot write error (user %s): %v", credential.UserId, err)
		return fmt.Errorf("Snapshot write error (user %s): %w", credential.UserId, err)
	}

	//--------------------------------------------------------------------------------

	fmt.Printf("Document %s count: %d\n", credential.CollectionName, x)
	return nil
}
