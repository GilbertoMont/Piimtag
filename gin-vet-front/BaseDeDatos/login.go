package basededatos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	models "Vet-Unificado/gin-vet-front/Models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func PerformLogin(c *gin.Context) {
	var loginRequest models.LoginRequest
	if err := c.ShouldBind(&loginRequest); err != nil {
		fmt.Println("Error en ShouldBind:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	session := sessions.Default(c)

	fmt.Println("Solicitud de inicio de sesión recibida:", loginRequest)

	// Crear el cuerpo de la solicitud JSON
	requestBody, err := json.Marshal(loginRequest)
	if err != nil {
		fmt.Println("Error al convertir loginRequest a JSON:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creando la solicitud"})
		return
	}

	// Enviar la solicitud al backend
	resp, err := http.Post("https://piimtag.com/Login", "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		fmt.Println("Error al hacer POST al backend:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al realizar la solicitud"})
		return
	}
	defer resp.Body.Close()

	// Decodificar la respuesta
	var responseBody map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&responseBody); err != nil {
		fmt.Println("Error al decodificar respuesta JSON:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al decodificar la respuesta"})
		return
	}

	fmt.Println("Respuesta del servidor backend:", responseBody)

	// Verificar el status
	if resp.StatusCode == http.StatusOK {
		status, ok := responseBody["status"].(float64)
		if !ok {
			fmt.Println("Campo 'status' no es float64 o no existe:", responseBody["status"])
			c.HTML(http.StatusInternalServerError, "signin.html", gin.H{"error": "Error en la respuesta del servidor."})
			return
		}

		fmt.Println("Status del usuario:", status)
		if status != 1 {
			fmt.Println("La cuenta está inactiva. Limpiando sesión...")
			session.Clear()
			if err := session.Save(); err != nil {
				fmt.Println("Error al guardar la sesión después de limpiar:", err)
			} else {
				fmt.Println("Sesión limpiada y guardada exitosamente.")
			}
			c.Redirect(http.StatusFound, "/login?error=La%20cuenta%20está%20inactiva.")
			return
		}

		fmt.Println("Guardando datos en la sesión...")
		session.Set("email", loginRequest.Email)
		session.Set("last_activity", time.Now().Unix()) // timestamp

		if nombre, ok := responseBody["nombre"].(string); ok {
			session.Set("nombre", nombre)
		} else {
			fmt.Println("Campo 'nombre' no válido:", responseBody["nombre"])
		}

		if userType, ok := responseBody["tipo"].(string); ok {
			session.Set("user_type", userType)
		} else {
			fmt.Println("Campo 'tipo' no válido:", responseBody["tipo"])
		}

		if municipio, ok := responseBody["municipio"].(string); ok {
			session.Set("municipio", municipio)
		} else {
			fmt.Println("Campo 'municipio' no válido:", responseBody["municipio"])
		}

		if estado, ok := responseBody["estado"].(string); ok {
			session.Set("estado", estado)
		} else {
			fmt.Println("Campo 'estado' no válido:", responseBody["estado"])
		}

		if UIDVets, ok := responseBody["UIDVets"].(string); ok {
			session.Set("UIDVets", UIDVets)
		} else {
			fmt.Println("Campo 'UIDVets' no válido o no presente:", responseBody["UIDVets"])
		}

		fmt.Println("Intentando guardar la sesión...")
		if err := session.Save(); err != nil {
			fmt.Println("Error al guardar la sesión:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar la sesión"})
			return
		}

		userType := session.Get("user_type")
		fmt.Println("Redirigiendo al usuario con tipo:", userType)

		switch userType {
		case "SuperUsuario":
			c.Redirect(http.StatusFound, "/superusuario-home")
		case "Veterinario", "Veterinaria":
			c.Redirect(http.StatusFound, "/Vet-home")
		default:
			c.Redirect(http.StatusFound, "/home")
		}
	} else {
		fmt.Println("Respuesta con código no 200:", resp.StatusCode)

		if message, ok := responseBody["error"].(string); ok {
			fmt.Println("Mensaje de error recibido:", message)
			switch message {
			case "La cuenta está inactiva":
				c.HTML(http.StatusUnauthorized, "signin.html", gin.H{"error": "La cuenta está inactiva"})
			case "La cuenta está Inhabilitada":
				c.HTML(http.StatusUnauthorized, "signin.html", gin.H{"error": "La cuenta está inhabilitada"})
			default:
				c.HTML(http.StatusUnauthorized, "signin.html", gin.H{"error": "Credenciales inválidas"})
			}
		} else {
			fmt.Println("No se recibió mensaje de error válido.")
			c.HTML(http.StatusUnauthorized, "signin.html", gin.H{"error": "Credenciales inválidas"})
		}
	}
}
