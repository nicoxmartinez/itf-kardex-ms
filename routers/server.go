package routers

import (
	"itf-kardex-ms/handlers"
	"log"
	"net/http"
)

func SetServer(port string) {
	addr := ":" + port

	// Enpoint para el checkeo de salud del servidor
	http.HandleFunc("/kardex/api/health", CORS(handlers.HealthHandler))
	// Endpoint para enviar un mensaje a la cola de RabbitMQ
	http.HandleFunc("POST /kardex/api/send/{queue}", CORS(handlers.EnviarMensajeQueue))

	// Inicia un servidor HTTP en una dirección TCP
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Error en http.ListenAndServe (%s): %v", addr, err)
	}
}
