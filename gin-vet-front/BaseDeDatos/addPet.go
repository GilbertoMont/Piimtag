package basededatos

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AddPet struct {
	UID               string
	NombreM           string
	Nombre            string
	Email             string
	Especie           string
	Raza              string
	Sexo              string
	Talla             string
	Pedigree          string
	RasgosEspecificos string
	FechaNacimiento   string
	Vacunacion        string
	Caracteristicas   string
	Recomendaciones   string
	CondicionMedica   string
	Files             []*multipart.FileHeader // Agregado para recibir múltiples archivos
}

func HandleAddPet(c *gin.Context) {
	// Captura los campos del formulario en una estructura
	pet := AddPet{
		UID:               c.PostForm("UID"),
		NombreM:           c.PostForm("NombreM"),
		Nombre:            c.PostForm("Nombre"),
		Email:             c.PostForm("Email"),
		Especie:           c.PostForm("Especie"),
		Raza:              c.PostForm("Raza"),
		Sexo:              c.PostForm("Sexo"),
		Talla:             c.PostForm("Talla"),
		Pedigree:          c.PostForm("Pedigree"),
		RasgosEspecificos: c.PostForm("RasgosEspecificos"),
		FechaNacimiento:   c.PostForm("FechaNacimiento"),
		Vacunacion:        c.PostForm("Vacunacion"),
		Caracteristicas:   c.PostForm("Caracteristicas"),
		Recomendaciones:   c.PostForm("Recomendaciones"),
		CondicionMedica:   c.PostForm("CondicionMedica"),
	}

	// Log de los campos capturados
	log.Printf("Datos del formulario: %+v", pet)

	// Validación de campos requeridos
	if err := validatePetFields(pet); err != nil {
		log.Println("Error de validación:", err)
		c.HTML(http.StatusBadRequest, "add_pet.html", gin.H{"error": err.Error()})
		return
	}

	// Crear un buffer para el multipart
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Agregar campos al multipart
	if err := addFieldsToWriter(writer, pet); err != nil {
		log.Println(err)
		c.HTML(http.StatusInternalServerError, "add_pet.html", gin.H{"error": err.Error()})
		return
	}

	// Manejo de archivos
	if err := handleFilesUpload(c, writer); err != nil {
		log.Println(err)
		c.HTML(http.StatusInternalServerError, "add_pet.html", gin.H{"error": err.Error()})
		return
	}

	// Finalizar el writer
	if err := writer.Close(); err != nil {
		log.Printf("Error al cerrar el writer: %v", err)
		c.HTML(http.StatusInternalServerError, "add_pet.html", gin.H{"error": "Error al procesar la solicitud"})
		return
	}

	// Hacer la solicitud POST
	resp, err := http.Post("http://127.0.0.1:8080/mascotas", writer.FormDataContentType(), &buf)
	if err != nil {
		log.Printf("Error al hacer la solicitud POST: %v", err)
		c.HTML(http.StatusInternalServerError, "add_pet.html", gin.H{"error": "Error al agregar la mascota"})
		return
	}
	defer resp.Body.Close()

	// Verificar la respuesta
	if resp.StatusCode != http.StatusOK {
		log.Printf("Error al agregar la mascota: respuesta del servidor %d", resp.StatusCode)
		c.HTML(http.StatusInternalServerError, "add_pet.html", gin.H{"error": "Error al agregar la mascota"})
		return
	}

	// Leer la respuesta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error al leer la respuesta del servidor: %v", err)
		c.HTML(http.StatusInternalServerError, "add_pet.html", gin.H{"error": "Error al leer la respuesta del servidor"})
		return
	}

	// Imprimir la respuesta en consola
	log.Println("Respuesta del servidor:", string(body))

	// Redirigir o mostrar confirmación
	c.Redirect(http.StatusFound, "/pet-list")
}

