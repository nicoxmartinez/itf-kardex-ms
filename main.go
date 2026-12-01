package main

import (
	"fmt"
	"itf-kardex-ms/routers"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// Cargo variables de entorno
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error en cargar las variables de entorno")
	}
	// Leer las colas de mensaje en RabbitMQ
	routers.SetQueue()
	// Mensaje de inicio del servidor
	appEnv := os.Getenv("APP_ENV")
	port := os.Getenv("PORT_APP")
	fmt.Printf("Servidor iniciado en el puerto: %s / entorno: %s\n", port, appEnv)
	// Iniciar el server
	routers.SetServer(port)
	select {}
}
