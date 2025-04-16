package mascotas

import (
	"fmt"
	"net/http"

	bd "Vet-Unificado/gin-vet-front/BaseDeDatos"

	"github.com/gin-gonic/gin"
)

// HandleEditPet maneja la solicitud para obtener y mostrar los detalles de una mascota en la página de edición.
func HandleEditPet(c *gin.Context) {
	token := c.Param("token") // Suponiendo que el token se pasa como un parámetro de la URL

	// Intentar obtener la información de la mascota
	pet, url, emaild, err := bd.FetchPetInfo(token)
	if err != nil {
		// Loguear el error para diagnóstico
		fmt.Printf("Error fetching pet info: %v\n", err)

		// Redirigir a la página de error
		c.HTML(http.StatusInternalServerError, "404.html", gin.H{
			"error": "No se pudo obtener la información de la mascota",
		})
		return
	}

	// Renderizar la página de edición de la mascota
	c.HTML(http.StatusOK, "pet-update.html", gin.H{
		"mascota": pet, // Aquí debe ser el objeto Pet
		"url":     url,
		"emaild":  emaild,
	})
}
