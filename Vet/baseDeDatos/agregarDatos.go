package basededatos

import (
	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	utils "Vet-Unificado/Vet/Utils"
	email "Vet-Unificado/Vet/emailServices"
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func InsertarUsuario(c *gin.Context) {
	var req models.UsuarioAddRequest

	// Vincular los datos JSON al modelo Usuario
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Encriptar la contraseña
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Error al encriptar la contraseña:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		return
	}

	newUsuario := models.Usuario{
		Email:     req.Email,
		Password:  string(hashedPassword),
		Nombre:    req.Nombre,
		Direccion: req.Direccion,
		Telefono:  req.Telefono,
		DeletedAt: gorm.DeletedAt{},
	}

	// Verificar si el email ya existe
	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", newUsuario.Email).First(&usuario).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El email ya está en uso"})
		return
	}

	// Insertar el nuevo usuario en la base de datos
	if err := setup.DB.Create(&newUsuario).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Generar el enlace único para la activación de la cuenta
	token, expiration, err := utils.GenerarToken128()
	if err != nil {
		log.Println("Error al generar el token:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el enlace único"})
		return
	}

	var id = utils.GenerarContraseña(6)

	var existingToken models.Token
	for {
		// Buscar en la base de datos si el token ya existe
		if err := setup.DB.Where("Token = ?", token).First(&existingToken).Error; err == nil {
			// Si el token existe, generar uno nuevo y volver a verificar
			token, expiration, err = utils.GenerarToken128()
			if err != nil {
				log.Println("Error al generar un nuevo token:", err)
				return
			}
		} else {
			// Si no existe, salir del ciclo
			break
		}
	}

	// Almacenar el token en la base de datos
	newToken := models.Token{
		ID:        id,
		Email:     newUsuario.Email,
		Token:     token,
		ExpiresAt: expiration,
		Used:      false,
	}

	if err := setup.DB.Create(&newToken).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el enlace único"})
		return
	}

	// Enviar el correo electrónico con el enlace único
	err = email.EnviarCorreoActivacion(*newUsuario.Email, newUsuario.Nombre, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al enviar el correo de activación"})
		return
	}

	// Responder con el usuario insertado
	c.JSON(http.StatusOK, gin.H{"usuario": newUsuario, "message": "Usuario creado y correo enviado"})
}

func InsertarUsuarioSuperUser(c *gin.Context) {
	var req models.UsuarioAddRequest

	// Vincular los datos JSON al modelo Usuario
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("Error al vincular datos JSON:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Encriptar la contraseña
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Error al encriptar la contraseña:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		return
	}

	// Crear el nuevo usuario con el tipo "SuperUsuario"
	newUsuario := models.Usuario{
		Email:     req.Email,
		Password:  string(hashedPassword),
		Nombre:    req.Nombre,
		Direccion: req.Direccion,
		Telefono:  req.Telefono,
		UserType:  "SuperUsuario", // Tipo de usuario fijo como "SuperUsuario"
		DeletedAt: gorm.DeletedAt{},
	}

	// Verificar si el email ya existe
	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", newUsuario.Email).First(&usuario).Error; err == nil {
		log.Println("Error: El email ya está en uso:", newUsuario.Email)
		c.JSON(http.StatusBadRequest, gin.H{"error": "El email ya está en uso"})
		return
	}

	// Insertar el nuevo usuario en la base de datos
	if err := setup.DB.Create(&newUsuario).Error; err != nil {
		log.Println("Error al insertar el superusuario:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Generar el enlace único para la activación de la cuenta
	token, expiration, err := utils.GenerarToken128()
	if err != nil {
		log.Println("Error al generar el token:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el enlace único"})
		return
	}

	var id = utils.GenerarContraseña(6)

	var existingToken models.Token
	for {
		// Buscar en la base de datos si el token ya existe
		if err := setup.DB.Where("Token = ?", token).First(&existingToken).Error; err == nil {
			// Si el token existe, generar uno nuevo y volver a verificar
			token, expiration, err = utils.GenerarToken128()
			if err != nil {
				log.Println("Error al generar un nuevo token:", err)
				return
			}
		} else {
			// Si no existe, salir del ciclo
			break
		}
	}

	// Almacenar el token en la base de datos
	newToken := models.Token{
		ID:        id,
		Email:     newUsuario.Email,
		Token:     token,
		ExpiresAt: expiration,
		Used:      false,
	}

	if err := setup.DB.Create(&newToken).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el enlace único"})
		return
	}

	// Enviar el correo electrónico con el enlace único
	err = email.EnviarCorreoActivacion(*newUsuario.Email, newUsuario.Nombre, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al enviar el correo de activación"})
		return
	}

	// Responder con el usuario insertado
	c.JSON(http.StatusOK, gin.H{"usuario": newUsuario, "message": "Usuario creado y correo enviado"})
}

