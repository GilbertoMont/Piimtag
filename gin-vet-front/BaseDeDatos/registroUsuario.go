package basededatos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HandleRegister(c *gin.Context) {
	fmt.Println("handleRegister called")
	nombre := c.PostForm("nombre")
	direccion := c.PostForm("direccion")
	municipio := c.PostForm("municipio")
	estado := c.PostForm("estado")
	telefono := c.PostForm("telefono")
	email := c.PostForm("email")
	password := c.PostForm("password")

	// Validación simple (deberías mejorarla)
	if nombre == "" || direccion == "" || telefono == "" || email == "" || password == "" {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Todos los campos son requeridos",
		})
		return
	}

	// Imprimir los campos en la consola antes de enviar
	fmt.Println("Datos a enviar:")
	fmt.Printf("Nombre: %s\n", nombre)
	fmt.Printf("Dirección: %s\n", direccion)
	fmt.Printf("Municipio: %s\n", municipio)
	fmt.Printf("Estado: %s\n", estado)
	fmt.Printf("Teléfono: %s\n", telefono)
	fmt.Printf("Email: %s\n", email)
	fmt.Printf("Password: %s\n", password)

	// Crear el cuerpo de la solicitud en JSON
	userData := map[string]string{
		"Nombre":    nombre,
		"Direccion": direccion,
		"Municipio": municipio,
		"Estado":    estado,
		"Telefono":  telefono,
		"Email":     email,
		"Password":  password,
	}

	jsonData, err := json.Marshal(userData)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"error": "Error al procesar la solicitud",
		})
		return
	}

	// Hacer la solicitud POST
	resp, err := http.Post("http://127.0.0.1:8080/usuarios", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"error": "Error al registrar el usuario",
		})
		return
	}
	defer resp.Body.Close()

	// Leer la respuesta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"error": "Error al leer la respuesta del servidor",
		})
		return
	}

	// Imprimir la respuesta en consola
	fmt.Println("Respuesta del servidor:", string(body))

	if resp.StatusCode == http.StatusOK {
		// Redirigir a la página de inicio de sesión
		c.Redirect(http.StatusFound, "/login")
		return
	} else {
		// Manejo de error si el registro no fue exitoso
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Registro fallido. Inténtalo de nuevo.",
		})
		return
	}
}

// Registro de superusuario
func HandleSuperUserRegister(c *gin.Context) {
	log.Println("handleSuperUserRegister called")

	var userData map[string]string

	// Usamos BindJSON para recibir los datos del formulario como JSON
	if err := c.BindJSON(&userData); err != nil {
		log.Println("Error al procesar los datos:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Debugging: Verificamos los datos recibidos
	log.Printf("Datos a enviar: Nombre: %s, Dirección: %s, Municipio: %s, Estado: %s, Teléfono: %s, Email: %s",
		userData["Nombre"], userData["Direccion"], userData["Municipio"], userData["Estado"], userData["Telefono"], userData["Email"])

	jsonData, err := json.Marshal(userData)
	if err != nil {
		log.Println("Error al procesar la solicitud:", err)
		c.HTML(http.StatusInternalServerError, "register-superU.html", gin.H{
			"error": "Error al procesar la solicitud",
		})
		return
	}

	resp, err := http.Post("http://127.0.0.1:8080/usuariosSuperUser", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("Error al registrar el superusuario:", err)
		c.HTML(http.StatusInternalServerError, "register-superU.html", gin.H{
			"error": "Error al registrar el superusuario",
		})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		log.Println("Registro de superusuario exitoso, redirigiendo a home")
		c.Redirect(http.StatusFound, "/superusuario-home")
	} else {
		log.Printf("Registro fallido, código de estado: %d", resp.StatusCode)
		c.HTML(http.StatusBadRequest, "register-superU.html", gin.H{
			"error": "Registro fallido. Inténtalo de nuevo.",
		})
	}
}
