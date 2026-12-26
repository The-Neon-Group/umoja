package main

import (
	"context"
	"log"
	"os"
	"time"

	"theneon.group/umoja/crdtsync"
	"theneon.group/umoja/internal/auth"
	"theneon.group/umoja/internal/crypto"
	"theneon.group/umoja/storage"
)

func main() {
	local, err := storage.NewLocalStore("./central.db")
	if err != nil {
		log.Fatal(err)
	}
	defer local.Close()

	var store *crdtsync.Store
	if keyHex := os.Getenv("UMOJA_KEY"); keyHex != "" {
		cipher, err := crypto.NewFromHex(keyHex)
		if err != nil {
			log.Fatalf("UMOJA_KEY invalid: %v", err)
		}
		store = crdtsync.NewEncrypted(local, cipher)
	} else {
		log.Println("WARNING: UMOJA_KEY not set - central DB stores plaintext")
		store = crdtsync.New(local)
	}

	authStore, err := auth.NewSQLiteStore("./auth.db")
	if err != nil {
		log.Fatal(err)
	}
	defer authStore.Close()

	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET must be set to at least 32 bytes")
	}

	tokens, err := auth.NewTokenManager(secret, 15*time.Minute, 7*24*time.Hour)
	if err != nil {
		log.Fatal(err)
	}

	service := auth.NewService(authStore, tokens)

	if email := os.Getenv("ADMIN_EMAIL"); email != "" {
		if err := authStore.BootstrapAdmin(
			context.Background(),
			email,
			os.Getenv("ADMIN_PASSWORD"),
		); err != nil {
			log.Fatalf("bootstrap admin: %v", err)
		}
	}

	router := newRouter(store, service)
	router.Run("localhost:8080")
}
