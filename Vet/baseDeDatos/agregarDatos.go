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
	"time"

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

	log.Println(req)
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
		Municipio: req.Municipio,
		Estado:    req.Estado,
		Telefono:  req.Telefono,
		DeletedAt: gorm.DeletedAt{},
	}

	// Verificar si el email ya existe en la tabla usuarios
	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", newUsuario.Email).First(&usuario).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El email ya está en uso"})
		return
	}

	// Verificar si el usuario existe en la tabla usuariosNoPiimtag
	var usuarioNoPiimtag models.UsuariosNoPiimtag
	if err := setup.DB.Where("email = ?", newUsuario.Email).First(&usuarioNoPiimtag).Error; err == nil {
		// Si el usuario existe en usuariosNoPiimtag, eliminarlo
		if err := setup.DB.Where("email = ?", newUsuario.Email).Delete(&usuarioNoPiimtag).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al eliminar usuario de usuariosNoPiimtag"})
			return
		}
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
	err = email.EnviarCorreoActivacion(newUsuario.Email, newUsuario.Nombre, token)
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
		Municipio: req.Municipio,
		Estado:    req.Estado,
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
	err = email.EnviarCorreoActivacionSuperuser(newUsuario.Email, newUsuario.Nombre, token)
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

	log.Println(req)

	form, err := c.MultipartForm()
	if err != nil {
		log.Println("Error al obtener el formulario multipart:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error al obtener los archivos"})
		return
	}

	files := form.File["files"]
	fmt.Printf("Se recibieron %d archivos\n", len(files))

	if len(files) == 0 {
		log.Println("No se recibieron archivos")
		c.JSON(http.StatusBadRequest, gin.H{"error": "No se recibieron archivos"})
		return
	}

	// Imprimir información de los archivos
	for _, fileHeader := range files {
		fmt.Printf("Archivo recibido: %s, Tamaño: %d bytes\n", fileHeader.Filename, fileHeader.Size)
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
		Municipio: req.Municipio,
		Estado:    req.Estado,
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
		Email:     newVeterinario.Email,
		Token:     token,
		ExpiresAt: expiration,
		Used:      false,
	}

	if err := setup.DB.Create(&newToken).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el enlace único"})
		return
	}

	// Enviar el correo electrónico con el enlace único
	err = email.EnviarCorreoActivacionSuperuser(newVeterinario.Email, newVeterinario.Nombre, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al enviar el correo de activación"})
		return
	}

	// Responder con el usuario insertado
	c.JSON(http.StatusOK, gin.H{"usuario": newVeterinario, "message": "Usuario creado y correo enviado"})
}

// Función para verificar si el UIDVets existe en las tablas Inventario y Veterinarias
func verificarUIDExistente(uidvets string) bool {
	// Verificar en la tabla Inventario
	var inventarioExistente models.Inventario
	if err := setup.DB.Where("UIDVets = ?", uidvets).First(&inventarioExistente).Error; err == nil {
		return true
	}

	// Verificar en la tabla Veterinarias
	var veterinariaExistente models.Veterinarias
	if err := setup.DB.Where("UIDVets = ?", uidvets).First(&veterinariaExistente).Error; err == nil {
		return true
	}

	// Si no existe en ninguna de las dos tablas
	return false
}

