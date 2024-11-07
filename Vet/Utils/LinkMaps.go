package utils

import (
	"fmt"
	"net/http"
	"time"

	mo "Vet-Unificado/Vet/Models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UpdateLocationRequest struct {
	UID      string  `json:"uid"`
	Latitud  float64 `json:"latitud"`
	Longitud float64 `json:"longitud"`
}

type ResponseMessage struct {
	Message string `json:"message"`
}

func GenerarLinkGoogleMaps(latitud, longitud float64) string {
	return fmt.Sprintf("https://www.google.com/maps?q=%f,%f", latitud, longitud)
}

// Función para actualizar la mascota en la base de datos
func ActualizarMascota(db *gorm.DB, uid string, latitud, longitud float64) error {
	ubicacion := GenerarLinkGoogleMaps(latitud, longitud)
	ahora := time.Now()

	err := db.Model(&mo.Mascotas{}).Where("Uid = ?", uid).Updates(mo.Mascotas{
		UltimaVezVisto: &ahora,
		Ubicacion:      ubicacion,
		Latitud:        latitud,
		Longitud:       longitud,
	}).Error

	return err
}

func UpdateLocationHandler(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req UpdateLocationRequest

		// Decodificar el JSON recibido
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Error al decodificar el JSON"})
			return
		}

		// Validar latitud y longitud
		if req.Latitud < -90 || req.Latitud > 90 || req.Longitud < -180 || req.Longitud > 180 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Latitud o longitud fuera de rango"})
			return
		}

		// Actualizar la mascota
		if err := ActualizarMascota(db, req.UID, req.Latitud, req.Longitud); err != nil {
			// Log del error para depuración
			fmt.Println("Error al actualizar la mascota:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar la mascota"})
			return
		}

		// Responder con éxito
		c.JSON(http.StatusOK, ResponseMessage{Message: "Ubicación actualizada correctamente"})
	}
}
