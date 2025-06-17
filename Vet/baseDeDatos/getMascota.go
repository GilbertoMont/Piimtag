package basededatos

import (
	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	utils "Vet-Unificado/Vet/Utils"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func GetMascota(c *gin.Context) {
	var req models.UidRequest

	if err := c.ShouldBindJSON(&req); err != nil || req.Uid == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UID es requerido"})
		return
	}

	var mascota models.Mascotas
	if err := setup.DB.First(&mascota, "uid = ?", req.Uid).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
		return
	}

	var tag models.Tag
	tagURL := ""

	// Intentar encontrar el tag
	if err := setup.DB.First(&tag, "uid = ?", req.Uid).Error; err != nil {
		// Si no lo encuentra, generar la URL
		timestamp := time.Now().Unix()
		token := utils.GenerarContraseña(15)

		tagURL = fmt.Sprintf("https://piimtag.com/api/v1/resource?uid=%s&timestamp=%d&token=%s", req.Uid, timestamp, token)
	} else {
		tagURL = tag.URL
	}

	c.JSON(http.StatusOK, gin.H{
		"mascota": mascota,
		"url":     tagURL,
		"emaild":  mascota.Email,
	})
}

func GetUser(c *gin.Context) {
	var req models.BuscarMascotasRequest

	// Bind JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UID es requerido"})
		return
	}

	// Validate Email (UID)
	if req.Email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "UID no puede estar vacío"})
		return
	}

	var user models.Usuario

	// Buscar el usuario en la tabla "usuarios"
	err := setup.DB.First(&user, "email = ?", req.Email).Error
	if err == nil {
		// Encontró el usuario en la tabla usuarios
		c.JSON(http.StatusOK, gin.H{"Usuario": user})
		return
	}

	// Si no se encontró, buscar en la tabla UsuariosNoPiimtag
	var userNoPiimtag models.UsuariosNoPiimtag
	err = setup.DB.Table("UsuariosNoPiimtag").Where("email = ?", req.Email).First(&userNoPiimtag).Error
	if err == nil {
		// Encontró el usuario en UsuariosNoPiimtag
		c.JSON(http.StatusOK, gin.H{"Usuario": userNoPiimtag})
		return
	}

	// No encontró usuario en ninguna tabla
	c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
}