func RegistrarVeterinaria(c *gin.Context) {
	// Crear una variable para almacenar los parámetros recibidos en el cuerpo de la solicitud
	var request struct {
		Nombre    string `json:"nombre" binding:"required"`
		Direccion string `json:"direccion" binding:"required"`
		Municipio string `json:"municipio" binding:"required"`
		Estado    string `json:"estado" binding:"required"`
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

	// Generar un UIDVets único
	for verificarUIDExistente(uidvets) {
		// Si existe, generar un nuevo UIDVets
		uidvets = utils.GenerarContraseña(6)
	}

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
		Municipio: request.Municipio,
		Estado:    request.Estado,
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
		Email:     veterinaria.Email,
		Token:     token,
		ExpiresAt: expiration,
		Used:      false,
	}

	if err := setup.DB.Create(&newToken).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el enlace único"})
		return
	}

	// Enviar el correo electrónico con el enlace único
	err = email.EnviarCorreoActivacionVet(veterinaria.Email, veterinaria.Nombre, token)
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
		UIDVets     string                  `json:"UIDVets" binding:"required"`
		Nombre      string                  `form:"nombre" json:"nombre" binding:"required"`
		Descripcion string                  `form:"descripcion" json:"descripcion" binding:"required"`
		Descuento   string                  `form:"descuento" json:"descuento" binding:"required"`
		Files       []*multipart.FileHeader `json:"files,omitempty"`
	}

	// Vincular los datos JSON
	if err := c.ShouldBind(&req); err != nil {
		log.Println("Error al vincular los datos:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos", "details": err.Error()})
		return
	}

	// Verificar qué valores están llegando
	log.Printf("Datos recibidos: UIDVets = %s, Nombre = %s", req.UIDVets, req.Nombre)

	// Verificar que UIDVets no esté vacío
	if req.UIDVets == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El campo UIDVets es requerido"})
		return
	}

	// Obtener la veterinaria por UIDVets
	var veterinaria models.Veterinarias
	if err := setup.DB.Where("UIDVets = ?", req.UIDVets).First(&veterinaria).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Veterinaria no encontrada"})
		return
	}

	// Obtener el formulario de archivos
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error al obtener los archivos"})
		return
	}

	// Obtener los archivos de las promociones
	files := form.File["promotions"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No se recibieron archivos"})
		return
	}

	// Crear un directorio para las promociones de la veterinaria
	promocionesDir := filepath.Join(uploadBaseDir, req.UIDVets+"-promociones")
	if err := os.MkdirAll(promocionesDir, os.ModePerm); err != nil {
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
			c.JSON(http.StatusBadRequest, gin.H{"error": "El archivo " + fileHeader.Filename + " es demasiado grande."})
			return
		}

		// Obtener el nombre original del archivo
		extension := filepath.Ext(fileHeader.Filename)
		nombreArchivo := req.Nombre + "-" + req.Descripcion + "-" + req.Descuento + extension
		filePath := filepath.Join(promocionesDir, nombreArchivo)

		// Verificar si el archivo ya existe
		if _, err := os.Stat(filePath); err == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "El archivo " + req.Nombre + " ya existe."})
			return
		}

		// Guardar el archivo
		if err := c.SaveUploadedFile(fileHeader, filePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar el archivo de promoción"})
			return
		}

		log.Printf("Archivo guardado: %s", filePath)
	}

	// Asignar la ruta del directorio de promociones al campo "Promociones" de la veterinaria
	veterinaria.Promociones = promocionesDir

	// Actualizar la veterinaria con el nuevo directorio de promociones
	if err := setup.DB.Save(&veterinaria).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar las promociones"})
		return
	}

	// Consulta a la tabla de accesos con el UIDVets
	var accesos []models.Accesos
	if err := setup.DB.Where("UIDVets = ?", req.UIDVets).Find(&accesos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los accesos"})
		return
	}

	// Generar las URLs de las imágenes de promoción
	var imageUrls []string
	for _, file := range accesos {
		imageUrl := fmt.Sprintf("http://%s/vet/promotions/images/%s-promociones/%s", c.Request.Host, req.UIDVets, file)
		imageUrls = append(imageUrls, imageUrl)
	}

	log.Println("DEBUG - URLs de imágenes de promoción:")
	for _, url := range imageUrls {
		log.Println(" ->", url)
	}

	// Recorrer los registros de accesos y verificar el status del usuario
	for _, acceso := range accesos {
		var usuario models.Usuario
		if err := setup.DB.Where("email = ?", acceso.Cliente).First(&usuario).Error; err != nil {
			log.Println("Usuario no encontrado:", err)
			continue
		}
		log.Println(acceso.Cliente)
		log.Println(usuario.Nombre)

		// Verificar que el Status sea diferente de 2
		if usuario.Status != 2 && usuario.StatusProm == true {
			// Llamar a la función para enviar el correo
			if err := email.EnviarCorreoPromocion(veterinaria, usuario.Nombre, acceso.Cliente, imageUrls); err != nil {
				log.Println("Error al enviar el correo a", usuario.Email, ":", err)
			} else {
				log.Println("Correo enviado a:", acceso.Cliente)
			}
		}
	}

	// Responder con la veterinaria actualizada
	c.JSON(http.StatusOK, gin.H{"message": "Promoción agregada con éxito", "veterinaria": veterinaria})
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
					imageUrl := fmt.Sprintf("https://%s/vet/promotions/images/%s-promociones/%s", c.Request.Host, uid, file.Name())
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

