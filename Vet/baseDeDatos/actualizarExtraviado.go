package basededatos

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"bytes"

	"github.com/gin-gonic/gin"
)

func ActualizarExtraviado(c *gin.Context) {
	// Leer y mostrar el cuerpo de la solicitud
	body, err := ioutil.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al leer el cuerpo de la solicitud"})
		return
	}
	fmt.Println("Cuerpo de la solicitud:", string(body))
	c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(body)) // Restablecer el cuerpo para el siguiente uso

	var req struct {
		Username   string `json:"username" binding:"required"`
		NombreM    string `json:"nombre_m" binding:"required"`
		Extraviado bool   `json:"extraviado"`
	}

	// Vincular los datos JSON al modelo
	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Println("Error al vincular JSON:", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error de validación: " + err.Error()})
		return
	}

	// Log para verificar los valores recibidos
	fmt.Println("Recibido:", req)

	// Determinar el valor para la columna FechaExtraviado
	var fechaExtraviado *time.Time
	if req.Extraviado {
		now := time.Now() // Fecha y hora actuales
		fechaExtraviado = &now

	} else {
		fechaExtraviado = nil // Null si no está extraviado
	}

	// Intentar actualizar los campos en la base de datos
	result := setup.DB.Model(&models.Mascotas{}).
		Where("Email = ? AND NombreM = ?", req.Username, req.NombreM).
		Updates(map[string]interface{}{
			"Extraviado":      req.Extraviado,
			"FechaExtraviado": fechaExtraviado,
		})

	// Log para verificar si la consulta se ejecutó
	if result.Error != nil {
		fmt.Println("Error al actualizar en la base de datos:", result.Error)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar en la base de datos: " + result.Error.Error()})
		return
	}

	// Log para verificar cuántas filas fueron afectadas
	fmt.Println("Filas afectadas por la actualización:", result.RowsAffected)

	if result.RowsAffected == 0 {
		fmt.Println("No se encontró la mascota para actualizar.")
		c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
		return
	}

	// Responder con un mensaje de éxito
	fmt.Println("Estado actualizado correctamente para:", req.NombreM)
	c.JSON(http.StatusOK, gin.H{"message": "Estado actualizado correctamente"})
}
