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

	// Comienza la búsqueda y actualización de estado anidada
	if err := updateStatusInTable(&mo.Usuario{}, input.Email, input.Status); err != nil {
		// Si hay un error en la tabla Usuarios
		if err.Error() == "not found" {
			// Si no se encuentra en Usuarios, buscar en Veterinarios
			fmt.Println("Usuario no encontrado en Usuarios. Buscando en Veterinarios...")
			if err := updateStatusInTable(&mo.Veterinarios{}, input.Email, input.Status); err != nil {
				// Si no se encuentra en Veterinarios, buscar en Veterinarias
				fmt.Println("Usuario no encontrado en Veterinarios. Buscando en Veterinarias...")
				if err := updateStatusInTable(&mo.Veterinarias{}, input.Email, input.Status); err != nil {
					// Si no se encuentra en ninguna tabla
					c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado en ninguna de las tablas"})
				} else {
					// Éxito al actualizar en Veterinarias
					fmt.Println("Estado actualizado correctamente en Veterinarias para el email:", input.Email)
					c.JSON(http.StatusOK, gin.H{"message": "Estado actualizado correctamente en Veterinarias"})
				}
			} else {
				// Éxito al actualizar en Veterinarios
				fmt.Println("Estado actualizado correctamente en Veterinarios para el email:", input.Email)
				c.JSON(http.StatusOK, gin.H{"message": "Estado actualizado correctamente en Veterinarios"})
			}
		} else {
			// Error en la tabla Usuarios
			fmt.Println("Error al actualizar el estado en Usuarios para el email:", input.Email)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado en Usuarios"})
		}
	} else {
		// Éxito al actualizar en Usuarios
		fmt.Println("Estado actualizado correctamente en Usuarios para el email:", input.Email)
		c.JSON(http.StatusOK, gin.H{"message": "Estado actualizado correctamente en Usuarios"})
	}
}

// Función para actualizar el estado en la tabla correspondiente
func updateStatusInTable(table interface{}, email string, status bool) error {
	// Imprimir para depuración la estructura que estamos usando
	fmt.Printf("Actualizando estado en la tabla: %T para el email: %s\n", table, email)

	// Intenta actualizar el estado en la tabla
	if err := setup.DB.Model(table).
		Where("email = ?", email).
		Update("Status", status).Error; err != nil {
		// Si no se encuentra el registro, retorna "not found"
		if err.Error() == "record not found" {
			return fmt.Errorf("not found")
		}
		// Si ocurre otro error, se retorna el error
		return err
	}
	// Si la actualización es exitosa, retorna nil (sin error)
	return nil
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

	// Comienza la búsqueda y actualización de la contraseña
	if err := updatePasswordInTable(&mo.Usuario{}, input.Email, hashedPasswordStr); err != nil {
		// Si no se encuentra en Usuarios, buscar en Veterinarios
		if err.Error() == "not found" {
			if err := updatePasswordInTable(&mo.Veterinarios{}, input.Email, hashedPasswordStr); err != nil {
				// Si no se encuentra en Veterinarios, buscar en Veterinarias
				if err := updatePasswordInTable(&mo.Veterinarias{}, input.Email, hashedPasswordStr); err != nil {
					// Si no se encuentra en ninguna tabla
					c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado en ninguna de las tablas"})
				} else {
					// Éxito al actualizar en Veterinarias
					c.JSON(http.StatusOK, gin.H{"message": "Contraseña actualizada correctamente en Veterinarias"})
				}
			} else {
				// Éxito al actualizar en Veterinarios
				c.JSON(http.StatusOK, gin.H{"message": "Contraseña actualizada correctamente en Veterinarios"})
			}
		} else {
			// Error en la tabla Usuarios
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar la contraseña en Usuarios"})
		}
	} else {
		// Éxito al actualizar en Usuarios
		c.JSON(http.StatusOK, gin.H{"message": "Contraseña actualizada correctamente en Usuarios"})
	}
}

// Función para actualizar la contraseña en la tabla correspondiente
func updatePasswordInTable(table interface{}, email string, password string) error {
	// Actualizamos la contraseña en la tabla
	if err := setup.DB.Model(table).
		Where("email = ?", email).
		Update("Password", password).Error; err != nil {
		// Si no se encuentra el registro, retorna "not found"
		if err.Error() == "record not found" {
			return fmt.Errorf("not found")
		}
		// Si ocurre otro error, se retorna el error
		return err
	}
	em.EnviarCorreoConfirmacionPassword(email)
	// Si la actualización es exitosa, retorna nil (sin error)
	return nil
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

	// Verificar la contraseña actual
	currentHashedPassword, err := getHashedPasswordByEmail(input.Email)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	// Comparar la contraseña actual con la almacenada
	err = bcrypt.CompareHashAndPassword([]byte(currentHashedPassword), []byte(input.CurrentPassword))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "La contraseña actual es incorrecta"})
		return
	}

	// Encriptar la nueva contraseña
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Error al encriptar la nueva contraseña:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		return
	}

	// Convertir el hashedPassword []byte a un string
	hashedPasswordStr := string(hashedPassword)

	// Comienza la búsqueda y actualización de la contraseña
	if err := updatePasswordInTable(&mo.Usuario{}, input.Email, hashedPasswordStr); err != nil {
		// Si no se encuentra en Usuarios, buscar en Veterinarios
		if err.Error() == "not found" {
			if err := updatePasswordInTable(&mo.Veterinarios{}, input.Email, hashedPasswordStr); err != nil {
				// Si no se encuentra en Veterinarios, buscar en Veterinarias
				if err := updatePasswordInTable(&mo.Veterinarias{}, input.Email, hashedPasswordStr); err != nil {
					// Si no se encuentra en ninguna tabla
					c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado en ninguna de las tablas"})
				} else {
					// Éxito al actualizar en Veterinarias
					c.JSON(http.StatusOK, gin.H{"message": "Contraseña actualizada correctamente en Veterinarias"})
				}
			} else {
				// Éxito al actualizar en Veterinarios
				c.JSON(http.StatusOK, gin.H{"message": "Contraseña actualizada correctamente en Veterinarios"})
			}
		} else {
			// Error en la tabla Usuarios
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar la contraseña en Usuarios"})
		}
	} else {
		// Éxito al actualizar en Usuarios
		c.JSON(http.StatusOK, gin.H{"message": "Contraseña actualizada correctamente en Usuarios"})
	}
}

// Función para obtener la contraseña encriptada de la base de datos por correo electrónico
func getHashedPasswordByEmail(email string) (string, error) {
	var usuario mo.Usuario
	if err := setup.DB.Model(&mo.Usuario{}).Where("email = ?", email).First(&usuario).Error; err != nil {
		if err.Error() == "record not found" {
			return "", fmt.Errorf("not found")
		}
		return "", err
	}
	return usuario.Password, nil
}
