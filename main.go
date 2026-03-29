package main

import (
	"fmt"
	"log"
	"net/http"

	"webapp/src/router"
	"webapp/src/utils"
)

func main() {
	fmt.Println("running WebApp!")
	utils.ConfigureTemplates()

	r := router.CreateRouter()

	log.Fatal(http.ListenAndServe(":3000", r))
}
