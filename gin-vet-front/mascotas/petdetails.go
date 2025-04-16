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
	name := session.Get("nombre")
	email := session.Get("email")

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
	c.HTML(http.StatusOK, "pet-details.html", gin.H{
		"nombre_usuario": name,
		"mascota":        pet,
		"url":            url,
		"email":          email,
	})
}

func HandleVetPetDetails(c *gin.Context) {
	token := c.Query("token")

	session := sessions.Default(c)
	name := session.Get("nombre")
	email := session.Get("email")
	UIDVets := session.Get("UIDVets")
	UserType := session.Get("user_type")
	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		// Verificar si ha pasado más de 4 horas (14400 segundos) desde la última actividad
		if time.Now().Sub(lastActivity.(time.Time)) > 4*time.Hour {
			session.Clear()                        // Limpiar la sesión
			session.Save()                         // Guardar los cambios
			c.Redirect(http.StatusFound, "/login") // Redirigir a la página de login
			fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
			return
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
	c.HTML(http.StatusOK, "vet-pet-details.html", gin.H{
		"nombre_usuario": name,
		"mascota":        pet,
		"url":            url,
		"emaild":         emaild,
		"email":          email,
		"UIDVets":        UIDVets,
		"user_type":      UserType,
	})
}
