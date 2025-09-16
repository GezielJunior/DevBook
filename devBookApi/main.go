package main

import (
	"devBookApi/src/router"
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Println("Rodando a Api!")

	router := router.Generate()

	log.Fatal(http.ListenAndServe(":8000", router))

	fmt.Println("Servidor rodando na porta localhost:8000")
}
