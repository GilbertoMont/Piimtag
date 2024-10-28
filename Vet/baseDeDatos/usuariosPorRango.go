package basededatos

import (
	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// GetUsersCountByDateRange obtiene la cantidad de usuarios que se registraron entre dos fechas
func GetUsersCountByDateRange(c *gin.Context) {
	var dates struct {
		Start string `json:"start"` // Formato: YYYY-MM-DD
		End   string `json:"end"`   // Formato: YYYY-MM-DD
	}

	// Bind JSON request
	if err := c.ShouldBindJSON(&dates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Formato JSON inválido"})
		return
	}

	// Convertir las fechas a objetos time.Time
	start, err := time.Parse("2006-01-02", dates.Start)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Fecha de inicio inválida"})
		return
	}

	end, err := time.Parse("2006-01-02", dates.End)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Fecha de fin inválida"})
		return
	}

	// Contar los usuarios que se registraron entre las fechas
	var count int64
	if err := setup.DB.Model(&models.Usuario{}).Where("created_at BETWEEN ? AND ?", start, end).Count(&count).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Responder con la cantidad de usuarios
	c.JSON(http.StatusOK, gin.H{"count": count})
}
