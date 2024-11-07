package basededatos

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

func FetchUsernames(c *gin.Context) {
	// Hacer la solicitud GET para obtener la lista de usernames
	resp, err := http.Get("https://www.piimtag.com/Usernames")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Error al obtener los nombres de usuario",
		})
		return
	}
	defer resp.Body.Close()

	// Leer la respuesta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Error al leer la respuesta del servidor",
		})
		return
	}

	// Convertir la respuesta en una lista de strings
	var usernames []string
	err = json.Unmarshal(body, &usernames)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Error al procesar los datos del servidor",
		})
		return
	}

	// Imprimir los usernames obtenidos en la consola
	fmt.Println("Usernames obtenidos:", usernames)

	// Devolver la lista de usernames en formato JSON
	c.JSON(http.StatusOK, usernames)
}