// Función para validar campos requeridos
func validatePetFields(pet AddPet) error {
	requiredFields := map[string]string{
		"UID":               pet.UID,
		"NombreM":           pet.NombreM,
		"Nombre":            pet.Nombre,
		"Email":             pet.Email,
		"Especie":           pet.Especie,
		"Raza":              pet.Raza,
		"Sexo":              pet.Sexo,
		"Talla":             pet.Talla,
		"RasgosEspecificos": pet.RasgosEspecificos,
		"FechaNacimiento":   pet.FechaNacimiento,
		"Vacunacion":        pet.Vacunacion,
		"Caracteristicas":   pet.Caracteristicas,
		"Recomendaciones":   pet.Recomendaciones,
		"CondicionMedica":   pet.CondicionMedica,
	}
	for fieldName, fieldValue := range requiredFields {
		if fieldValue == "" {
			return fmt.Errorf("%s es requerido", fieldName)
		}
	}
	return nil
}

// Función para agregar campos al writer
func addFieldsToWriter(writer *multipart.Writer, pet AddPet) error {
	fields := map[string]string{
		"UID":               pet.UID,
		"NombreM":           pet.NombreM,
		"Nombre":            pet.Nombre,
		"Email":             pet.Email,
		"Especie":           pet.Especie,
		"Raza":              pet.Raza,
		"Sexo":              pet.Sexo,
		"Talla":             pet.Talla,
		"Pedigree":          pet.Pedigree,
		"RasgosEspecificos": pet.RasgosEspecificos,
		"FechaNacimiento":   pet.FechaNacimiento,
		"Vacunacion":        pet.Vacunacion,
		"Caracteristicas":   pet.Caracteristicas,
		"Recomendaciones":   pet.Recomendaciones,
		"CondicionMedica":   pet.CondicionMedica,
	}

	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return fmt.Errorf("Error al procesar el campo %s: %v", key, err)
		}
	}
	return nil
}

// Función para manejar la carga de múltiples archivos
func handleFilesUpload(c *gin.Context, writer *multipart.Writer) error {
	// Obtiene los archivos del formulario
	files := c.Request.MultipartForm.File["files"]
	log.Printf("Cantidad de archivos recibidos: %d", len(files)) // Debugging: imprimir la cantidad de archivos

	if len(files) == 0 {
		log.Println("No se subieron archivos.")
		return nil // Opcional: retornar nil si no hay archivos obligatorios
	}

	// Validar que no se exceda el límite de archivos
	if len(files) > 5 {
		return fmt.Errorf("se permite un máximo de 5 archivos")
	}

	for _, file := range files {
		fh, err := writer.CreateFormFile("files", file.Filename)
		if err != nil {
			return fmt.Errorf("Error al crear el archivo en el multipart: %v", err)
		}

		src, err := file.Open()
		if err != nil {
			return fmt.Errorf("Error al abrir el archivo: %v", err)
		}
		defer src.Close()

		if _, err := io.Copy(fh, src); err != nil {
			return fmt.Errorf("Error al copiar el archivo: %v", err)
		}
	}

	return nil
}

