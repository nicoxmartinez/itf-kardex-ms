package handlers

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"itf-kardex-ms/conect"
	"itf-kardex-ms/models"
	"log"
	"net/http"
	"strings"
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

func EnviarMensajeQueue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		models.NewAPIError(http.StatusMethodNotAllowed, "Método no permitido").WriteResponse(w)
		return
	}

	cola := strings.TrimSpace(r.PathValue("queue"))
	if cola == "" {
		cola = strings.TrimSpace(r.URL.Query().Get("queue"))
	}
	if cola == "" {
		models.NewAPIError(http.StatusBadRequest, "El nombre de la cola es obligatorio").WriteResponse(w)
		return
	}

	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || len(strings.TrimSpace(string(rawBody))) == 0 {
		models.NewAPIError(http.StatusBadRequest, "El cuerpo de la solicitud está vacío").WriteResponse(w)
		return
	}
	defer r.Body.Close()

	var productoIDoc models.ProductoIDoc
	if err := xml.Unmarshal(rawBody, &productoIDoc); err != nil {
		models.NewAPIError(http.StatusBadRequest, "XML/IDoc inválido para ProductoIDoc", err.Error()).WriteResponse(w)
		return
	}

	if strings.TrimSpace(productoIDoc.Codigo) == "" {
		models.NewAPIError(http.StatusBadRequest, "El campo Codigo es obligatorio en ProductoIDoc").WriteResponse(w)
		return
	}

	payloadXML, err := productoIDoc.ToXML()
	if err != nil {
		models.NewAPIError(http.StatusInternalServerError, "Error serializando ProductoIDoc a XML", err.Error()).WriteResponse(w)
		return
	}

	conn, err := conect.ConnectRabbitMQ()
	if err != nil {
		log.Printf("Error conectando a RabbitMQ para publicar en %s: %v", cola, err)
		models.NewAPIError(http.StatusInternalServerError, "No se pudo conectar a RabbitMQ").WriteResponse(w)
		return
	}
	defer conn.Close()

	if err := conn.Publish(cola, payloadXML, "application/xml"); err != nil {
		log.Printf("Error publicando mensaje en cola %s: %v", cola, err)
		models.NewAPIError(http.StatusInternalServerError, "Error al enviar el mensaje a la cola").WriteResponse(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":  "enqueued",
		"queue":   cola,
		"codigo":  strings.TrimSpace(productoIDoc.Codigo),
		"payload": string(payloadXML),
	})
}
