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

	requestBody, err := json.Marshal(loginRequest)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creando la solicitud"})
		return
	}

	resp, err := http.Post("https://www.piimtag.com/Login", "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al realizar la solicitud"})
		return
	}
	defer resp.Body.Close()

	var responseBody map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&responseBody); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al decodificar la respuesta"})
		return
	}

	if resp.StatusCode == http.StatusOK {
		if status, ok := responseBody["status"].(bool); ok {
			if !status {
				// Limpiar la sesión si el usuario está deshabilitado
				session.Clear()
				if err := session.Save(); err != nil {
					fmt.Println("Error al guardar la sesión después de limpiar:", err)
				} else {
					fmt.Println("Sesión limpiada y guardada exitosamente.")
				}

				// Redirigir a la página de login usando GET
				c.Redirect(http.StatusFound, "/login?error=El%20usuario%20está%20deshabilitado.")
				return
			}
		} else {
			c.HTML(http.StatusInternalServerError, "login.html", gin.H{"error": "Error en la respuesta del servidor."})
			return
		}

		session.Set("email", loginRequest.Email)
		if nombre, ok := responseBody["nombre"].(string); ok {
			session.Set("nombre", nombre)
		}
		if userType, ok := responseBody["tipo"].(string); ok {
			session.Set("user_type", userType)
		}

		if err := session.Save(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar la sesión"})
			return
		}

		switch session.Get("user_type").(string) {
		case "SuperUsuario":
			c.Redirect(http.StatusFound, "/superusuario-home")
		case "Cliente", "Veterinario":
			c.Redirect(http.StatusFound, "/home")
		default:
			c.Redirect(http.StatusFound, "/home")
		}
	} else {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{"error": "Credenciales inválidas"})
	}
}
