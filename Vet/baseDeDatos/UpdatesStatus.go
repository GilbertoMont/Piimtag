package basededatos

import (
	mo "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	em "Vet-Unificado/Vet/emailServices"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// UpdateAssignedStatus actualiza el campo Asignado de un Tag específico por UID.
func UpdateAssignedStatus(c *gin.Context) {
	var input struct {
		UID      string `json:"uid" binding:"required"` // Agregar UID como requerido
		Asignado bool   `json:"asignado"`
	}

	// Leer el cuerpo de la solicitud
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	var tag mo.Tag

	// Buscar el Tag por UID
	if err := setup.DB.First(&tag, "uid = ?", input.UID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tag no encontrado"})
		return
	}

	// Actualizar el campo Asignado
	tag.Asignado = input.Asignado

	// Establecer FechaAsignacion según el valor de Asignado
	if input.Asignado {
		// Si Asignado es true, se establece la fecha actual
		currentTime := time.Now()
		tag.FechaAsignacion = &currentTime
	} else {
		// Si Asignado es false, se establece FechaAsignacion a nil (null)
		tag.FechaAsignacion = nil
	}

	// Guardar los cambios en la base de datos
	if err := setup.DB.Save(&tag).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el Tag"})
		return
	}

	// Responder con el Tag actualizado
	c.JSON(http.StatusOK, tag)
}

// UpdateAssignedStatus actualiza el campo Asignado de un Tag específico por UID.
func UpdateUserStatus(c *gin.Context) {
	var input struct {
		Email       string `json:"email" binding:"required"`
		StatusField string `json:"status_field" binding:"required"`
		Status      bool   `json:"status"`
	}

	// Leer el cuerpo de la solicitud
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Imprimir el email para depuración
	fmt.Println("Email a buscar:", input.Email)
	fmt.Println("Campo a actualizar:", input.StatusField)

	// Actualizar el campo correspondiente
	if err := setup.DB.Model(&mo.Usuario{}).
		Where("email = ?", input.Email).
		Update(input.StatusField, input.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado del Usuario"})
		return
	}

	// Responder con un mensaje de éxito
	c.JSON(http.StatusOK, gin.H{"message": "Estado actualizado correctamente"})
}

func UpdateAccountStatus(c *gin.Context) {
	var input struct {
		Email  string `json:"email" binding:"required"`
		Status bool   `json:"status"`
	}

	// Leer el cuerpo de la solicitud
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Imprimir el email y el estado para depuración
	fmt.Println("Email a actualizar:", input.Email)
	fmt.Println("Estado a actualizar:", input.Status)

	// Intentar actualizar en la tabla `Usuarios`
	var usuario mo.Usuario
	if err := setup.DB.Where("email = ?", input.Email).First(&usuario).Error; err == nil {
		// Si encontramos al usuario en la tabla `Usuarios`
		if err := setup.DB.Model(&usuario).Update("Status", input.Status).Error; err != nil {
			fmt.Println("Error al actualizar el estado en Usuarios:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado en Usuarios"})
			return
		}
		// Respuesta exitosa si se encontró y actualizó en Usuarios
		c.JSON(http.StatusOK, gin.H{"message": "Estado actualizado correctamente en Usuarios"})
		return
	} else if err.Error() != "record not found" {
		// Si ocurre otro error (que no sea no encontrar el registro)
		fmt.Println("Error al buscar en Usuarios:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al buscar el usuario en Usuarios"})
		return
	}

	// Si no lo encontramos en la tabla `Usuarios`, intentamos en `Veterinarios`
	var veterinario mo.Veterinarios
	if err := setup.DB.Where("email = ?", input.Email).First(&veterinario).Error; err == nil {
		// Si encontramos al veterinario en la tabla `Veterinarios`
		if err := setup.DB.Model(&veterinario).Update("Status", input.Status).Error; err != nil {
			fmt.Println("Error al actualizar el estado en Veterinarios:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado en Veterinarios"})
			return
		}
		// Respuesta exitosa si se encontró y actualizó en Veterinarios
		c.JSON(http.StatusOK, gin.H{"message": "Estado actualizado correctamente en Veterinarios"})
		return
	} else if err.Error() != "record not found" {
		// Si ocurre otro error (que no sea no encontrar el registro)
		fmt.Println("Error al buscar en Veterinarios:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al buscar el veterinario en Veterinarios"})
		return
	}

	// Si no lo encontramos en la tabla `Veterinarios`, intentamos en `Veterinarias`
	var veterinaria mo.Veterinarias
	if err := setup.DB.Where("email = ?", input.Email).First(&veterinaria).Error; err == nil {
		// Si encontramos a la veterinaria en la tabla `Veterinarias`
		if err := setup.DB.Model(&veterinaria).Update("Status", input.Status).Error; err != nil {
			fmt.Println("Error al actualizar el estado en Veterinarias:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado en Veterinarias"})
			return
		}
		// Respuesta exitosa si se encontró y actualizó en Veterinarias
		c.JSON(http.StatusOK, gin.H{"message": "Estado actualizado correctamente en Veterinarias"})
		return
	} else if err.Error() != "record not found" {
		// Si ocurre otro error (que no sea no encontrar el registro)
		fmt.Println("Error al buscar en Veterinarias:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al buscar la veterinaria en Veterinarias"})
		return
	}

	var distribuidores mo.Distribuidores
	if err := setup.DB.Where("email = ?", input.Email).First(&distribuidores).Error; err == nil {
		// Si encontramos a la distribuidores en la tabla `Distribuidores`
		if err := setup.DB.Model(&distribuidores).Update("Status", input.Status).Error; err != nil {
			fmt.Println("Error al actualizar el estado en Distribuidores:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado en Distribuidores"})
			return
		}
		// Respuesta exitosa si se encontró y actualizó en Distribuidores
		c.JSON(http.StatusOK, gin.H{"message": "Estado actualizado correctamente en Distribuidores"})
		return
	} else if err.Error() != "record not found" {
		// Si ocurre otro error (que no sea no encontrar el registro)
		fmt.Println("Error al buscar en Distribuidores:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al buscar la distribuidores en Distribuidores"})
		return
	}

	// Si no se encontró en ninguna tabla
	c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado en ninguna de las tablas"})
}

