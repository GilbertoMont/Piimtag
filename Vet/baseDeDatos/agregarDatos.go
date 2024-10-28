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

func InsertarUsuario(c *gin.Context) {
	var req models.UsuarioAddRequest

	// Vincular los datos JSON al modelo Usuario
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Encriptar la contraseña
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Error al encriptar la contraseña:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		return
	}

	newUsuario := models.Usuario{
		Email:     req.Email,
		Password:  string(hashedPassword),
		Nombre:    req.Nombre,
		Direccion: req.Direccion,
		Telefono:  req.Telefono,
		DeletedAt: gorm.DeletedAt{},
	}

	// Verificar si el email ya existe
	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", newUsuario.Email).First(&usuario).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El email ya está en uso"})
		return
	}

	// Insertar el nuevo usuario en la base de datos
	if err := setup.DB.Create(&newUsuario).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Responder con el usuario insertado
	c.JSON(http.StatusOK, gin.H{"usuario": newUsuario})
}

func InsertarUsuarioSuperUser(c *gin.Context) {
	var req models.UsuarioAddRequest

	// Vincular los datos JSON al modelo Usuario
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("Error al vincular datos JSON:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verificar que el tipo de usuario no esté vacío y sea válido
	if req.TipoUsuario == "" || (req.TipoUsuario != "Veterinario" && req.TipoUsuario != "SuperUsuario") {
		log.Println("Error: Tipo de usuario inválido:", req.TipoUsuario)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tipo de usuario debe ser 'Veterinario' o 'SuperUsuario'"})
		return
	}

	// Encriptar la contraseña
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Error al encriptar la contraseña:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		return
	}

	newUsuario := models.Usuario{
		Email:     req.Email,
		Password:  string(hashedPassword),
		Nombre:    req.Nombre,
		Direccion: req.Direccion,
		Telefono:  req.Telefono,
		UserType:  req.TipoUsuario, // Añadir el tipo de usuario
		DeletedAt: gorm.DeletedAt{},
	}

	// Verificar si el email ya existe
	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", newUsuario.Email).First(&usuario).Error; err == nil {
		log.Println("Error: El email ya está en uso:", newUsuario.Email)
		c.JSON(http.StatusBadRequest, gin.H{"error": "El email ya está en uso"})
		return
	}

	// Insertar el nuevo usuario en la base de datos
	if err := setup.DB.Create(&newUsuario).Error; err != nil {
		log.Println("Error al insertar el superusuario:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	log.Println("Superusuario insertado exitosamente:", newUsuario.Email)
	// Responder con el usuario insertado
	c.JSON(http.StatusOK, gin.H{"usuario": newUsuario})
}
