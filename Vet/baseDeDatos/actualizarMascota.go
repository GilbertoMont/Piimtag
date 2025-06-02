package basededatos

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func ActualizarMascota(c *gin.Context) {
	var req struct {
		Mascota models.Mascotas `json:"mascota" binding:"required"`
	}

	// Intentar vincular JSON a la estructura
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Error al vincular JSON: %v", err) // Debugging
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Printf("Datos recibidos: %+v", req) // Debugging

	id := c.Param("id")
	log.Printf("Actualizando mascota con ID: %s", id) // Debugging

	var mascota models.Mascotas
	if err := setup.DB.Where("Uid = ?", id).First(&mascota).Error; err != nil {
		log.Println("Error al buscar la mascota:", err)
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Validaciones: asegurarse de que ciertos campos no estén vacíos
	if req.Mascota.Especie == "" {
		log.Println("Error: El campo Especie no puede estar vacío")
		c.JSON(http.StatusBadRequest, gin.H{"error": "El campo Especie no puede estar vacío"})
		return
	}
	if req.Mascota.Raza == "" {
		log.Println("Error: El campo Raza no puede estar vacío")
		c.JSON(http.StatusBadRequest, gin.H{"error": "El campo Raza no puede estar vacío"})
		return
	}
	if req.Mascota.Sexo == "" {
		log.Println("Error: El campo Sexo no puede estar vacío")
		c.JSON(http.StatusBadRequest, gin.H{"error": "El campo Sexo no puede estar vacío"})
		return
	}
	if req.Mascota.Talla == "" {
		log.Println("Error: El campo Talla no puede estar vacío")
		c.JSON(http.StatusBadRequest, gin.H{"error": "El campo Talla no puede estar vacío"})
		return
	}
	if req.Mascota.RasgosEspecificos == "" {
		log.Println("Error: El campo RasgosEspecificos no puede estar vacío")
		c.JSON(http.StatusBadRequest, gin.H{"error": "El campo RasgosEspecificos no puede estar vacío"})
		return
	}
	if req.Mascota.FechaNacimiento == "" {
		log.Println("Error: El campo FechaNacimiento no puede estar vacío")
		c.JSON(http.StatusBadRequest, gin.H{"error": "El campo FechaNacimiento no puede estar vacío"})
		return
	}
	if req.Mascota.Caracteristicas == "" {
		log.Println("Error: El campo Caracteristicas no puede estar vacío")
		c.JSON(http.StatusBadRequest, gin.H{"error": "El campo Caracteristicas no puede estar vacío"})
		return
	}
	if req.Mascota.Recomendaciones == "" {
		log.Println("Error: El campo Recomendaciones no puede estar vacío")
		c.JSON(http.StatusBadRequest, gin.H{"error": "El campo Recomendaciones no puede estar vacío"})
		return
	}
	if req.Mascota.CondicionMedica == "" {
		log.Println("Error: El campo CondicionMedica no puede estar vacío")
		c.JSON(http.StatusBadRequest, gin.H{"error": "El campo CondicionMedica no puede estar vacío"})
		return
	}

	// Manejo de nueva imagen
	if file, err := c.FormFile("foto"); err == nil {
		if file.Size > 5*1024*1024 {
			log.Printf("El archivo es demasiado grande: %s", file.Filename) // Debugging
			c.JSON(http.StatusBadRequest, gin.H{"error": "El archivo es demasiado grande. El tamaño máximo permitido es de 5 MB."})
			return
		}

		extension := filepath.Ext(file.Filename)
		nuevoNombreArchivo := strings.ToLower(mascota.Email + "-" + mascota.Nombre + "-" + mascota.UID + extension)
		nuevoPath := filepath.Join(uploadBaseDir, nuevoNombreArchivo)

		if err := c.SaveUploadedFile(file, nuevoPath); err != nil {
			log.Printf("Error al guardar la imagen: %v", err) // Debugging
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar la imagen: " + err.Error()})
			return
		}

		imagenAnteriorPath := filepath.Join(uploadBaseDir, mascota.RutaImagen)
		if err := os.Remove(imagenAnteriorPath); err != nil {
			log.Println("Error al eliminar la imagen anterior:", err) // Debugging
		}

		mascota.RutaImagen = nuevoNombreArchivo
	}

	log.Printf("Actualizando los campos de la mascota: %+v", req.Mascota) // Debugging

	// Actualizar campos
	mascota.Especie = req.Mascota.Especie
	mascota.Raza = req.Mascota.Raza
	mascota.Sexo = req.Mascota.Sexo
	mascota.Talla = req.Mascota.Talla
	mascota.RasgosEspecificos = req.Mascota.RasgosEspecificos
	mascota.FechaNacimiento = req.Mascota.FechaNacimiento
	mascota.Vacunacion = req.Mascota.Vacunacion
	mascota.Caracteristicas = req.Mascota.Caracteristicas
	mascota.Recomendaciones = req.Mascota.Recomendaciones
	mascota.CondicionMedica = req.Mascota.CondicionMedica
	mascota.Extraviado = req.Mascota.Extraviado
	if mascota.FechaExtraviado != nil && *mascota.FechaExtraviado != "" {
		// Parsear string original a time.Time
		parsed, err := time.Parse(time.RFC3339, *mascota.FechaExtraviado)
		if err != nil {
			log.Printf("Error al parsear FechaExtraviado: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Formato de fecha inválido"})
			return
		}

		// Formatear como YYYY-MM-DD
		formatted := parsed.Format("2006-01-02")
		mascota.FechaExtraviado = &formatted
	} else {
		mascota.FechaExtraviado = nil
	}

	log.Printf("Guardando cambios para mascota: %+v", mascota) // Debugging

	// Guardar cambios
	if err := setup.DB.Where("Uid = ?", id).Save(&mascota).Error; err != nil {
		log.Printf("Error al guardar cambios: %v", err) // Debugging
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Printf("Mascota actualizada con éxito: %+v", mascota) // Debugging
	c.JSON(http.StatusOK, gin.H{"message": "Mascota actualizada con éxito", "mascota": mascota})
}
