package main

import (
	"inserter/internal"
	filestore "shared/pkg/file-store"

	"github.com/joho/godotenv"
)

func main() {
	er := godotenv.Load(".env")
	if er != nil {
		panic(er)
	}
	if err := filestore.InitFileStore(); err != nil {
		panic(err)
	}
	if err := internal.InsertLatestData(); err != nil {
		panic(err)
	}
}