func UpdatePassword(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	// Leer el cuerpo de la solicitud
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Encriptar la nueva contraseña
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Error al encriptar la contraseña:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		return
	}

	// Convertir el hashedPassword []byte a un string
	hashedPasswordStr := string(hashedPassword)

	// Buscar y actualizar la contraseña en las tablas
	if err := findAndUpdatePassword(input.Email, hashedPasswordStr); err != nil {
		// Si no se encuentra en ninguna tabla
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado en ninguna de las tablas"})
		return
	}

	// Si se llega aquí, significa que se actualizó la contraseña con éxito
	em.EnviarCorreoConfirmacionPassword(input.Email)
	c.JSON(http.StatusOK, gin.H{"message": "Contraseña actualizada correctamente"})
}

// Función que busca el email en las tres tablas y realiza la actualización si se encuentra
func findAndUpdatePassword(email, hashedPassword string) error {
	// Primero, buscar en la tabla mo.Usuario
	var usuario mo.Usuario
	if err := setup.DB.Model(&mo.Usuario{}).Where("email = ?", email).First(&usuario).Error; err == nil {
		// Usuario encontrado en la tabla Usuarios
		if err := updatePasswordInUsuarios(email, hashedPassword); err != nil {
			return fmt.Errorf("Error al actualizar la contraseña en Usuarios: %v", err)
		}
		// Éxito al actualizar en Usuarios
		return nil
	}

	// Si no se encuentra en Usuarios, buscar en Veterinarios
	var veterinario mo.Veterinarios
	if err := setup.DB.Model(&mo.Veterinarios{}).Where("email = ?", email).First(&veterinario).Error; err == nil {
		// Usuario encontrado en la tabla Veterinarios
		if err := updatePasswordInVeterinarios(email, hashedPassword); err != nil {
			return fmt.Errorf("Error al actualizar la contraseña en Veterinarios: %v", err)
		}
		// Éxito al actualizar en Veterinarios
		return nil
	}

	// Si no se encuentra en Veterinarios, buscar en Veterinarias
	var veterinaria mo.Veterinarias
	if err := setup.DB.Model(&mo.Veterinarias{}).Where("email = ?", email).First(&veterinaria).Error; err == nil {
		// Usuario encontrado en la tabla Veterinarias
		if err := updatePasswordInVeterinarias(email, hashedPassword); err != nil {
			return fmt.Errorf("Error al actualizar la contraseña en Veterinarias: %v", err)
		}
		// Éxito al actualizar en Veterinarias
		return nil
	}

	// Si no se encuentra en ninguna de las tablas, devolver un error
	return fmt.Errorf("Usuario no encontrado en ninguna de las tablas")
}

