package handlers

import (
	"fmt"
	"itf-kardex-ms/conect"
	"log"
)

func LeerQueue(cola string) {
	fmt.Printf("Lanzo Lectura de Queue %s\n", cola)

	conn, err := conect.ConnectRabbitMQ()
	if err != nil {
		log.Printf("Error conectando a RabbitMQ para cola %s: %v", cola, err)
		return
	}

	err = conn.Subscribe(cola, func(err error, msg string) {
		if err != nil {
			log.Printf("Error en mensaje: %v", err)
			return
		}
		fmt.Printf("Mensaje recibido en [%s]: %s\n", cola, msg)
	})
	if err != nil {
		log.Printf("Error en Subscribe (%s): %v", cola, err)
		_ = conn.Close()
	}
}
