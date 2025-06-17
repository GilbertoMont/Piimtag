package mascotas

import (
	"fmt"
	"net/http"
	"time"

	bd "Vet-Unificado/gin-vet-front/BaseDeDatos"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// HandlePetDetails maneja la solicitud para obtener y mostrar los detalles de una mascota.
func HandlePetDetails(c *gin.Context) {
	token := c.Query("token")

	session := sessions.Default(c)
	userEmail := session.Get("email")
	name := session.Get("nombre")
	municipio := session.Get("municipio")
	estado := session.Get("estado")
	lastActivity := session.Get("last_activity")

	fmt.Printf("SESSION VALUES -> Email: %v | Nombre: %v | Municipio: %v | Estado: %v | LastActivity: %v\n",
		userEmail, name, municipio, estado, lastActivity)
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	// Validar el token
	if token == "" {
		c.HTML(http.StatusBadRequest, "404.html", gin.H{
			"error": "Token no proporcionado",
		})
		return
	}

	// Intentar obtener la información de la mascota
	pet, url, email, err := bd.FetchPetInfo(token)
	if err != nil {
		// Loguear el error para diagnóstico
		// Utiliza un paquete de logging aquí si es posible
		c.HTML(http.StatusInternalServerError, "404.html", gin.H{
			"error": "No se pudo obtener la información de la mascota: " + err.Error(),
		})
		return
	}

	// Renderizar la página de detalles de la mascota
	c.HTML(http.StatusOK, "petDetails.html", gin.H{
		"username":  name,
		"mascota":   pet,
		"url":       url,
		"email":     email,
		"municipio": municipio,
		"estado":    estado,
	})
}

func HandleVetPetDetails(c *gin.Context) {
	token := c.Query("token")

	session := sessions.Default(c)
	name := session.Get("nombre")
	email := session.Get("email")
	UIDVets := session.Get("UIDVets")
	UserType := session.Get("user_type")
	municipio := session.Get("municipio")
	estado := session.Get("estado")
	lastActivity := session.Get("last_activity")

	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	// Validar el token
	if token == "" {
		c.HTML(http.StatusBadRequest, "404.html", gin.H{
			"error": "Token no proporcionado",
		})
		return
	}

	// Intentar obtener la información de la mascota
	pet, url, emaild, err := bd.FetchPetInfo(token)
	if err != nil {
		// Loguear el error para diagnóstico
		// Utiliza un paquete de logging aquí si es posible
		c.HTML(http.StatusInternalServerError, "404.html", gin.H{
			"error": "No se pudo obtener la información de la mascota: " + err.Error(),
		})
		return
	}

	// Renderizar la página de detalles de la mascota
	c.HTML(http.StatusOK, "vetPetDetails.html", gin.H{
		"nombre_usuario": name,
		"mascota":        pet,
		"url":            url,
		"emaild":         emaild,
		"email":          email,
		"UIDVets":        UIDVets,
		"user_type":      UserType,
		"municipio":      municipio,
		"estado":         estado,
	})
}