func InsertarVeterinario(c *gin.Context) {
	var req models.VeterinarioAddRequest

	// Vincular los datos JSON al modelo Veterinario
	if err := c.ShouldBind(&req); err != nil {
		log.Println("Error al vincular datos:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	form, err := c.MultipartForm()
	if err != nil {
		log.Println("Error al obtener el formulario multipart:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error al obtener los archivos"})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		log.Println("No se recibieron archivos")
		c.JSON(http.StatusBadRequest, gin.H{"error": "No se recibieron archivos"})
		return
	}

	// Encriptar la contraseña
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Error al encriptar la contraseña:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error interno del servidor"})
		return
	}

	// Crear el nuevo veterinario
	newVeterinario := models.Veterinarios{
		Email:     req.Email,
		Password:  string(hashedPassword),
		Nombre:    req.Nombre,
		Direccion: req.Direccion,
		Telefono:  req.Telefono,
		UIDVets:   req.UIDVets, // Suponemos que este campo puede ser opcional en algunos casos
		DeletedAt: gorm.DeletedAt{},
	}

	log.Printf("Nuevo veterinario: %+v\n", newVeterinario)

	// Verificar si el email ya existe en la base de datos
	var veterinario models.Veterinarios
	if err := setup.DB.Where("email = ?", newVeterinario.Email).First(&veterinario).Error; err == nil {
		log.Println("Error: El email ya está en uso:", newVeterinario.Email)
		c.JSON(http.StatusBadRequest, gin.H{"error": "El email ya está en uso"})
		return
	}

	// Crear un directorio para los archivos del veterinario utilizando el UIDVets
	veterinarioDir := filepath.Join(uploadBaseDir, req.UIDVets, req.Nombre)
	log.Println("Creando directorio para veterinario:", veterinarioDir)

	// Verificar si el directorio se crea correctamente
	if err := os.MkdirAll(veterinarioDir, os.ModePerm); err != nil {
		log.Println("Error al crear el directorio:", err)
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	// Validar que no se exceda el número máximo de archivos
	if len(files) > maxFiles {
		handleError(c, errors.New("Se permite un máximo de 5 archivos"), http.StatusBadRequest)
		return
	}

	// Procesar y guardar cada archivo recibido
	for _, fileHeader := range files {
		// Debugging: imprimir el nombre y tamaño del archivo
		log.Printf("Recibiendo archivo: %s (tamaño: %d bytes)", fileHeader.Filename, fileHeader.Size)

		// Verificar el tamaño del archivo
		if fileHeader.Size > maxFileSize {
			handleError(c, errors.New("El archivo "+fileHeader.Filename+" es demasiado grande. El tamaño máximo permitido es de 5 MB."), http.StatusBadRequest)
			return
		}

		// Crear un nombre único para el archivo
		extension := filepath.Ext(fileHeader.Filename)
		nombreArchivo := strings.ToLower(req.UIDVets + "-" + req.Email + "-" + utils.GenerarContraseña(12) + extension)
		filePath := filepath.Join(veterinarioDir, nombreArchivo)

		// Debugging: imprimir la ruta del archivo antes de guardarlo
		log.Printf("Guardando archivo en: %s", filePath)

		// Guardar el archivo en el directorio del veterinario
		if err := c.SaveUploadedFile(fileHeader, filePath); err != nil {
			log.Println("Error al guardar el archivo:", err)
			handleError(c, err, http.StatusInternalServerError)
			return
		}
		log.Println("Archivo guardado en:", filePath)
	}

	// Asignar la ruta del directorio a la propiedad "Archivos"
	newVeterinario.Archivos = veterinarioDir

	// Insertar el nuevo veterinario en la base de datos
	if err := setup.DB.Create(&newVeterinario).Error; err != nil {
		log.Println("Error al insertar el veterinario:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Generar el enlace único para la activación de la cuenta
	token, expiration, err := utils.GenerarToken128()
	if err != nil {
		log.Println("Error al generar el token:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el enlace único"})
		return
	}

	var id = utils.GenerarContraseña(6)

	var existingToken models.Token
	for {
		// Buscar en la base de datos si el token ya existe
		if err := setup.DB.Where("Token = ?", token).First(&existingToken).Error; err == nil {
			// Si el token existe, generar uno nuevo y volver a verificar
			token, expiration, err = utils.GenerarToken128()
			if err != nil {
				log.Println("Error al generar un nuevo token:", err)
				return
			}
		} else {
			// Si no existe, salir del ciclo
			break
		}
	}

	// Almacenar el token en la base de datos
	newToken := models.Token{
		ID:        id,
		Email:     &newVeterinario.Email,
		Token:     token,
		ExpiresAt: expiration,
		Used:      false,
	}

	if err := setup.DB.Create(&newToken).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el enlace único"})
		return
	}

	// Enviar el correo electrónico con el enlace único
	err = email.EnviarCorreoActivacion(newVeterinario.Email, newVeterinario.Nombre, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al enviar el correo de activación"})
		return
	}

	// Responder con el usuario insertado
	c.JSON(http.StatusOK, gin.H{"usuario": newVeterinario, "message": "Usuario creado y correo enviado"})
}

func RegistrarVeterinaria(c *gin.Context) {
	// Crear una variable para almacenar los parámetros recibidos en el cuerpo de la solicitud
	var request struct {
		Nombre    string `json:"nombre" binding:"required"`
		Direccion string `json:"direccion" binding:"required"`
		Telefono  string `json:"telefono" binding:"required"`
		Encargado string `json:"encargado" binding:"required"`
		Email     string `json:"email" binding:"required,email"`
		Password  string `json:"password" binding:"required"`
	}

	// Validar el JSON recibido
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parámetros inválidos", "details": err.Error()})
		return
	}

	// Generar UIDVets con la función de utils
	uidvets := utils.GenerarContraseña(6)

	// Encriptar la contraseña usando bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al encriptar la contraseña", "details": err.Error()})
		return
	}

	// Crear la veterinaria con los datos recibidos
	veterinaria := models.Veterinarias{
		UIDVets:   uidvets,
		Nombre:    request.Nombre,
		Direccion: request.Direccion,
		Telefono:  request.Telefono,
		Encargado: request.Encargado,
		Email:     request.Email,
		Password:  string(hashedPassword), // Guardar la contraseña encriptada
	}

	var usuario models.Veterinarias
	if err := setup.DB.Where("email = ?", veterinaria.Email).First(&usuario).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El email ya está en uso"})
		return
	}

	// Guardar la veterinaria en la base de datos
	if err := setup.DB.Create(&veterinaria).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al registrar la veterinaria", "details": err.Error()})
		return
	}

	// Generar el enlace único para la activación de la cuenta
	token, expiration, err := utils.GenerarToken128()
	if err != nil {
		log.Println("Error al generar el token:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el enlace único"})
		return
	}

	var id = utils.GenerarContraseña(6)

	// Verificar si el token ya existe en la base de datos
	var existingToken models.Token
	for {
		// Buscar en la base de datos si el token ya existe
		if err := setup.DB.Where("Token = ?", token).First(&existingToken).Error; err == nil {
			// Si el token existe, generar uno nuevo y volver a verificar
			token, expiration, err = utils.GenerarToken128()
			if err != nil {
				log.Println("Error al generar un nuevo token:", err)
				return
			}
		} else {
			// Si no existe, salir del ciclo
			break
		}
	}

	// Almacenar el token en la base de datos
	newToken := models.Token{
		ID:        id,
		Email:     &veterinaria.Email,
		Token:     token,
		ExpiresAt: expiration,
		Used:      false,
	}

	if err := setup.DB.Create(&newToken).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el enlace único"})
		return
	}

	// Enviar el correo electrónico con el enlace único
	err = email.EnviarCorreoActivacion(veterinaria.Email, veterinaria.Nombre, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al enviar el correo de activación"})
		return
	}

	// Responder con el usuario insertado
	c.JSON(http.StatusOK, gin.H{"usuario": veterinaria, "message": "Usuario creado y correo enviado"})
}

