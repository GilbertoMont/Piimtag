package handlers

import (
	models "Vet-Unificado/Vet/Models"
	"context"
	"net/http"

	email "Vet-Unificado/Vet/emailServices"

	"github.com/gin-gonic/gin"
)

func SendNotificationEmailHandler(c *gin.Context) {
	// Crear un contexto
	ctx := context.Background()

	// Definir una variable para el payload
	var payload models.RequestPayload

	// Parsear el JSON del cuerpo de la solicitud
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Llamar a la función para enviar el email
	if err := email.SendNotificationEmail(ctx, payload); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to send email", "details": err.Error()})
		return
	}

	// Responder con éxito
	c.JSON(http.StatusOK, gin.H{"message": "Notification email sent successfully"})
}
