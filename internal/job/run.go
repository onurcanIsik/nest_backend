package job

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"nest_backend/internal/config"
	firebaseclient "nest_backend/internal/firebase"
	"nest_backend/internal/model"
	"nest_backend/internal/provider"
	"nest_backend/internal/store"
	"os"
	"path/filepath"
	"sync"
	"time"

	firebase "firebase.google.com/go"
	"golang.org/x/sync/errgroup"
)

func RunJob() {
	ctx := context.Background()
	cfg := config.Load()
	var appMetrics []model.AppMetric
	var mu sync.Mutex
	var total int64

	files, err := os.ReadDir("credentials")
	if err != nil {
		log.Fatal(err)
	}

	g, groupCtx := errgroup.WithContext(ctx)
	g.SetLimit(5) // aynı anda en fazla 5 app işlensin (bağlantı patlamasını önler)

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		g.Go(func() error {
			filePath := filepath.Join("credentials", file.Name())

			readFile, err := os.ReadFile(filePath)
			if err != nil {
				return fmt.Errorf("dosya okunamadı (%s): %w", file.Name(), err)
			}

			var result map[string]interface{}
			if err := json.Unmarshal(readFile, &result); err != nil {
				return fmt.Errorf("json çözümlenemedi (%s): %w", file.Name(), err)
			}

			projectID, ok := result["project_id"].(string)
			if !ok {
				log.Printf("Dosya: %s -> project_id yok, atlanıyor.\n", file.Name())
				return nil
			}

			firestoreClient, err := firebaseclient.InitServiceAccount(groupCtx, filePath, &firebase.Config{
				ProjectID: projectID,
			})
			if err != nil {
				return fmt.Errorf("firebase init (%s): %w", file.Name(), err)
			}
			defer firestoreClient.Close()

			count, err := provider.CountDocuments(groupCtx, firestoreClient, cfg.CollectionName)
			if err != nil {
				return fmt.Errorf("sayma hatası (%s): %w", file.Name(), err)
			}

			// Listeye ekleme
			mu.Lock()
			appMetrics = append(appMetrics, model.AppMetric{
				AppName:   projectID,
				UserCount: count,
			})
			mu.Unlock()
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		log.Printf("En az bir app işlenirken hata oldu: %v\n", err)
	}

	for _, m := range appMetrics {
		total += m.UserCount
	}

	snapshot := model.Snapshot{
		Timestamp: time.Now(),
		Apps:      appMetrics,
		Total:     total,
	}

	//-----------------------------------------  Connect & Write to Nest Store  -----------------------------

	nestClient, err := firebaseclient.ConnectToNestStore(ctx)
	if err != nil {
		log.Fatal(fmt.Errorf("nest client bağlantısı kurulamadı: %w", err))
		return
	}
	defer nestClient.Close()

	err = store.WriteSnapshotToNestStore(ctx, snapshot, nestClient)
	if err != nil {
		log.Fatal(fmt.Errorf("snapshot yazma hatası: %w", err))
		return
	}

	//-------------------------------------------------------------------------------------------------------
}