// Función para agregar promociones
func AgregarPromocionesVeterinaria(c *gin.Context) {
	var req struct {
		UIDVets string                  `json:"UIDVets" binding:"required"` // Asegúrate de que sea un string
		Files   []*multipart.FileHeader `json:"files,omitempty"`
	}

	// Vincular los datos JSON
	if err := c.ShouldBind(&req); err != nil {
		log.Println("Error al vincular los datos:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos", "details": err.Error()})
		return
	}

	// Verificación del valor recibido
	log.Println("UIDVets recibido:", req.UIDVets) // Asegúrate de que se está recibiendo un string

	// Verificar que UIDVets no esté vacío
	if req.UIDVets == "" {
		log.Println("El campo UIDVets está vacío")
		c.JSON(http.StatusBadRequest, gin.H{"error": "El campo UIDVets es requerido"})
		return
	}

	// Obtener la veterinaria por UIDVets
	var veterinaria models.Veterinarias
	if err := setup.DB.Where("UIDVets = ?", req.UIDVets).First(&veterinaria).Error; err != nil {
		log.Println("Veterinaria no encontrada:", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "Veterinaria no encontrada"})
		return
	}

	// Obtener el formulario de archivos
	form, err := c.MultipartForm()
	if err != nil {
		log.Println("Error al obtener el formulario multipart:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error al obtener los archivos"})
		return
	}

	// Obtener los archivos de las promociones
	files := form.File["promotions"]
	if len(files) == 0 {
		log.Println("No se recibieron archivos de promociones")
		c.JSON(http.StatusBadRequest, gin.H{"error": "No se recibieron archivos"})
		return
	}

	// Crear un directorio para las promociones de la veterinaria
	promocionesDir := filepath.Join(uploadBaseDir, req.UIDVets+"-promociones")
	log.Println("Creando directorio para promociones:", promocionesDir)

	if err := os.MkdirAll(promocionesDir, os.ModePerm); err != nil {
		log.Println("Error al crear el directorio de promociones:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el directorio de promociones"})
		return
	}

	// Validar que no se exceda el número máximo de archivos
	if len(files) > maxFiles {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Se permite un máximo de 5 archivos"})
		return
	}

	// Procesar y guardar los archivos de promociones
	for _, fileHeader := range files {
		// Verificar el tamaño del archivo
		if fileHeader.Size > maxFileSize {
			c.JSON(http.StatusBadRequest, gin.H{"error": "El archivo " + fileHeader.Filename + " es demasiado grande. El tamaño máximo permitido es de 5 MB."})
			return
		}

		// Obtener el nombre original del archivo y asegurarse de que no contenga caracteres no permitidos
		originalName := fileHeader.Filename
		// Limpiar el nombre del archivo para evitar problemas de seguridad (por ejemplo, '..', espacios, etc.)
		originalName = strings.ReplaceAll(originalName, " ", "_") // Reemplaza los espacios por guiones bajos
		originalName = filepath.Base(originalName)                // Elimina cualquier ruta (como "../file.txt")

		// Crear la ruta del archivo en el directorio de promociones
		filePath := filepath.Join(promocionesDir, originalName)

		// Verificar si el archivo ya existe
		if _, err := os.Stat(filePath); err == nil {
			log.Printf("El archivo %s ya existe, no se guardará.", originalName)
			c.JSON(http.StatusBadRequest, gin.H{"error": "El archivo " + originalName + " ya existe."})
			return
		}

		// Guardar el archivo
		if err := c.SaveUploadedFile(fileHeader, filePath); err != nil {
			log.Println("Error al guardar el archivo:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar el archivo de promoción"})
			return
		}

		log.Printf("Archivo guardado: %s", filePath)
	}

	// Asignar la ruta del directorio de promociones al campo "Promociones" de la veterinaria
	veterinaria.Promociones = promocionesDir

	// Actualizar la veterinaria con el nuevo directorio de promociones
	if err := setup.DB.Save(&veterinaria).Error; err != nil {
		log.Println("Error al actualizar las promociones:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar las promociones"})
		return
	}

	// Responder con la veterinaria actualizada
	c.JSON(http.StatusOK, gin.H{"message": "Promociones agregadas con éxito", "veterinaria": veterinaria})
}

