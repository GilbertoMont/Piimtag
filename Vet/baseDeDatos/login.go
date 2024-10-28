package basededatos

import (
	"net/http"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Estructura para la solicitud de login
type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"` // Se espera que la contraseña esté en texto claro
}

func Login(c *gin.Context) {
	var req LoginRequest

	// Vincular los datos JSON a la estructura LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var usuario models.Usuario

	// Buscar el usuario en la base de datos por email
	if err := setup.DB.Where("email = ?", req.Email).First(&usuario).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales inválidas"})
		return
	}

	// Comparar la contraseña en texto claro recibida con la almacenada (encriptada)
	if err := bcrypt.CompareHashAndPassword([]byte(usuario.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Contraseña inválidas"})
		return
	}

	// Responder con el tipo de usuario y el nombre, excluyendo información sensible
	c.JSON(http.StatusOK, gin.H{
		"tipo":   usuario.UserType,
		"status": usuario.Status,
		"nombre": usuario.Nombre, // Asegúrate de que el campo 'Nombre' exista en el modelo Usuario
	})
}
