package job

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	firebaseclient "nest_backend/internal/firebase"
	"nest_backend/internal/model"
	"nest_backend/internal/store"

	"golang.org/x/sync/errgroup"
)

func RunJob() {
	ctx := context.Background()
	var credentials []*model.Credential
	g, _ := errgroup.WithContext(ctx)

	//-----------------------------------------  Connect & Read from Nest Store  -----------------------------

	nestClient, err := firebaseclient.ConnectToNestStore(ctx)
	if err != nil {
		log.Printf("nest client bağlantısı kurulamadı: %v", err)
		return
	}
	defer nestClient.Close()

	g.SetLimit(10) // Set the maximum number of concurrent goroutines to 10

	g.Go(func() error {
		credentials, err = store.ReadCredentialsFromNest(ctx, nestClient)
		if err != nil {
			log.Printf("credential okuma hatası: %v", err)
			return err
		}

		for _, credential := range credentials {
			var sa model.UserServiceAccount
			if err := json.Unmarshal([]byte(credential.UserServiceAccount), &sa); err != nil {
				log.Printf("SA parse hatası (user %s): %v", credential.UserId, err)
				continue
			}
			fmt.Printf("User: %s | Project: %s\n", credential.UserName, sa.ProjectId)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		log.Printf("En az bir data cekilirken hata oldu: %v\n", err)
	}

	//-------------------------------------------------------------------------------------------------------
}