func EliminarPromocionVeterinaria(c *gin.Context) {
	var req struct {
		UIDVets string `json:"UIDVets" binding:"required"`
		PromoID string `json:"promoID" binding:"required"`
	}

	// Vincular los datos JSON
	if err := c.ShouldBind(&req); err != nil {
		log.Println("Error al vincular los datos:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos", "details": err.Error()})
		return
	}

	// Verificar que UIDVets no esté vacío
	if req.UIDVets == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "El campo UIDVets es requerido"})
		return
	}

	// Obtener la veterinaria por UIDVets
	var veterinaria models.Veterinarias
	if err := setup.DB.Where("UIDVets = ?", req.UIDVets).First(&veterinaria).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Veterinaria no encontrada"})
		return
	}

	// Crear el directorio de promociones de la veterinaria
	promocionesDir := filepath.Join(uploadBaseDir, req.UIDVets+"-promociones")

	// Verificar que el directorio de promociones exista
	if _, err := os.Stat(promocionesDir); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "El directorio de promociones no existe"})
		return
	}

	// Verificar si el archivo promocional existe
	archivoPromo := filepath.Join(promocionesDir, req.PromoID)
	if _, err := os.Stat(archivoPromo); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "El archivo de promoción no existe"})
		return
	}

	// Eliminar el archivo promocional
	if err := os.Remove(archivoPromo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al eliminar el archivo de promoción"})
		return
	}

	// Responder con éxito
	c.JSON(http.StatusOK, gin.H{"message": "Promoción eliminada con éxito", "veterinaria": veterinaria})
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
	} else if tipoUsuario == "Cliente" {
		var cliente models.Usuario
		err = setup.DB.Where("Email = ?", email).First(&cliente).Error
		usuario = &cliente
	} else if tipoUsuario == "SuperUsuario" {
		var cliente models.Usuario
		err = setup.DB.Where("Email = ?", email).First(&cliente).Error
		usuario = &cliente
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
	} else if tipoUsuario == "Cliente" {
		cliente := usuario.(*models.Usuario)
		cliente.FotoPerfil = usuarioDir
		if err := setup.DB.Save(cliente).Error; err != nil {
			log.Println("Error al actualizar foto de perfil del cliente:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar la foto de perfil"})
			return
		}
	} else if tipoUsuario == "SuperUsuario" {
		cliente := usuario.(*models.Usuario)
		cliente.FotoPerfil = usuarioDir
		if err := setup.DB.Save(cliente).Error; err != nil {
			log.Println("Error al actualizar foto de perfil del cliente:", err)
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
					imageUrl := fmt.Sprintf("https://%s/vet/profile/images/%s-fotoPerfil/%s", c.Request.Host, email, file.Name())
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

func ReactivarCuenta(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}

	// Vincular los datos JSON al modelo Usuario
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Correo electrónico inválido"})
		return
	}

	// Verificar si el correo existe en alguna de las tres tablas
	var usuario models.Usuario
	var veterinario models.Veterinarios
	var veterinaria models.Veterinarias

	// Verificar si el correo existe en la tabla `Usuarios`
	if err := setup.DB.Where("email = ?", req.Email).First(&usuario).Error; err == nil {
		// Si el correo pertenece a un usuario
		log.Println("Usuario encontrado:", usuario.Email)
	} else if err := setup.DB.Where("email = ?", req.Email).First(&veterinario).Error; err == nil {
		// Si el correo pertenece a un veterinario
		log.Println("Veterinario encontrado:", veterinario.Email)
	} else if err := setup.DB.Where("email = ?", req.Email).First(&veterinaria).Error; err == nil {
		// Si el correo pertenece a una veterinaria
		log.Println("Veterinaria encontrada:", veterinaria.Email)
	} else {
		// Si el correo no existe en ninguna de las tablas
		c.JSON(http.StatusNotFound, gin.H{"error": "No se encontró una cuenta asociada con este correo electrónico"})
		return
	}

	// Generar el enlace único para la activación de la cuenta
	token, expiration, err := utils.GenerarToken128()
	if err != nil {
		log.Println("Error al generar el token:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar el enlace único"})
		return
	}

	// Generar un ID único para el token
	var id = utils.GenerarContraseña(6)

	// Verificar si el token ya existe
	var existingToken models.Token
	for {
		if err := setup.DB.Where("Token = ?", token).First(&existingToken).Error; err == nil {
			// Si el token ya existe, generar un nuevo token
			token, expiration, err = utils.GenerarToken128()
			if err != nil {
				log.Println("Error al generar un nuevo token:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al generar un nuevo token"})
				return
			}
		} else {
			// Si el token no existe, salir del ciclo
			break
		}
	}

	// Almacenar el token en la base de datos
	newToken := models.Token{
		ID:        id,
		Email:     req.Email,
		Token:     token,
		ExpiresAt: expiration,
		Used:      false,
	}

	if err := setup.DB.Create(&newToken).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el enlace único"})
		return
	}

	// Enviar el correo electrónico con el enlace de reactivación
	err = email.EnviarCorreoReactivacion(req.Email, usuario.Nombre, token)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al enviar el correo de reactivación"})
		return
	}

	// Responder con mensaje de éxito
	c.JSON(http.StatusOK, gin.H{"message": "Correo de reactivación enviado"})
}

