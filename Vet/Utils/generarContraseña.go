package utils

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"time"

	Models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"

	"github.com/gin-gonic/gin"
	"golang.org/x/exp/rand"
)

func GenerarContraseña(longitud int) string {
	const caracteres = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	rand.Seed(uint64(time.Now().UnixNano())) // Convertir int64 a uint64
	b := make([]byte, longitud)
	for i := range b {
		b[i] = caracteres[rand.Intn(len(caracteres))]
	}
	return string(b)
}

// Función para generar un token único de 128 caracteres
func GenerarToken128() (string, time.Time, error) {
	b := make([]byte, 96) // 96 bytes = 768 bits -> 128 caracteres en base64
	_, err := rand.Read(b)
	if err != nil {
		return "", time.Time{}, err
	}

	// Generamos el token
	token := base64.URLEncoding.EncodeToString(b)

	// Establecemos la expiración como 1 día desde ahora
	expiracion := time.Now().Add(24 * time.Hour)

	return token, expiracion, nil
}

func GenerateUniqueLink(c *gin.Context) {
	var input struct {
		Email *string `json:"email" binding:"required"`
	}

	// Leer el cuerpo de la solicitud
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Verificar si el usuario existe en alguna de las tres tablas
	var usuario Models.Usuario
	var veterinario Models.Veterinarios
	var veterinaria Models.Veterinarias

	// Buscar en la tabla Usuarios
	if err := setup.DB.Where("email = ?", input.Email).First(&usuario).Error; err == nil {
		// Si lo encuentra en la tabla Usuarios, usamos esa cuenta
		// Generar token y guardarlo
		token := generateToken()
		expiration := time.Now().Add(24 * time.Hour)

		// Almacenar el token en la base de datos
		newToken := Models.Token{
			Email:     input.Email,
			Token:     token,
			ExpiresAt: expiration,
			Used:      false,
		}

		if err := setup.DB.Create(&newToken).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el enlace único"})
			return
		}

		// Enviar enlace único al usuario
		link := fmt.Sprintf("https://piimtag.com/activate/%s", token)
		c.JSON(http.StatusOK, gin.H{"message": "Enlace único creado", "link": link})
		return
	}

	// Buscar en la tabla Veterinarios
	if err := setup.DB.Where("email = ?", input.Email).First(&veterinario).Error; err == nil {
		// Si lo encuentra en la tabla Veterinarios
		// Generar token y guardarlo
		token := generateToken()
		expiration := time.Now().Add(24 * time.Hour)

		// Almacenar el token en la base de datos
		newToken := Models.Token{
			Email:     input.Email,
			Token:     token,
			ExpiresAt: expiration,
			Used:      false,
		}

		if err := setup.DB.Create(&newToken).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el enlace único"})
			return
		}

		// Enviar enlace único al veterinario
		link := fmt.Sprintf("https://piimtag.com/activate/%s", token)
		c.JSON(http.StatusOK, gin.H{"message": "Enlace único creado", "link": link})
		return
	}

	// Buscar en la tabla Veterinarias
	if err := setup.DB.Where("email = ?", input.Email).First(&veterinaria).Error; err == nil {
		// Si lo encuentra en la tabla Veterinarias
		// Generar token y guardarlo
		token := generateToken()
		expiration := time.Now().Add(24 * time.Hour)

		// Almacenar el token en la base de datos
		newToken := Models.Token{
			Email:     input.Email,
			Token:     token,
			ExpiresAt: expiration,
			Used:      false,
		}

		if err := setup.DB.Create(&newToken).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el enlace único"})
			return
		}

		// Enviar enlace único a la veterinaria
		link := fmt.Sprintf("https://piimtag.com/activate/%s", token)
		c.JSON(http.StatusOK, gin.H{"message": "Enlace único creado", "link": link})
		return
	}

	// Si no se encuentra el usuario en ninguna tabla
	c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
}

