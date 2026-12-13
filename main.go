package main

import (
	"log"
	"os"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("usage: go run . build|dev")
	}
	var err error
	switch os.Args[1] {
	case "build":
		err = build()
	case "dev":
		err = dev()
	default:
		log.Fatal("usage: go run . build|dev")
	}
	if err != nil {
		log.Fatal(err)
	}
}