func ServePromotionImages(c *gin.Context) {
	uid := c.Param("uid")
	log.Printf("Request received for UID: %s", uid)

	// Ruta donde se almacenan las imágenes de las promociones
	promocionesDir := filepath.Join(uploadBaseDir, uid+"-promociones")

	// Verificar si el directorio de promociones existe
	if _, err := os.Stat(promocionesDir); os.IsNotExist(err) {
		handleError(c, errors.New("No se encuentran promociones para esta veterinaria"), http.StatusNotFound)
		return
	}

	// Leer los archivos dentro del directorio de promociones
	files, err := os.ReadDir(promocionesDir)
	if err != nil {
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	// Filtrar los archivos de imágenes válidos
	validImageExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp"}
	var imageUrls []string
	for _, file := range files {
		if !file.IsDir() {
			extension := filepath.Ext(file.Name())
			for _, validExt := range validImageExtensions {
				if strings.EqualFold(extension, validExt) {
					// Construir la URL pública de la imagen
					imageUrl := fmt.Sprintf("http://%s/vet/promotions/images/%s-promociones/%s", c.Request.Host, uid, file.Name())
					imageUrls = append(imageUrls, imageUrl)
					break
				}
			}
		}
	}

	// Si no hay imágenes
	if len(imageUrls) == 0 {
		handleError(c, errors.New("No hay archivos de imagen para mostrar"), http.StatusNotFound)
		return
	}

	// Responder con las URLs de las imágenes
	c.JSON(http.StatusOK, gin.H{"files": imageUrls})
}

func ServePromotionImage(c *gin.Context) {
	uid := c.Param("uid")
	imageName := c.Param("imageName")
	imagePath := filepath.Join(uploadBaseDir, uid, imageName)

	// Log para verificar la ruta completa de la imagen
	log.Printf("Ruta completa de la imagen: %s", imagePath)

	// Verificar si el archivo existe
	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		handleError(c, errors.New("La imagen no existe"), http.StatusNotFound)
		return
	}

	// Servir la imagen
	c.File(imagePath)
}

