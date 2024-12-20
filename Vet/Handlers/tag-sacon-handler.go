package handlers

import (
	"fmt"
	"log"
	"net/http"
	"time"

	models "Vet-Unificado/Vet/Models"
	utils "Vet-Unificado/Vet/Utils"
	bd "Vet-Unificado/Vet/baseDeDatos"
	email "Vet-Unificado/Vet/emailServices"

	"github.com/gin-gonic/gin"
)

func SendEmailHandler(c *gin.Context) {
	// Decodificar los datos JSON del cuerpo de la solicitud
	var data models.EmailData
	if err := c.ShouldBindJSON(&data); err != nil {
		// Si hay un error al decodificar, devolver error 400 (Bad Request)
		log.Printf("Error al decodificar los datos JSON: %v", err) // Debug
		c.JSON(400, gin.H{
			"error": fmt.Sprintf("Error al decodificar los datos: %v", err),
		})
		return
	}

	log.Printf("Datos recibidos: %+v", data) // Debug

	// Asignar la fecha de escaneo actual en el formato dd-mm-aaaa hh:mm
	data.FechaHoraEscaneo = time.Now().Format("02-01-2006 15:04")      // Formato: dd-mm-aaaa hh:mm
	log.Printf("Fecha de escaneo asignada: %s", data.FechaHoraEscaneo) // Debug

	// Obtener el correo electrónico de la mascota usando el CodigoPlaca
	correo, err := bd.BuscarEmailMascota(data.CodigoPlaca)
	if err != nil {
		// Si ocurre un error al buscar el email, devolver error 500 (Internal Server Error)
		log.Printf("Error al buscar el email de la mascota para CodigoPlaca %s: %v", data.CodigoPlaca, err) // Debug
		c.JSON(500, gin.H{
			"error": fmt.Sprintf("Error al obtener el email de la mascota: %v", err),
		})
		return
	}

	log.Printf("Correo electrónico de la mascota: %s", correo) // Debug

	// Generar el link de Google Maps si hay latitud y longitud
	var googleMapsLink string
	if data.Latitud != 0 && data.Longitud != 0 {
		googleMapsLink = utils.GenerarLinkGoogleMaps(data.Latitud, data.Longitud)
		log.Printf("Ubicación disponible, link generado: %s", googleMapsLink) // Debug
	} else {
		googleMapsLink = "Ubicación no disponible"
		log.Printf("No se encontró ubicación, mensaje alternativo: %s", googleMapsLink) // Debug
	}

	// Incluir el link de Google Maps en los datos a enviar
	data.UbicacionEscaneo = googleMapsLink

	// Llamar a la función para enviar el correo
	err = email.SendEmailWithTemplate(correo, "Notificación de Escaneo de Mascota", data)
	if err != nil {
		// Si ocurre un error al enviar el correo, devolver error 500 (Internal Server Error)
		log.Printf("Error al enviar el correo a %s: %v", correo, err) // Debug
		c.JSON(500, gin.H{
			"error": fmt.Sprintf("Error al enviar el correo: %v", err),
		})
		return
	}

	// Responder con éxito
	log.Println("Correo enviado exitosamente") // Debug
	c.JSON(200, gin.H{
		"message": "Correo enviado exitosamente",
	})
}

func SolicitarAccesoHistorial(c *gin.Context) {
	var request models.PeticionHistorialRequest

	// Validar los datos del cuerpo de la solicitud
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Llamar a la función que envía la petición
	if err := email.EnviarPeticionHistorial(request.To, request.Nombre, request.UID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Petición de acceso al historial enviada exitosamente."})
}

func SolicitarCodigoPassword(c *gin.Context) {
	var request models.BuscarMascotasRequest

	// Validar los datos del cuerpo de la solicitud
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Llamar a la función que envía la petición
	if err := email.EnviarCodigoReset(request.Email); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Codigo para cambio de contraseña enviado exitosamente."})
}
