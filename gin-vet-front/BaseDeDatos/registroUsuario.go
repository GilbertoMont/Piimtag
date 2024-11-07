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
	fmt.Printf("Teléfono: %s\n", telefono)
	fmt.Printf("Email: %s\n", email)
	fmt.Printf("Password: %s\n", password)

	// Crear el cuerpo de la solicitud en JSON
	userData := map[string]string{
		"Nombre":    nombre,
		"Direccion": direccion,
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
	resp, err := http.Post("https://www.piimtag.com/usuarios", "application/json", bytes.NewBuffer(jsonData))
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
	nombre := c.PostForm("nombre")
	direccion := c.PostForm("direccion")
	telefono := c.PostForm("telefono")
	email := c.PostForm("email")
	password := c.PostForm("password")
	tipoUsuario := c.PostForm("userType")

	// Validación simple
	if nombre == "" || direccion == "" || telefono == "" || email == "" || password == "" || tipoUsuario == "" {
		log.Println("Error: Todos los campos son requeridos")
		c.HTML(http.StatusBadRequest, "register-superU.html", gin.H{
			"error": "Todos los campos son requeridos",
		})
		return
	}

	log.Printf("Datos a enviar: Nombre: %s, Dirección: %s, Teléfono: %s, Email: %s, TipoUsuario: %s\n", nombre, direccion, telefono, email, tipoUsuario)

	userData := map[string]string{
		"Nombre":      nombre,
		"Direccion":   direccion,
		"Telefono":    telefono,
		"Email":       email,
		"Password":    password,
		"TipoUsuario": tipoUsuario,
	}

	jsonData, err := json.Marshal(userData)
	if err != nil {
		log.Println("Error al procesar la solicitud:", err)
		c.HTML(http.StatusInternalServerError, "register-superU.html", gin.H{
			"error": "Error al procesar la solicitud",
		})
		return
	}

	resp, err := http.Post("https://www.piimtag.com/usuariosSuperUser", "application/json", bytes.NewBuffer(jsonData))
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
