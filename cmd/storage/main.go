package main

import (
	"fmt"

	"github.com/DABychkov/storage/internal/storage"
)

func main() {
	st := storage.NewStorage()
	fmt.Println("Hello, Storage!", st)
}