func HandleAddPetVet(c *gin.Context) {
	// Captura los campos del formulario en una estructura
	pet := AddPet{
		NombreM:           c.PostForm("NombreM"),
		Nombre:            c.PostForm("Nombre"),
		Email:             c.PostForm("Email"),
		Especie:           c.PostForm("Especie"),
		Raza:              c.PostForm("Raza"),
		Sexo:              c.PostForm("Sexo"),
		Talla:             c.PostForm("Talla"),
		Pedigree:          c.PostForm("Pedigree"),
		RasgosEspecificos: c.PostForm("RasgosEspecificos"),
		FechaNacimiento:   c.PostForm("FechaNacimiento"),
		Vacunacion:        c.PostForm("Vacunacion"),
		Caracteristicas:   c.PostForm("Caracteristicas"),
		Recomendaciones:   c.PostForm("Recomendaciones"),
		CondicionMedica:   c.PostForm("CondicionMedica"),
	}

	// Log de los campos capturados
	log.Printf("Datos del formulario: %+v", pet)

	// Validación de campos requeridos
	if err := validatePetVetFields(pet); err != nil {
		log.Println("Error de validación:", err)
		c.HTML(http.StatusBadRequest, "add_pet.html", gin.H{"error": err.Error()})
		return
	}

	// Crear un buffer para el multipart
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Agregar campos al multipart
	if err := addFieldsToWriterVet(writer, pet); err != nil {
		log.Println(err)
		c.HTML(http.StatusInternalServerError, "add_pet.html", gin.H{"error": err.Error()})
		return
	}

	// Manejo de archivos
	if err := handleFilesUpload(c, writer); err != nil {
		log.Println(err)
		c.HTML(http.StatusInternalServerError, "add_pet.html", gin.H{"error": err.Error()})
		return
	}

	// Finalizar el writer
	if err := writer.Close(); err != nil {
		log.Printf("Error al cerrar el writer: %v", err)
		c.HTML(http.StatusInternalServerError, "add_pet.html", gin.H{"error": "Error al procesar la solicitud"})
		return
	}

	// Hacer la solicitud POST
	resp, err := http.Post("http://127.0.0.1:8080/mascotas", writer.FormDataContentType(), &buf)
	if err != nil {
		log.Printf("Error al hacer la solicitud POST: %v", err)
		c.HTML(http.StatusInternalServerError, "add_pet.html", gin.H{"error": "Error al agregar la mascota"})
		return
	}
	defer resp.Body.Close()

	// Verificar la respuesta
	if resp.StatusCode != http.StatusOK {
		log.Printf("Error al agregar la mascota: respuesta del servidor %d", resp.StatusCode)
		c.HTML(http.StatusInternalServerError, "add_pet.html", gin.H{"error": "Error al agregar la mascota"})
		return
	}

	// Leer la respuesta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Error al leer la respuesta del servidor: %v", err)
		c.HTML(http.StatusInternalServerError, "add_pet.html", gin.H{"error": "Error al leer la respuesta del servidor"})
		return
	}

	// Imprimir la respuesta en consola
	log.Println("Respuesta del servidor:", string(body))

	// Redirigir o mostrar confirmación
	c.Redirect(http.StatusFound, "/pet-list")
}

// Función para validar campos requeridos
func validatePetVetFields(pet AddPet) error {
	requiredFields := map[string]string{
		"NombreM":           pet.NombreM,
		"Nombre":            pet.Nombre,
		"Email":             pet.Email,
		"Especie":           pet.Especie,
		"Raza":              pet.Raza,
		"Sexo":              pet.Sexo,
		"Talla":             pet.Talla,
		"RasgosEspecificos": pet.RasgosEspecificos,
		"FechaNacimiento":   pet.FechaNacimiento,
		"Vacunacion":        pet.Vacunacion,
		"Caracteristicas":   pet.Caracteristicas,
		"Recomendaciones":   pet.Recomendaciones,
		"CondicionMedica":   pet.CondicionMedica,
	}
	for fieldName, fieldValue := range requiredFields {
		if fieldValue == "" {
			return fmt.Errorf("%s es requerido", fieldName)
		}
	}
	return nil
}

// Función para agregar campos al writer
func addFieldsToWriterVet(writer *multipart.Writer, pet AddPet) error {
	fields := map[string]string{
		"NombreM":           pet.NombreM,
		"Nombre":            pet.Nombre,
		"Email":             pet.Email,
		"Especie":           pet.Especie,
		"Raza":              pet.Raza,
		"Sexo":              pet.Sexo,
		"Talla":             pet.Talla,
		"Pedigree":          pet.Pedigree,
		"RasgosEspecificos": pet.RasgosEspecificos,
		"FechaNacimiento":   pet.FechaNacimiento,
		"Vacunacion":        pet.Vacunacion,
		"Caracteristicas":   pet.Caracteristicas,
		"Recomendaciones":   pet.Recomendaciones,
		"CondicionMedica":   pet.CondicionMedica,
	}

	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return fmt.Errorf("Error al procesar el campo %s: %v", key, err)
		}
	}
	return nil
}
