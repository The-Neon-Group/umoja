package main

import (
	"log"

	"theneon.group/umoja/crdtsync"
	"theneon.group/umoja/storage"
)

func main() {
	local, err := storage.NewLocalStore("./central.db")
	if err != nil {
		log.Fatal(err)
	}
	router := newRouter(crdtsync.New(local))
	defer local.Close()
	router.Run("localhost:8080")
}
