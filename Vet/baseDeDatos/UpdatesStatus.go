package basededatos

import (
	mo "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// UpdateAssignedStatus actualiza el campo Asignado de un Tag específico por UID.
func UpdateAssignedStatus(c *gin.Context) {
	var input struct {
		UID      string `json:"uid" binding:"required"` // Agregar UID como requerido
		Asignado bool   `json:"asignado"`
	}

	// Leer el cuerpo de la solicitud
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	var tag mo.Tag

	// Buscar el Tag por UID
	if err := setup.DB.First(&tag, "uid = ?", input.UID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tag no encontrado"})
		return
	}

	// Actualizar el campo Asignado y FechaAsignacion
	tag.Asignado = input.Asignado
	currentTime := time.Now()
	tag.FechaAsignacion = &currentTime // Establecer la fecha actual

	// Guardar los cambios en la base de datos
	if err := setup.DB.Save(&tag).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el Tag"})
		return
	}

	// Responder con el Tag actualizado
	c.JSON(http.StatusOK, tag)
}

// UpdateAssignedStatus actualiza el campo Asignado de un Tag específico por UID.
func UpdateUserStatus(c *gin.Context) {
	var input struct {
		Email       string `json:"email" binding:"required"`
		StatusField string `json:"status_field" binding:"required"`
		Status      bool   `json:"status"`
	}

	// Leer el cuerpo de la solicitud
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Imprimir el email para depuración
	fmt.Println("Email a buscar:", input.Email)
	fmt.Println("Campo a actualizar:", input.StatusField)

	// Actualizar el campo correspondiente
	if err := setup.DB.Model(&mo.Usuario{}).
		Where("email = ?", input.Email).
		Update(input.StatusField, input.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado del Usuario"})
		return
	}

	// Responder con un mensaje de éxito
	c.JSON(http.StatusOK, gin.H{"message": "Estado actualizado correctamente"})
}
