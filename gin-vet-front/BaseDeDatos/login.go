package basededatos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	models "Vet-Unificado/gin-vet-front/Models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func PerformLogin(c *gin.Context) {
	var loginRequest models.LoginRequest
	if err := c.ShouldBind(&loginRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	session := sessions.Default(c)

	fmt.Println("Solicitud de inicio de sesión:", loginRequest)

	// Crear el cuerpo de la solicitud JSON
	requestBody, err := json.Marshal(loginRequest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creando la solicitud"})
		return
	}

	// Enviar la solicitud al backend
	resp, err := http.Post("http://127.0.0.1:8080/Login", "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al realizar la solicitud"})
		return
	}
	defer resp.Body.Close()

	// Decodificar la respuesta
	var responseBody map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&responseBody); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al decodificar la respuesta"})
		return
	}

	fmt.Println("Respuesta del servidor:", responseBody)

	// Verificar la respuesta del backend
	if resp.StatusCode == http.StatusOK {
		// Verificar si el "status" es igual a 1 (activo)
		if status, ok := responseBody["status"].(float64); ok {
			if status != 1 {
				// Limpiar la sesión si el usuario está deshabilitado
				session.Clear()
				if err := session.Save(); err != nil {
					fmt.Println("Error al guardar la sesión después de limpiar:", err)
				} else {
					fmt.Println("Sesión limpiada y guardada exitosamente.")
				}

				// Redirigir a la página de login con mensaje de cuenta inactiva
				c.Redirect(http.StatusFound, "/login?error=La%20cuenta%20está%20inactiva.")
				return
			}
		} else {
			// Si no se recibe un status válido, hay un error con la respuesta del servidor
			c.HTML(http.StatusInternalServerError, "login.html", gin.H{"error": "Error en la respuesta del servidor."})
			return
		}

		// Guardar la información del usuario en la sesión
		session.Set("email", loginRequest.Email)
		if nombre, ok := responseBody["nombre"].(string); ok {
			session.Set("nombre", nombre)
		}
		if userType, ok := responseBody["tipo"].(string); ok {
			session.Set("user_type", userType)
		}
		if UIDVets, ok := responseBody["UIDVets"].(string); ok {
			session.Set("UIDVets", UIDVets)
		}

		// Guardar la sesión después de actualizarla
		if err := session.Save(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar la sesión"})
			return
		}

		// Redirigir al usuario según su tipo
		switch session.Get("user_type").(string) {
		case "SuperUsuario":
			c.Redirect(http.StatusFound, "/superusuario-home")
		case "Veterinario", "Veterinaria":
			c.Redirect(http.StatusFound, "/Vet-home")
		default:
			c.Redirect(http.StatusFound, "/home")
		}
	} else {
		// Si la respuesta no es 200 OK, tratar el caso de error
		if message, ok := responseBody["error"].(string); ok {
			// Usar un switch para manejar los mensajes de error
			switch message {
			case "La cuenta está inactiva":
				c.HTML(http.StatusUnauthorized, "login.html", gin.H{"error": "La cuenta está inactiva"})
			case "La cuenta está Inhabilitada":
				c.HTML(http.StatusUnauthorized, "login.html", gin.H{"error": "La cuenta está inhabilitada"})
			default:
				// Si no es ninguno de los mensajes específicos, mostrar "Credenciales inválidas"
				c.HTML(http.StatusUnauthorized, "login.html", gin.H{"error": "Credenciales inválidas"})
			}
		} else {
			// Si no se encuentra un mensaje en la respuesta, también mostrar "Credenciales inválidas"
			c.HTML(http.StatusUnauthorized, "login.html", gin.H{"error": "Credenciales inválidas"})
		}
	}
}