// Función para generar un token único
func generateToken() string {
	// Usar el paquete crypto/rand para generar un token seguro
	token := make([]byte, 32)
	_, err := rand.Read(token)
	if err != nil {
		panic("Error al generar el token")
	}

	// Generar un hash del token
	hash := sha256.New()
	hash.Write(token)
	return hex.EncodeToString(hash.Sum(nil))
}

func ActivateAccount(c *gin.Context) {
	token := c.Param("token")

	// Buscar el token en la base de datos
	var storedToken Models.Token
	if err := setup.DB.Where("token = ?", token).First(&storedToken).Error; err != nil {
		c.Redirect(http.StatusNotFound, "/messages?error=Token%20no%20encontrado")
		return
	}

	// Verificar si el token ya ha sido utilizado o si ha expirado
	if storedToken.Used {
		// Redirigir a /messages con el mensaje de error
		c.Redirect(http.StatusFound, "/messages?error=Este%20token%20ya%20ha%20sido%20usado")
		return
	}

	// Verificar si el token ha expirado
	if time.Now().After(storedToken.ExpiresAt) {
		// Redirigir a /messages con el mensaje de error
		c.Redirect(http.StatusFound, "/messages?error=El%20token%20ha%20expirado")
		return
	}

	// Búsqueda secuencial en las tres tablas (Usuarios, Veterinarios, Veterinarias)
	var usuario Models.Usuario
	var veterinario Models.Veterinarios
	var veterinaria Models.Veterinarias

	// Buscar en la tabla `Usuarios`
	if err := setup.DB.Where("email = ?", storedToken.Email).First(&usuario).Error; err == nil {
		// Si lo encuentra en la tabla Usuarios
		if err := setup.DB.Model(&usuario).Update("Status", 1).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado del usuario"})
			return
		}
		// Marcar el token como utilizado
		if err := setup.DB.Model(&storedToken).Update("Used", true).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al marcar el token como usado"})
			return
		}
		// Redirigir al login con parámetro de éxito
		c.Redirect(http.StatusFound, "/login?activation=success")
		return
	}

	// Si no lo encuentra en la tabla `Usuarios`, buscar en `Veterinarios`
	if err := setup.DB.Where("email = ?", storedToken.Email).First(&veterinario).Error; err == nil {
		// Si lo encuentra en la tabla Veterinarios
		if err := setup.DB.Model(&veterinario).Update("Status", 1).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado del veterinario"})
			return
		}
		// Marcar el token como utilizado
		if err := setup.DB.Model(&storedToken).Update("Used", true).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al marcar el token como usado"})
			return
		}
		// Redirigir al login con parámetro de éxito
		c.Redirect(http.StatusFound, "/login?activation=success")
		return
	}

	// Si no lo encuentra en la tabla `Veterinarios`, buscar en `Veterinarias`
	if err := setup.DB.Where("email = ?", storedToken.Email).First(&veterinaria).Error; err == nil {
		// Si lo encuentra en la tabla Veterinarias
		if err := setup.DB.Model(&veterinaria).Update("Status", 1).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado de la veterinaria"})
			return
		}
		// Marcar el token como utilizado
		if err := setup.DB.Model(&storedToken).Update("Used", true).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al marcar el token como usado"})
			return
		}
		// Redirigir al login con parámetro de éxito
		c.Redirect(http.StatusFound, "/login?activation=success")
		return
	}

	// Si no se encuentra en ninguna de las tres tablas
	c.JSON(http.StatusNotFound, gin.H{"error": "No se encontró una cuenta asociada con este correo electrónico."})
}

