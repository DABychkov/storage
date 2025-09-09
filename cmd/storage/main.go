package main

import (
	"fmt"
	"log"

	"github.com/DABychkov/storage/internal/storage"
)

func main() {
	st := storage.NewStorage()
	fmt.Println("Hello, Storage!", st)
	file, err := st.Upload("file.txt", []byte("file content"))
	if err != nil {
		log.Fatal(err)
	}
	fileFound, err := st.GetByID(file.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Uploaded file:", file)
	fmt.Println("Found file:", fileFound)
}
