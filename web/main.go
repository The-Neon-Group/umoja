package main

import (
	"log"
	"os"

	"theneon.group/umoja/crdtsync"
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

	router := newRouter(store)
	router.Run("localhost:8080")
}
