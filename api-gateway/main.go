package main

import (
	"api-gateway/api"
	"api-gateway/pkg"
	"log"
)

func main() {
	dial, err := pkg.DialWithUserService()
	if err != nil {
		log.Fatal(err)
	}
	api.NewGin(*dial)
}
