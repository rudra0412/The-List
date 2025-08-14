package firebaseapp

import (
	"context"
	"log"
	"sync"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/option"
)

var (
	firestoreClient *firestore.Client
	initOnce        sync.Once
)

func Init() *firestore.Client {
	initOnce.Do(func() {
		ctx := context.Background()

		app, err := firebase.NewApp(ctx, nil, option.WithCredentialsFile("serviceAccountKey.json"))
		if err != nil {
			log.Fatalf("firebase.NewApp error : %v", err)
		}

		client, err := app.Firestore(ctx)
		if err != nil {
			log.Fatalf("app.Firestore error : %v", err)
		}

		firestoreClient = client
		log.Println("Connected to Firestore")
	})
	return firestoreClient
}

func Client() *firestore.Client {
	if firestoreClient == nil {
		return Init()
	}
	return firestoreClient
}

func Close() {
	if firestoreClient != nil {
		_ = firestoreClient.Close()
	}
}