func AgregarFotoPerfil(c *gin.Context) {
	// Recibir el formulario multipart
	form, err := c.MultipartForm()
	if err != nil {
		log.Println("Error al obtener el formulario multipart:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error al obtener los archivos"})
		return
	}

	// Extraer los datos del formulario
	email := form.Value["email"][0]             // Campo "email" del formulario
	tipoUsuario := form.Value["tipoUsuario"][0] // Campo "tipoUsuario" del formulario

	// Log de los datos recibidos
	log.Println("Email recibido:", email)
	log.Println("Tipo de usuario recibido:", tipoUsuario)

	// Verificar si se recibió una foto
	files := form.File["files"]
	if len(files) == 0 {
		log.Println("No se recibió Foto de Perfil")
		c.JSON(http.StatusBadRequest, gin.H{"error": "No se recibieron archivos"})
		return
	}

	// Obtener el usuario dependiendo del tipo
	var usuario interface{}
	if tipoUsuario == "Veterinario" {
		var veterinario models.Veterinarios
		err = setup.DB.Where("Email = ?", email).First(&veterinario).Error
		usuario = &veterinario
	} else if tipoUsuario == "Veterinaria" {
		var veterinaria models.Veterinarias
		err = setup.DB.Where("Email = ?", email).First(&veterinaria).Error
		usuario = &veterinaria
	}

	// Validar si el usuario existe
	if usuario == nil {
		log.Println("Usuario no encontrado:", email)
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	// Crear un directorio para la foto de perfil del usuario
	usuarioDir := filepath.Join(uploadBaseDir, email+"-fotoPerfil")
	log.Println("Creando directorio para foto:", usuarioDir)

	// Crear el directorio si no existe
	if err := os.MkdirAll(usuarioDir, os.ModePerm); err != nil {
		log.Println("Error al crear el directorio de foto de perfil:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el directorio de foto de perfil"})
		return
	}

	// Procesar y guardar el archivo de foto de perfil
	for _, fileHeader := range files {
		// Verificar el tamaño del archivo
		if fileHeader.Size > maxFileSize {
			c.JSON(http.StatusBadRequest, gin.H{"error": "El archivo " + fileHeader.Filename + " es demasiado grande. El tamaño máximo permitido es de 5 MB."})
			return
		}

		// Crear un nombre fijo para el archivo
		originalName := "foto_perfil.jpg" // Usar un nombre fijo para el archivo

		// Crear la ruta del archivo en el directorio de foto de perfil
		filePath := filepath.Join(usuarioDir, originalName)

		// Eliminar el archivo existente si existe
		if _, err := os.Stat(filePath); err == nil {
			log.Printf("El archivo %s ya existe, reemplazándolo.", originalName)
			// Eliminar el archivo existente
			if err := os.Remove(filePath); err != nil {
				log.Println("Error al eliminar el archivo existente:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al eliminar el archivo anterior"})
				return
			}
		}

		// Guardar el archivo
		if err := c.SaveUploadedFile(fileHeader, filePath); err != nil {
			log.Println("Error al guardar el archivo:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar la foto de perfil"})
			return
		}

		log.Printf("Archivo guardado: %s", filePath)
	}

	// Asignar la ruta del archivo de foto de perfil al campo "FotoPerfil" del usuario
	if tipoUsuario == "Veterinario" {
		veterinario := usuario.(*models.Veterinarios)
		veterinario.FotoPerfil = usuarioDir
		if err := setup.DB.Save(veterinario).Error; err != nil {
			log.Println("Error al actualizar foto de perfil del veterinario:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar la foto de perfil"})
			return
		}
	} else if tipoUsuario == "Veterinaria" {
		veterinaria := usuario.(*models.Veterinarias)
		veterinaria.FotoPerfil = usuarioDir
		if err := setup.DB.Save(veterinaria).Error; err != nil {
			log.Println("Error al actualizar foto de perfil de la veterinaria:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar la foto de perfil"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Foto subida exitosamente",
		"usuario": usuario,
	})
}