func DesactivateAccount(c *gin.Context) {
	var request Models.BuscarMascotasRequest

	// Intentar hacer el binding de los datos JSON
	if err := c.ShouldBindJSON(&request); err != nil {
		log.Printf("Error al recibir datos: %v", err) // Debugging: Datos inválidos recibidos
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Log de la solicitud recibida
	log.Printf("Solicitud para desactivar cuenta recibida con correo: %s", request.Email)

	// Variables para buscar en las tablas de la base de datos
	var usuario Models.Usuario
	var veterinario Models.Veterinarios
	var veterinaria Models.Veterinarias

	// Buscar en la tabla `Usuarios`
	if err := setup.DB.Where("email = ?", request.Email).First(&usuario).Error; err == nil {
		log.Printf("Usuario encontrado en la tabla Usuarios con correo: %s", request.Email)
		// Si lo encuentra en la tabla Usuarios, actualiza el estado
		if err := setup.DB.Model(&usuario).Update("Status", 2).Error; err != nil {
			log.Printf("Error al actualizar el estado del usuario: %v", err) // Debugging: Error al actualizar estado
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado del usuario"})
			return
		}
		// Responder con mensaje de éxito
		log.Println("Cuenta de usuario desactivada exitosamente.")
		c.JSON(http.StatusOK, gin.H{"message": "Se ha eliminado tu cuenta exitosamente."})
		return
	}

	// Si no lo encuentra en la tabla `Usuarios`, buscar en `Veterinarios`
	if err := setup.DB.Where("email = ?", request.Email).First(&veterinario).Error; err == nil {
		log.Printf("Veterinario encontrado en la tabla Veterinarios con correo: %s", request.Email)
		// Si lo encuentra en la tabla Veterinarios, actualiza el estado
		if err := setup.DB.Model(&veterinario).Update("Status", 2).Error; err != nil {
			log.Printf("Error al actualizar el estado del veterinario: %v", err) // Debugging: Error al actualizar estado
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado del veterinario"})
			return
		}
		// Responder con mensaje de éxito
		log.Println("Cuenta de veterinario desactivada exitosamente.")
		c.JSON(http.StatusOK, gin.H{"message": "Se ha eliminado tu cuenta exitosamente."})
		return
	}

	// Si no lo encuentra en la tabla `Veterinarios`, buscar en `Veterinarias`
	if err := setup.DB.Where("email = ?", request.Email).First(&veterinaria).Error; err == nil {
		log.Printf("Veterinaria encontrada en la tabla Veterinarias con correo: %s", request.Email)
		// Si lo encuentra en la tabla Veterinarias, actualiza el estado
		if err := setup.DB.Model(&veterinaria).Update("Status", 2).Error; err != nil {
			log.Printf("Error al actualizar el estado de la veterinaria: %v", err) // Debugging: Error al actualizar estado
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado de la veterinaria"})
			return
		}
		// Responder con mensaje de éxito
		log.Println("Cuenta de veterinaria desactivada exitosamente.")
		c.JSON(http.StatusOK, gin.H{"message": "Se ha eliminado tu cuenta exitosamente."})
		return
	}

	// Si no se encuentra en ninguna de las tres tablas, registrar y responder error
	log.Printf("No se encontró una cuenta asociada al correo: %s", request.Email)
	c.JSON(http.StatusNotFound, gin.H{"error": "No se encontró una cuenta asociada con este correo electrónico."})
}

func GenerateAccessLink(c *gin.Context) {
	var input struct {
		Email   *string `json:"email" binding:"required"`
		UIDVets *string `json:"uidVets" binding:"required"` // Campo para UIDVets
	}

	// Leer el cuerpo de la solicitud
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Verificar si el usuario existe en la tabla Usuarios
	var usuario Models.Usuario

	if err := setup.DB.Where("email = ?", input.Email).First(&usuario).Error; err == nil {
		// Si lo encuentra en la tabla Usuarios, usamos esa cuenta
		// Generar token y guardarlo
		token := generateToken()
		expiration := time.Now().Add(24 * time.Hour)

		// Almacenar el token en la base de datos
		newToken := Models.Token{
			Email:     input.Email,
			Token:     token,
			ExpiresAt: expiration,
			Used:      false,
		}

		if err := setup.DB.Create(&newToken).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el enlace único"})
			return
		}

		// Crear el enlace único incluyendo el UIDVets como parámetro
		link := fmt.Sprintf("https://piimtag.com/activate/%s?uidVets=%s", token, *input.UIDVets)

		// Devolver el enlace al cliente
		c.JSON(http.StatusOK, gin.H{"message": "Enlace único creado", "link": link})
		return
	}

	// Si no se encuentra el usuario en la tabla Usuarios
	c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
}

