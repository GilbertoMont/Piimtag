package basededatos

import (
	mo "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetAllTags obtiene todos los registros de la tabla Tags, con la opción de filtrar por el campo Asignado.
func GetAllTags(c *gin.Context) {
	var tags []mo.Tag

	// Obtener el parámetro de consulta "asignado"
	asignadoStr := c.Query("asignado")

	// Verificar si se proporcionó un valor para "asignado"
	if asignadoStr != "" {
		var asignado bool
		// Convertir el valor de cadena a booleano
		if asignadoStr == "true" {
			asignado = true
		} else if asignadoStr == "false" {
			asignado = false
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Valor inválido para 'asignado'. Debe ser 'true' o 'false'."})
			return
		}

		// Consultar registros en la tabla Tags donde Asignado coincide con el valor proporcionado
		if err := setup.DB.Where("asignado = ?", asignado).Find(&tags).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
			return
		}
	} else {
		// Consultar todos los registros en la tabla Tags si no se proporciona el filtro
		if err := setup.DB.Find(&tags).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
			return
		}
	}

	// Responder con la lista de tags
	c.JSON(http.StatusOK, tags)
}
