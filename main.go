package main

import (
	"fmt"
	"itf-kardex-ms/routers"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	//cargo variables de entorno
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error en cargar las variables de entorno")
	}
	appEnv := os.Getenv("APP_ENV")
	port := os.Getenv("PORT_APP")
	//Iniciar el server
	fmt.Printf("Servidor iniciado en el puerto: %s / entorno: %s\n", port, appEnv)
	routers.SetServer(port)
}