func actualizarEstadoVeterinarias() error {
	// Obtengo la fecha actual
	fechaActual := time.Now()

	// Buscar todas las suscripciones
	var suscripciones []models.Suscripciones
	if err := setup.DB.Where("FechaVencimiento < ?", fechaActual).Find(&suscripciones).Error; err != nil {
		return fmt.Errorf("error al obtener las suscripciones vencidas: %v", err)
	}

	// Iterar sobre cada suscripción vencida
	for _, suscripcion := range suscripciones {
		// Buscar la veterinaria con el mismo email de la suscripción
		var veterinaria models.Veterinarias
		if err := setup.DB.Where("Email = ?", suscripcion.Email).First(&veterinaria).Error; err != nil {
			// Si no se encuentra la veterinaria, continuamos con la siguiente suscripción
			if gorm.ErrRecordNotFound == err {
				continue
			}
			return fmt.Errorf("error al buscar la veterinaria con el email %s: %v", suscripcion.Email, err)
		}

		// Actualizar el estado de la veterinaria a 0 (inactivo)
		veterinaria.Status = 0
		if err := setup.DB.Save(&veterinaria).Error; err != nil {
			return fmt.Errorf("error al actualizar el estado de la veterinaria: %v", err)
		}

		log.Printf("El estado de la veterinaria con email %s ha sido actualizado a 0", suscripcion.Email)
	}

	return nil
}

func ActualizarEstadoVeterinariasHandler(c *gin.Context) {
	if err := actualizarEstadoVeterinarias(); err != nil {
		// En caso de error, devolvemos el error como respuesta
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	// Si la operación es exitosa, devolvemos un mensaje de éxito
	c.JSON(200, gin.H{"message": "Estado de veterinarias actualizado exitosamente."})
}

func CrearDistribuidor(c *gin.Context) {
	var datosEntrada struct {
		Nombre        string `json:"nombre" binding:"required"`
		Representante string `json:"representante" binding:"required"`
		Email         string `json:"email" binding:"required"`
		Telefono      string `json:"telefono" binding:"required"`
		Domicilio     string `json:"domicilio" binding:"required"`
		Municipio     string `json:"municipio" binding:"required"`
		Estado        string `json:"estado" binding:"required"`
	}

	if err := c.ShouldBindJSON(&datosEntrada); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	entidad := models.Distribuidores{
		UID:           utils.GenerarContraseña(6),
		Nombre:        datosEntrada.Nombre,
		Representante: datosEntrada.Representante,
		Email:         datosEntrada.Email,
		Teléfono:      datosEntrada.Telefono,
		Domicilio:     datosEntrada.Domicilio,
		Municipio:     datosEntrada.Municipio,
		Estado:        datosEntrada.Estado,
		Status:        true, // 1
	}

	if err := setup.DB.Create(&entidad).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, entidad)
}
