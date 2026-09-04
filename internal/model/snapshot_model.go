package model

import "time"

type AppMetric struct {
	AppName   string `firestore:"appName"`
	UserCount int64  `firestore:"userCount"`
}

type Snapshot struct {
	Timestamp time.Time   `firestore:"timestamp"`
	Apps      []AppMetric `firestore:"apps"`
	Total     int64       `firestore:"total"`
	UserId    string      `firestore:"userId"`
	UserName  string      `firestore:"userName"`
	UserEmail string      `firestore:"userEmail"`
}
