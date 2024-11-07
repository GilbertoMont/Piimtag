package basededatos

import (
	"fmt" // Asegúrate de importar el paquete log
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
		fmt.Println("Error al vincular JSON:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fmt.Println("Datos de login recibidos:", req)

	var usuario models.Usuario

	// Buscar el usuario en la base de datos por email
	if err := setup.DB.Where("email = ?", req.Email).First(&usuario).Error; err != nil {
		fmt.Println("Usuario no encontrado:", req.Email)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales inválidas"})
		return
	}

	fmt.Println("Usuario encontrado:", usuario)

	// Comparar la contraseña en texto claro recibida con la almacenada (encriptada)
	if err := bcrypt.CompareHashAndPassword([]byte(usuario.Password), []byte(req.Password)); err != nil {
		fmt.Println("Contraseña inválida para el usuario:", req.Email)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Contraseña inválidas"})
		return
	}

	fmt.Println("Inicio de sesión exitoso para el usuario:", usuario.Email)

	// Responder con el tipo de usuario y el nombre, excluyendo información sensible
	c.JSON(http.StatusOK, gin.H{
		"tipo":   usuario.UserType,
		"status": usuario.Status,
		"nombre": usuario.Nombre, // Asegúrate de que el campo 'Nombre' exista en el modelo Usuario
	})
}

