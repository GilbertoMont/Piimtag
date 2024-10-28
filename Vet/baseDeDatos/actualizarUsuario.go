package basededatos

import (
	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func ActualizarUsuario(c *gin.Context) {
	var req models.UsuarioUpdateRequest

	// Vincular los datos JSON al modelo Usuario
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verificar si el usuario existe mediante el email
	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", req.Email).First(&usuario).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Actualizar los campos del usuario (sin cambiar el email)
	usuario.Nombre = req.Nombre
	usuario.Direccion = req.Direccion
	usuario.Telefono = req.Telefono

	// Si se proporciona una nueva contraseña, se actualiza
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Println("Error al encriptar la contraseña:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
			return
		}
		usuario.Password = string(hashedPassword)
	}

	// Guardar los cambios en la base de datos para el usuario
	if err := setup.DB.Save(&usuario).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Responder con el usuario actualizado
	c.JSON(http.StatusOK, gin.H{"usuario": usuario})
}