func AccesoEnlace(c *gin.Context) {
	token := c.Param("token")     // Obtener el token del enlace
	uidVets := c.Param("uidvets") // Obtener el UIDVets desde el enlace

	// Validar que tanto el token como el UIDVets no estén vacíos
	if token == "" || uidVets == "" {
		log.Println("Token o UIDVets no válidos")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Enlace inválido"})
		return
	}

	// Buscar el token en la base de datos para obtener el Email asociado
	var tokenRecord Models.Token
	if err := setup.DB.Where("token = ?", token).First(&tokenRecord).Error; err != nil {
		// Si no se encuentra el token o ocurre otro error, retornamos un error genérico
		log.Println("Error al buscar el token:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Token no válido o error al verificar"})
		return
	}

	// Verificar que el token no haya expirado
	if time.Now().After(tokenRecord.ExpiresAt) {
		log.Println("El token ha expirado")
		c.JSON(http.StatusBadRequest, gin.H{"error": "El enlace ha expirado"})
		return
	}

	// Ahora buscar en la tabla Accesos utilizando el Email y el UIDVets
	var acceso Models.Accesos
	if err := setup.DB.Where("Cliente = ? AND UIDVets = ?", tokenRecord.Email, uidVets).First(&acceso).Error; err != nil {
		// Si no se encuentra el acceso o ocurre otro error, retornamos un error genérico
		log.Println("Error al buscar el acceso:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Acceso no encontrado o error al verificar"})
		return
	}

	// Actualizar el estado de autorización en la tabla Accesos (usamos Update en lugar de Save)
	if err := setup.DB.Model(&acceso).Update("Autorizacion", true).Error; err != nil {
		log.Println("Error al autorizar el acceso:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al autorizar el acceso"})
		return
	}

	// Marcar el token como usado (used = true) usando Update
	if err := setup.DB.Model(&tokenRecord).Update("Used", true).Error; err != nil {
		log.Println("Error al actualizar el estado del token:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado del token"})
		return
	}

	// Redirigir al usuario con un mensaje de éxito
	c.Redirect(http.StatusSeeOther, "/messages?message=¡Acceso autorizado con éxito! Puedes iniciar sesión ahora.")
}

// VerificarToken verifica la existencia, expiración y estado de uso del token.
func VerificarToken(c *gin.Context) {
	// Obtener el token desde los parámetros de la URL o desde la solicitud
	id := c.Param("id") // Si el token se pasa en la URL como parámetro

	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Token no proporcionado."})
		return
	}

	// Buscar el token en la base de datos usando GORM
	var tokenRecord Models.Token
	if err := setup.DB.Where("ID = ?", id).First(&tokenRecord).Error; err != nil {
		// Si no se encuentra el token o ocurre otro error, retornamos un error genérico
		log.Println("Error al buscar el token:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Token no válido o error al verificar"})
		return
	}

	// Verificar si el token ha expirado
	if tokenRecord.ExpiresAt.Before(time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El token ha expirado."})
		return
	}

	// Verificar si el token ya ha sido usado
	if tokenRecord.Used {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El token ya ha sido utilizado."})
		return
	}

	if err := setup.DB.Model(&tokenRecord).Update("Used", true).Error; err != nil {
		log.Println("Error al actualizar el estado del token:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el estado del token"})
		return
	}

	// Si todas las condiciones son satisfactorias, devolver respuesta positiva
	c.JSON(http.StatusOK, gin.H{"message": "Token válido y activo."})
}