func ServeProfileImages(c *gin.Context) {
	email := c.Param("email")
	log.Printf("Request received for Email: %s", email)

	// Ruta donde se almacenan las fotos de perfil
	profileDir := filepath.Join(uploadBaseDir, email+"-fotoPerfil")

	// Verificar si el directorio de fotos de perfil existe
	if _, err := os.Stat(profileDir); os.IsNotExist(err) {
		handleError(c, errors.New("No se encuentran fotos de perfil para este usuario"), http.StatusNotFound)
		return
	}

	// Leer los archivos dentro del directorio de fotos de perfil
	files, err := os.ReadDir(profileDir)
	if err != nil {
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	// Filtrar los archivos de imágenes válidas
	validImageExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp"}
	var imageUrls []string
	for _, file := range files {
		if !file.IsDir() {
			extension := filepath.Ext(file.Name())
			for _, validExt := range validImageExtensions {
				if strings.EqualFold(extension, validExt) {
					// Construir la URL pública de la imagen
					imageUrl := fmt.Sprintf("http://%s/vet/profile/images/%s-fotoPerfil/%s", c.Request.Host, email, file.Name())
					imageUrls = append(imageUrls, imageUrl)
					break
				}
			}
		}
	}

	// Si no hay imágenes
	if len(imageUrls) == 0 {
		handleError(c, errors.New("No hay archivos de imagen para mostrar"), http.StatusNotFound)
		return
	}

	// Responder con las URLs de las imágenes
	c.JSON(http.StatusOK, gin.H{"files": imageUrls})
}

func ServeProfileImage(c *gin.Context) {
	email := c.Param("email")
	imageName := c.Param("imageName")
	imagePath := filepath.Join(uploadBaseDir, email, imageName)

	// Log para verificar la ruta completa de la imagen
	log.Printf("Ruta completa de la imagen: %s", imagePath)

	// Verificar si el archivo existe
	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		handleError(c, errors.New("La imagen no existe"), http.StatusNotFound)
		return
	}

	// Servir la imagen
	c.File(imagePath)
}
