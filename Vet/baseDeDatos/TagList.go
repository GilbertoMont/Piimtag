package basededatos

import (
	mo "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"fmt"
	"log"
	"net/http"
	"time"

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

func GetVentas(c *gin.Context) {
	var placas []mo.Placas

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
		if err := setup.DB.Where("status = ?", asignado).Find(&placas).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
			return
		}
	} else {
		// Consultar todos los registros en la tabla Tags si no se proporciona el filtro
		if err := setup.DB.Find(&placas).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los datos"})
			return
		}
	}

	// Responder con la lista de tags
	c.JSON(http.StatusOK, placas)
}

func EntregarPlaca(c *gin.Context) {
	var compra mo.EntregaRequest

	// Decodificar el cuerpo JSON de la solicitud
	if err := c.ShouldBindJSON(&compra); err != nil {
		c.JSON(400, gin.H{
			"error": fmt.Sprintf("Error al leer los datos: %v", err),
		})
		return
	}

	// Buscar el registro de Placas usando el código recibido en el JSON
	var placa mo.Placas
	if err := setup.DB.Where("Codigo = ?", compra.Codigo).First(&placa).Error; err != nil {
		// Si no se encuentra el registro, devolver un error
		c.JSON(http.StatusNotFound, gin.H{"error": "Placa no encontrada"})
		return
	}

	var Veterinaria mo.Veterinarias
	// Busca al usuario por su correo electrónico
	if err := setup.DB.Where("UIDVets = ? ", compra.UIDVets).First(&Veterinaria).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
		return
	}

	// Actualizar los campos necesarios
	placa.Veterinaria = Veterinaria.Nombre
	placa.FechaEntrega = time.Now() // Asignamos la fecha de entrega actual
	placa.Status = true             // Marcamos la placa como entregada
	placa.UIDTag = compra.UIDTag    // Asignamos el UID del Tag recibido en la solicitud

	// Intentamos guardar los cambios en la base de datos
	if err := setup.DB.Save(&placa).Error; err != nil {
		c.JSON(500, gin.H{
			"error": fmt.Sprintf("Error al actualizar el registro en la base de datos: %v", err),
		})
		return
	}

	// Registrar mensaje de éxito
	log.Println("Compra actualizada exitosamente.")

	// Devolver una respuesta exitosa
	c.JSON(200, gin.H{
		"message": "Compra actualizada exitosamente",
	})
}
