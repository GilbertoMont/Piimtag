package basededatos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type Pet struct {
	Nombre          string `json:"nombre"`
	UID             string `json:"uid"`
	Especie         string `json:"especie"`
	Raza            string `json:"raza"`
	FechaNacimiento string `json:"fecha_nacimiento"`
	Extraviado      bool   `json:"extraviado"`
	RutaImagen      string `json:"ruta_imagen"`
}

type ViewData struct {
	NombreUsuario string
	Pets          []Pet
}

func ShowPetList(c *gin.Context) {
	fmt.Println("showPetList called")

	// Obtener sesión
	session := sessions.Default(c)
	userEmail := session.Get("email")
	name := session.Get("nombre")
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

	// Verificar si el usuario está autenticado
	if userEmail == nil {
		c.HTML(http.StatusUnauthorized, "pet-list.html", gin.H{
			"error": "Usuario no autenticado, por favor inicia sesión.",
		})
		return
	}

	// Convertir a string
	username, ok := userEmail.(string)
	if !ok {
		c.HTML(http.StatusInternalServerError, "pet-list.html", gin.H{
			"error": "Error al procesar el usuario en la sesión.",
		})
		return
	}

	// Crear el URL del endpoint
	endpoint := "http://127.0.0.1:8080/MascotaPiimtagList"

	// Crear el cuerpo de la solicitud en JSON
	petListParams := map[string]string{
		"email": username,
	}

	jsonData, err := json.Marshal(petListParams)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "pet-list.html", gin.H{
			"error": "Error al procesar los parámetros",
		})
		return
	}

	// Realizar la solicitud POST
	resp, err := http.Post(endpoint, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("Error al realizar la solicitud:", err)
		c.HTML(http.StatusInternalServerError, "pet-list.html", gin.H{
			"error": "Error al comunicarse con el servidor",
		})
		return
	}
	defer resp.Body.Close()

	// Leer el cuerpo de la respuesta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error al leer la respuesta:", err)
		c.HTML(http.StatusInternalServerError, "pet-list.html", gin.H{
			"error": "Error al leer la respuesta del servidor",
		})
		return
	}

	// Imprimir el código de respuesta
	fmt.Println("Código de respuesta:", resp.StatusCode)

	// Deserializar la respuesta JSON
	var pets []Pet
	err = json.Unmarshal(body, &pets)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "pet-list.html", gin.H{
			"error": "Error al deserializar la respuesta",
		})
		return
	}

	// Renderizar la plantilla HTML con los datos de las mascotas
	c.HTML(http.StatusOK, "pet-list.html", gin.H{
		"nombre_usuario": name,
		"pets":           pets,
		"email":          userEmail,
	})
}
