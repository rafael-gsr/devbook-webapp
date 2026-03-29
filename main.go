package main

import (
	"fmt"
	"log"
	"net/http"

	"webapp/src/router"
)

func main() {
	fmt.Println("running WebApp!")

	r := router.CreateRouter()

	log.Fatal(http.ListenAndServe(":3000", r))
}
