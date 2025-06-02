package basededatos

import (
	"fmt"
	"net/http"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Función para validar la contraseña con bcrypt
func validatePassword(hashedPassword, plainPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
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
	var Veterinario models.Veterinarios
	var Veterinaria models.Veterinarias

	// Primero buscar en la tabla Usuarios
	if err := setup.DB.Where("email = ?", req.Email).First(&usuario).Error; err != nil {
		if err.Error() == "record not found" {
			fmt.Println("Usuario no encontrado en la tabla Usuarios:", req.Email)
		} else {
			fmt.Println("Error en la consulta de usuarios:", err)
		}

		// Si no lo encuentra en la tabla Usuarios, buscar en Veterinarios
		if err := setup.DB.Where("email = ?", req.Email).First(&Veterinario).Error; err != nil {
			if err.Error() == "record not found" {
				fmt.Println("Veterinario no encontrado en la tabla Veterinarios:", req.Email)
			} else {
				fmt.Println("Error en la consulta de veterinarios:", err)
			}

			// Si no lo encuentra en Veterinarios, buscar en Veterinarias
			if err := setup.DB.Where("email = ?", req.Email).First(&Veterinaria).Error; err != nil {
				if err.Error() == "record not found" {
					fmt.Println("Veterinaria no encontrada en la tabla Veterinarias:", req.Email)
				} else {
					fmt.Println("Error en la consulta de veterinarias:", err)
				}

				// Si no se encuentra en ninguna tabla
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Credenciales inválidas"})
				return
			} else {
				// Si lo encuentra en Veterinarias
				// Verificar que la cuenta esté activa (Status = 1)
				if Veterinaria.Status == 0 {
					fmt.Println("Cuenta de veterinaria inactiva:", req.Email)
					c.JSON(http.StatusUnauthorized, gin.H{"error": "La cuenta está inactiva"})
					return
				}

				if Veterinaria.Status == 2 {
					fmt.Println("Cuenta de veterinaria Ibhabilitada:", req.Email)
					c.JSON(http.StatusUnauthorized, gin.H{"error": "La cuenta está Inhabilitada"})
					return
				}

				// Comparar la contraseña en texto claro recibida con la almacenada (encriptada)
				if err := validatePassword(Veterinaria.Password, req.Password); err != nil {
					fmt.Println("Contraseña inválida para la veterinaria:", req.Email)
					c.JSON(http.StatusUnauthorized, gin.H{"error": "Contraseña inválida"})
					return
				}

				// Inicio de sesión exitoso para veterinaria
				fmt.Println("Inicio de sesión exitoso para la veterinaria:", Veterinaria.Email)

				// Responder con los datos de Veterinaria
				c.JSON(http.StatusOK, gin.H{
					"tipo":      "Veterinaria",      // Tipo de usuario
					"status":    Veterinaria.Status, // Puedes poner un campo de status si es necesario
					"nombre":    Veterinaria.Nombre,
					"UIDVets":   Veterinaria.UIDVets, // Agregar UIDVets
					"municipio": Veterinaria.Municipio,
					"estado":    Veterinaria.Estado,
				})
				return
			}
		} else {
			// Si lo encuentra en Veterinarios
			// Verificar que la cuenta esté activa (Status = 1)
			if Veterinario.Status == 0 {
				fmt.Println("Cuenta de veterinario inactiva:", req.Email)
				c.JSON(http.StatusUnauthorized, gin.H{"error": "La cuenta está inactiva"})
				return
			}

			if Veterinario.Status == 2 {
				fmt.Println("Cuenta de veterinario Inhabilitada:", req.Email)
				c.JSON(http.StatusUnauthorized, gin.H{"error": "La cuenta está Inhabilitada"})
				return
			}

			// Comparar la contraseña en texto claro recibida con la almacenada (encriptada)
			if err := validatePassword(Veterinario.Password, req.Password); err != nil {
				// Imprimir las contraseñas solo con fines de depuración
				fmt.Println("Contraseña almacenada del veterinario:", Veterinario.Password)
				fmt.Println("Contraseña ingresada en la solicitud:", req.Password)

				// Respondemos con error por la contraseña incorrecta
				fmt.Println("Contraseña inválida para el veterinario:", req.Email)
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Contraseña inválida"})
				return
			}

			// Inicio de sesión exitoso para veterinario
			fmt.Println("Inicio de sesión exitoso para el veterinario:", Veterinario.Email)

			// Responder con los datos del veterinario
			c.JSON(http.StatusOK, gin.H{
				"tipo":      "Veterinario", // Tipo de usuario
				"status":    Veterinario.Status,
				"nombre":    Veterinario.Nombre,
				"UIDVets":   Veterinario.UIDVets, // Agregar UIDVets
				"municipio": Veterinario.Municipio,
				"estado":    Veterinario.Estado,
			})
			return
		}
	} else {
		// Si lo encuentra en Usuarios
		// Verificar que la cuenta esté activa (Status = 1)
		if usuario.Status == 0 {
			fmt.Println("Cuenta de usuario inactiva:", req.Email)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "La cuenta está inactiva"})
			return
		}

		if usuario.Status == 2 {
			fmt.Println("Cuenta de usuario Inhabilitada:", req.Email)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "La cuenta está Inhabilitada"})
			return
		}

		// Comparar la contraseña en texto claro recibida con la almacenada (encriptada)
		if err := validatePassword(usuario.Password, req.Password); err != nil {
			fmt.Println("Contraseña inválida para el usuario:", req.Email)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Contraseña inválida"})
			return
		}

		// Inicio de sesión exitoso para usuario
		fmt.Println("Inicio de sesión exitoso para el usuario:", usuario.Email)

		// Responder con los datos del usuario
		c.JSON(http.StatusOK, gin.H{
			"tipo":      usuario.UserType, // Tipo de usuario (Veterinario o SuperUsuario)
			"status":    usuario.Status,
			"nombre":    usuario.Nombre,
			"municipio": usuario.Municipio,
			"estado":    usuario.Estado,
		})
	}
}