func UpdatePasswordinProfile(c *gin.Context) {
	var input struct {
		Email           string `json:"email" binding:"required"`
		CurrentPassword string `json:"currentPassword" binding:"required"`
		NewPassword     string `json:"newPassword" binding:"required"`
	}

	// Leer el cuerpo de la solicitud
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Encriptar la nueva contraseña
	hashedNewPassword, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Error al encriptar la nueva contraseña:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		return
	}

	// Convertir el hashedNewPassword []byte a un string
	hashedNewPasswordStr := string(hashedNewPassword)

	// Llamar a getAndValidatePassword para validar la contraseña actual y actualizarla
	if err := getAndValidatePassword(input.Email, input.CurrentPassword, hashedNewPasswordStr); err != nil {
		// Si ocurre un error (como contraseña incorrecta o usuario no encontrado)
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// Si la contraseña se actualizó correctamente, enviar un correo de confirmación
	em.EnviarCorreoConfirmacionPassword(input.Email)
	c.JSON(http.StatusOK, gin.H{"message": "Contraseña actualizada correctamente"})
}

// Función para buscar el usuario en las tablas, validar la contraseña y actualizarla
func getAndValidatePassword(email, currentPassword, newHashedPassword string) error {
	var usuario mo.Usuario
	var veterinario mo.Veterinarios
	var veterinaria mo.Veterinarias

	// Buscar en la tabla mo.Usuario
	if err := setup.DB.Model(&mo.Usuario{}).Where("email = ?", email).First(&usuario).Error; err == nil {
		// Validar la contraseña en Usuarios
		if err := validatePassword(usuario.Password, currentPassword); err != nil {
			return fmt.Errorf("La contraseña actual es incorrecta en Usuarios")
		}
		// Actualizar la contraseña en Usuarios
		if err := updatePasswordInUsuarios(email, newHashedPassword); err != nil {
			return err
		}
		return nil
	}

	// Si no se encuentra en mo.Usuario, buscar en mo.Veterinarios
	if err := setup.DB.Model(&mo.Veterinarios{}).Where("email = ?", email).First(&veterinario).Error; err == nil {
		// Validar la contraseña en Veterinarios
		if err := validatePassword(veterinario.Password, currentPassword); err != nil {
			return fmt.Errorf("La contraseña actual es incorrecta en Veterinarios")
		}
		// Actualizar la contraseña en Veterinarios
		if err := updatePasswordInVeterinarios(email, newHashedPassword); err != nil {
			return err
		}
		return nil
	}

	// Si no se encuentra en mo.Veterinarios, buscar en mo.Veterinarias
	if err := setup.DB.Model(&mo.Veterinarias{}).Where("email = ?", email).First(&veterinaria).Error; err == nil {
		// Validar la contraseña en Veterinarias
		if err := validatePassword(veterinaria.Password, currentPassword); err != nil {
			return fmt.Errorf("La contraseña actual es incorrecta en Veterinarias")
		}
		// Actualizar la contraseña en Veterinarias
		if err := updatePasswordInVeterinarias(email, newHashedPassword); err != nil {
			return err
		}
		return nil
	}

	// Si no se encuentra en ninguna tabla
	return fmt.Errorf("Usuario no encontrado en ninguna de las tablas")
}

// Función para actualizar la contraseña en la tabla Veterinarios
func updatePasswordInVeterinarios(email, newHashedPassword string) error {
	if err := setup.DB.Model(&mo.Veterinarios{}).
		Where("email = ?", email).
		Update("Password", newHashedPassword).Error; err != nil {
		return fmt.Errorf("Error al actualizar la contraseña en Veterinarios: %v", err)
	}
	return nil
}

// Función para actualizar la contraseña en la tabla Usuarios
func updatePasswordInUsuarios(email, newHashedPassword string) error {
	if err := setup.DB.Model(&mo.Usuario{}).
		Where("email = ?", email).
		Update("Password", newHashedPassword).Error; err != nil {
		return fmt.Errorf("Error al actualizar la contraseña en Usuarios: %v", err)
	}
	return nil
}

// Función para actualizar la contraseña en la tabla Veterinarias
func updatePasswordInVeterinarias(email, newHashedPassword string) error {
	if err := setup.DB.Model(&mo.Veterinarias{}).
		Where("email = ?", email).
		Update("Password", newHashedPassword).Error; err != nil {
		return fmt.Errorf("Error al actualizar la contraseña en Veterinarias: %v", err)
	}
	return nil
}
