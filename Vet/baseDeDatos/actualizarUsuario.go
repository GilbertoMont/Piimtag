package basededatos

import (
	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"net/http"

	"github.com/gin-gonic/gin"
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
	if req.Nombre != "" {
		usuario.Nombre = req.Nombre
	}
	if req.Direccion != "" {
		usuario.Direccion = &req.Direccion
	}
	if req.Telefono != "" {
		usuario.Telefono = &req.Telefono
	}
	if req.Municipio != "" {
		usuario.Municipio = &req.Municipio
	}
	if req.Estado != "" {
		usuario.Estado = &req.Estado
	}

	// Guardar los cambios en la base de datos para el usuario
	if err := setup.DB.Save(&usuario).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Responder con el usuario actualizado
	c.JSON(http.StatusOK, gin.H{"usuario": usuario})
}

func ActualizarVeterinario(c *gin.Context) {
	var req models.VeterinarioUpdateRequest

	// Vincular los datos JSON al modelo Usuario
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verificar si el usuario existe mediante el email
	var usuario models.Veterinarios
	if err := setup.DB.Where("email = ?", req.Email).First(&usuario).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Actualizar los campos del usuario (sin cambiar el email)
	if req.Nombre != "" {
		usuario.Nombre = req.Nombre
	}
	if req.Direccion != "" {
		usuario.Direccion = req.Direccion
	}
	if req.Telefono != "" {
		usuario.Telefono = req.Telefono
	}
	if req.Municipio != "" {
		usuario.Municipio = req.Municipio
	}
	if req.Estado != "" {
		usuario.Estado = req.Estado
	}

	// Guardar los cambios en la base de datos para el usuario
	if err := setup.DB.Save(&usuario).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Responder con el usuario actualizado
	c.JSON(http.StatusOK, gin.H{"usuario": usuario})
}

func ActualizarVeterinaria(c *gin.Context) {
	var req models.VeterinariaUpdateRequest

	// Vincular los datos JSON al modelo Usuario
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Verificar si el usuario existe mediante el email
	var usuario models.Veterinarias
	if err := setup.DB.Where("email = ?", req.Email).First(&usuario).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Actualizar los campos del usuario (sin cambiar el email)
	if req.Nombre != "" {
		usuario.Nombre = req.Nombre
	}
	if req.Direccion != "" {
		usuario.Direccion = req.Direccion
	}
	if req.Telefono != "" {
		usuario.Telefono = req.Telefono
	}
	if req.Municipio != "" {
		usuario.Municipio = req.Municipio
	}
	if req.Estado != "" {
		usuario.Estado = req.Estado
	}
	if req.Encargado != "" {
		usuario.Encargado = req.Encargado
	}

	// Guardar los cambios en la base de datos para el usuario
	if err := setup.DB.Save(&usuario).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Responder con el usuario actualizado
	c.JSON(http.StatusOK, gin.H{"usuario": usuario})
}
