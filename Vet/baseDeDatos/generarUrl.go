package basededatos

import (
	mo "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	utils "Vet-Unificado/Vet/Utils"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func GenerateAndSaveURL(c *gin.Context) {
	uid := utils.GenerarContraseña(6) // Generar UID de longitud 10

	// Asegurarse de que el UID sea único
	for {
		if verificarUIDUnico(uid) {
			// Si el UID es único, salir del bucle
			break
		}
		// Si el UID ya existe, generar uno nuevo
		uid = utils.GenerarContraseña(6)
	}

	// Generar un timestamp y un token de acceso ficticio
	timestamp := time.Now().Unix()
	token := utils.GenerarContraseña(15)

	// Crear la URL compleja
	generatedURL := fmt.Sprintf("https://piimtag.com/api/v1/resource?uid=%s&timestamp=%d&token=%s", uid, timestamp, token)

	// Crear la URL en la base de datos
	url := mo.Tag{UID: uid, URL: generatedURL}
	if err := setup.DB.Create(&url).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar en la base de datos"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"uid": uid, "url": generatedURL})
}
