package basededatos

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	utils "Vet-Unificado/Vet/Utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	uploadBaseDir = "C:/Users/Administrator/Documents/Vet/Uploads" // Cambia la ruta a tu directorio deseado
	maxFileSize   = 5 * 1024 * 1024                                // 5 MB
	dateLayout    = "2006-01-02"
	maxFiles      = 5 // Límite de archivos
)

func uidExists(uid string) bool {
	var mascota models.Mascotas
	return setup.DB.Where("uid = ?", uid).First(&mascota).Error == nil
}

func handleError(c *gin.Context, err error, status int) {
	log.Println(err)
	c.JSON(status, gin.H{"error": err.Error()})
}

func InsertarMascota(c *gin.Context) {
	var req models.MascotaRequest

	if err := c.ShouldBind(&req); err != nil {
		handleError(c, err, http.StatusBadRequest)
		return
	}

	log.Printf("Número de archivos recibidos: %d", len(req.Files))
	for _, file := range req.Files {
		log.Printf("Archivo recibido: %s", file.Filename)
	}

	// Validar formato de la fecha de nacimiento
	if _, err := time.Parse(dateLayout, req.FechaNacimiento); err != nil {
		handleError(c, errors.New("Formato de fecha de nacimiento no válido"), http.StatusBadRequest)
		return
	}

	// Procesar la fecha de última vez visto
	var ultimaVezVisto *time.Time
	if req.UltimaVezVisto != "" {
		parsedTime, err := time.Parse(dateLayout, req.UltimaVezVisto)
		if err != nil {
			handleError(c, errors.New("Formato de fecha de última vez visto no válido"), http.StatusBadRequest)
			return
		}
		ultimaVezVisto = &parsedTime
	}

	// Validar vacunación
	var vacunacionInt int
	if req.Vacunacion != "" {
		var err error
		vacunacionInt, err = strconv.Atoi(req.Vacunacion)
		if err != nil {
			handleError(c, errors.New("Error al convertir vacunación a int: "+err.Error()), http.StatusBadRequest)
			return
		}
	}

	// Verificar si el usuario existe
	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", req.Email).First(&usuario).Error; err != nil {
		handleError(c, errors.New("El usuario no existe"), http.StatusBadRequest)
		return
	}

	// Validar que el UID no exista
	if uidExists(req.UID) {
		handleError(c, errors.New("El UID ya existe"), http.StatusBadRequest)
		return
	}

	// Crear un directorio específico para la mascota
	mascotaDir := filepath.Join(uploadBaseDir, req.UID)
	if err := os.MkdirAll(mascotaDir, os.ModePerm); err != nil {
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	// Verificar el número de archivos
	if len(req.Files) > maxFiles {
		handleError(c, errors.New("Se permite un máximo de 5 archivos"), http.StatusBadRequest)
		return
	}

	// Guardar múltiples imágenes
	for _, fileHeader := range req.Files {
		// Debugging: imprimir la cantidad de archivos recibidos
		log.Printf("Recibiendo archivo: %s (tamaño: %d bytes)", fileHeader.Filename, fileHeader.Size)

		if fileHeader.Size > maxFileSize {
			handleError(c, errors.New("El archivo "+fileHeader.Filename+" es demasiado grande. El tamaño máximo permitido es de 5 MB."), http.StatusBadRequest)
			return
		}

		// Crear un nombre de archivo único
		extension := filepath.Ext(fileHeader.Filename)
		nombreArchivo := strings.ToLower(req.UID + "-" + req.Email + "-" + utils.GenerarContraseña(12) + extension)
		filePath := filepath.Join(mascotaDir, nombreArchivo)

		// Guardar el archivo en el directorio de la mascota
		if err := c.SaveUploadedFile(fileHeader, filePath); err != nil {
			handleError(c, err, http.StatusInternalServerError)
			return
		}
		log.Println("Imagen guardada en:", filePath)
	}

	// Crear la mascota
	mascota := models.Mascotas{
		UID:               req.UID,
		NombreM:           req.NombreM,
		Nombre:            req.Nombre,
		Email:             req.Email,
		Especie:           req.Especie,
		Raza:              req.Raza,
		Sexo:              req.Sexo,
		Talla:             req.Talla,
		Pedigree:          req.Pedigree,
		RasgosEspecificos: req.RasgosEspecificos,
		FechaNacimiento:   req.FechaNacimiento,
		Vacunacion:        vacunacionInt,
		UltimaVezVisto:    ultimaVezVisto,
		Caracteristicas:   req.Caracteristicas,
		Recomendaciones:   req.Recomendaciones,
		CondicionMedica:   req.CondicionMedica,
		Extraviado:        req.Extraviado,
		RutaImagen:        mascotaDir,
		DeletedAt:         gorm.DeletedAt{},
	}

	// Insertar la nueva mascota en la base de datos
	if err := setup.DB.Create(&mascota).Error; err != nil {
		log.Println("Error al insertar la mascota en la base de datos:", err)
		// Limpiar los archivos en caso de error
		os.RemoveAll(mascotaDir)
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	log.Println("Mascota insertada con éxito:", mascota)
	c.JSON(http.StatusOK, gin.H{"mascota": mascota})
}

func InsertarMascotaSinPiimtag(c *gin.Context) {
	var req models.MascotaNoPiimtagRequest

	if err := c.ShouldBind(&req); err != nil {
		handleError(c, err, http.StatusBadRequest)
		return
	}

	log.Printf("Número de archivos recibidos: %d", len(req.Files))
	for _, file := range req.Files {
		log.Printf("Archivo recibido: %s", file.Filename)
	}

	// Validar formato de la fecha de nacimiento
	if _, err := time.Parse(dateLayout, req.FechaNacimiento); err != nil {
		handleError(c, errors.New("Formato de fecha de nacimiento no válido"), http.StatusBadRequest)
		return
	}

	// Procesar la fecha de última vez visto
	var ultimaVezVisto *time.Time
	if req.UltimaVezVisto != "" {
		parsedTime, err := time.Parse(dateLayout, req.UltimaVezVisto)
		if err != nil {
			handleError(c, errors.New("Formato de fecha de última vez visto no válido"), http.StatusBadRequest)
			return
		}
		ultimaVezVisto = &parsedTime
	}

	// Validar vacunación
	var vacunacionInt int
	if req.Vacunacion != "" {
		var err error
		vacunacionInt, err = strconv.Atoi(req.Vacunacion)
		if err != nil {
			handleError(c, errors.New("Error al convertir vacunación a int: "+err.Error()), http.StatusBadRequest)
			return
		}
	}

	// Verificar si el usuario existe en la tabla `Usuario`
	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", req.Email).First(&usuario).Error; err != nil {
		// Si no se encuentra el usuario en `Usuario`, buscar en `UsuariosNoPiimtag`
		var usuarioNoPiimtag models.UsuariosNoPiimtag
		if err := setup.DB.Where("email = ?", req.Email).First(&usuarioNoPiimtag).Error; err != nil {
			// Si tampoco se encuentra en `UsuariosNoPiimtag`, retornar un error
			handleError(c, errors.New("El usuario no existe"), http.StatusBadRequest)
			return
		}

		// Si encontramos el usuario en `UsuariosNoPiimtag`, mapeamos la información a la estructura `Usuario`
		usuario = models.Usuario{
			Email:     usuarioNoPiimtag.Email,
			Nombre:    usuarioNoPiimtag.Nombre,
			Direccion: usuarioNoPiimtag.Direccion,
			Telefono:  usuarioNoPiimtag.Telefono,
			// Asignar valores por defecto o vacíos para los campos que no existen en `UsuariosNoPiimtag`
			Municipio:       new(string),
			Estado:          new(string),
			UserType:        "",
			StatusEmail:     false,
			StatusTelefono:  false,
			StatusDireccion: false,
			FotoPerfil:      "",
		}
	}

	// Generar un UID inicial
	var UID = utils.GenerarContraseña(6)

	// Asegurarse de que el UID sea único
	for {
		if verificarUIDUnico(UID) {
			// Si el UID es único, salir del bucle
			break
		}
		// Si el UID ya existe, generar uno nuevo
		UID = utils.GenerarContraseña(6)
	}

	// Ahora tienes un UID único que no existe en `tags` ni en `mascotas`
	fmt.Println("UID único generado:", UID)

	// Crear un directorio específico para la mascota
	mascotaDir := filepath.Join(uploadBaseDir, UID)
	if err := os.MkdirAll(mascotaDir, os.ModePerm); err != nil {
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	// Verificar el número de archivos
	if len(req.Files) > maxFiles {
		handleError(c, errors.New("Se permite un máximo de 5 archivos"), http.StatusBadRequest)
		return
	}

	// Guardar múltiples imágenes
	for _, fileHeader := range req.Files {
		// Debugging: imprimir la cantidad de archivos recibidos
		log.Printf("Recibiendo archivo: %s (tamaño: %d bytes)", fileHeader.Filename, fileHeader.Size)

		if fileHeader.Size > maxFileSize {
			handleError(c, errors.New("El archivo "+fileHeader.Filename+" es demasiado grande. El tamaño máximo permitido es de 5 MB."), http.StatusBadRequest)
			return
		}

		// Crear un nombre de archivo único
		extension := filepath.Ext(fileHeader.Filename)
		nombreArchivo := strings.ToLower(UID + "-" + req.Email + "-" + utils.GenerarContraseña(12) + extension)
		filePath := filepath.Join(mascotaDir, nombreArchivo)

		// Guardar el archivo en el directorio de la mascota
		if err := c.SaveUploadedFile(fileHeader, filePath); err != nil {
			handleError(c, err, http.StatusInternalServerError)
			return
		}
		log.Println("Imagen guardada en:", filePath)
	}

	// Crear la mascota
	mascota := models.Mascotas{
		UID:               UID,
		NombreM:           req.NombreM,
		Nombre:            req.Nombre,
		Email:             req.Email,
		Especie:           req.Especie,
		Raza:              req.Raza,
		Sexo:              req.Sexo,
		Talla:             req.Talla,
		Pedigree:          req.Pedigree,
		RasgosEspecificos: req.RasgosEspecificos,
		FechaNacimiento:   req.FechaNacimiento,
		Vacunacion:        vacunacionInt,
		UltimaVezVisto:    ultimaVezVisto,
		Caracteristicas:   req.Caracteristicas,
		Recomendaciones:   req.Recomendaciones,
		CondicionMedica:   req.CondicionMedica,
		Extraviado:        false,
		RutaImagen:        mascotaDir,
		DeletedAt:         gorm.DeletedAt{},
	}

	// Insertar la nueva mascota en la base de datos
	if err := setup.DB.Create(&mascota).Error; err != nil {
		log.Println("Error al insertar la mascota en la base de datos:", err)
		// Limpiar los archivos en caso de error
		os.RemoveAll(mascotaDir)
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	log.Println("Mascota insertada con éxito:", mascota)
	c.JSON(http.StatusOK, gin.H{"mascota": mascota})
}

// Función que verifica si el UID existe en las tablas `tags` y `mascotas`
func verificarUIDUnico(UID string) bool {
	// Verificar si el UID existe en la tabla `tags`
	var tagExistente models.Tag
	if err := setup.DB.Where("UID = ?", UID).First(&tagExistente).Error; err == nil {
		// Si el UID existe en la tabla `tags`, devolver false
		return false
	}

	// Verificar si el UID existe en la tabla `mascotas`
	var mascotaExistente models.Mascotas
	if err := setup.DB.Where("UID = ?", UID).First(&mascotaExistente).Error; err == nil {
		// Si el UID existe en la tabla `mascotas`, devolver false
		return false
	}

	// Si el UID no existe en ninguna de las dos tablas, devolver true
	return true
}

func AgregarImagen(c *gin.Context) {
	var req models.ImagenRequest

	// Obtener los datos de la solicitud
	if err := c.ShouldBind(&req); err != nil {
		handleError(c, err, http.StatusBadRequest)
		return
	}

	// Verificar que la mascota existe por UID
	if !uidExists(req.UID) {
		handleError(c, errors.New("La mascota con el UID proporcionado no existe"), http.StatusBadRequest)
		return
	}

	// Obtener el directorio de la mascota
	mascotaDir := filepath.Join(uploadBaseDir, req.UID)
	if _, err := os.Stat(mascotaDir); os.IsNotExist(err) {
		handleError(c, errors.New("El directorio de la mascota no existe"), http.StatusBadRequest)
		return
	}

	// Verificar el número actual de archivos en el directorio de la mascota
	files, err := os.ReadDir(mascotaDir)
	if err != nil {
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	// Contar los archivos existentes (solo imágenes)
	validImageExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp"}
	var existingImagesCount int
	for _, file := range files {
		if !file.IsDir() {
			extension := filepath.Ext(file.Name())
			for _, validExt := range validImageExtensions {
				if strings.EqualFold(extension, validExt) {
					existingImagesCount++
					break
				}
			}
		}
	}

	// Verificar si ya se han alcanzado los 5 archivos
	if existingImagesCount >= maxFiles {
		handleError(c, errors.New("Ya se han alcanzado el número máximo de 5 archivos"), http.StatusBadRequest)
		return
	}

	// Validar el número de archivos enviados
	if len(req.Files) != 1 {
		handleError(c, errors.New("Se debe enviar solo una imagen"), http.StatusBadRequest)
		return
	}

	// Procesar el archivo
	fileHeader := req.Files[0]
	log.Printf("Recibiendo archivo: %s (tamaño: %d bytes)", fileHeader.Filename, fileHeader.Size)

	// Validar el tamaño del archivo
	if fileHeader.Size > maxFileSize {
		handleError(c, errors.New("El archivo "+fileHeader.Filename+" es demasiado grande. El tamaño máximo permitido es de 5 MB."), http.StatusBadRequest)
		return
	}

	// Validar extensión del archivo
	extension := strings.ToLower(filepath.Ext(fileHeader.Filename))
	isValidExtension := false
	for _, validExt := range validImageExtensions {
		if extension == validExt {
			isValidExtension = true
			break
		}
	}

	if !isValidExtension {
		handleError(c, errors.New("El archivo debe ser una imagen con una extensión válida (.jpg, .jpeg, .png, .gif, .bmp, .webp)"), http.StatusBadRequest)
		return
	}

	// Crear un nombre único para la imagen
	nombreArchivo := strings.ToLower(req.UID + "-" + req.Email + "-" + utils.GenerarContraseña(12) + extension)
	filePath := filepath.Join(mascotaDir, nombreArchivo)

	// Guardar el archivo
	if err := c.SaveUploadedFile(fileHeader, filePath); err != nil {
		handleError(c, err, http.StatusInternalServerError)
		return
	}
	log.Println("Imagen guardada en:", filePath)

	// Opcional: Agregar la imagen a la base de datos si es necesario (esto depende de si deseas registrar la imagen en la DB o no)
	// Para este ejemplo, no estamos agregando ninguna entrada en la base de datos, solo se guarda en el sistema de archivos.

	c.JSON(http.StatusOK, gin.H{
		"message": "Imagen agregada con éxito",
		"file":    filePath,
	})
}

func ServeImages(c *gin.Context) {
	uid := c.Param("uid")
	log.Printf("Request received for UID: %s", uid)
	mascotaDir := filepath.Join(uploadBaseDir, uid)

	files, err := os.ReadDir(mascotaDir)
	if err != nil {
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	validImageExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp"}
	var imageUrls []string
	for _, file := range files {
		if !file.IsDir() {
			extension := filepath.Ext(file.Name())
			for _, validExt := range validImageExtensions {
				if strings.EqualFold(extension, validExt) {
					imageUrl := fmt.Sprintf("http://%s/imgs/%s/%s", c.Request.Host, uid, file.Name())
					imageUrls = append(imageUrls, imageUrl)
					break
				}
			}
		}
	}

	if len(imageUrls) == 0 {
		handleError(c, errors.New("No hay archivos de imagen para mostrar"), http.StatusNotFound)
		return
	}

	c.JSON(http.StatusOK, gin.H{"files": imageUrls})
}

func ServeImage(c *gin.Context) {
	uid := c.Param("uid")
	imageName := c.Param("imageName")
	imagePath := filepath.Join(uploadBaseDir, uid, imageName)

	// Verificar si el archivo existe antes de enviarlo
	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		handleError(c, errors.New("La imagen no existe"), http.StatusNotFound)
		return
	}

	c.File(imagePath) // Envía el archivo de imagen al cliente
}

func AgregarArchivosHistorialClinico(c *gin.Context) {
	var req models.MascotaHistorialRequest

	// Bindear los datos de la solicitud (archivos y UID)
	if err := c.ShouldBind(&req); err != nil {
		handleError(c, err, http.StatusBadRequest)
		return
	}

	// Verificar que la mascota exista en la base de datos usando el UID
	var mascota models.Mascotas
	if err := setup.DB.Where("uid = ?", req.UID).First(&mascota).Error; err != nil {
		handleError(c, errors.New("La mascota no existe"), http.StatusBadRequest)
		return
	}

	// Crear el directorio para el historial clínico de la mascota
	mascotaHistorialDir := filepath.Join(uploadBaseDir, req.UID+"-HistorialClinico")
	if err := os.MkdirAll(mascotaHistorialDir, os.ModePerm); err != nil {
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	// Verificar que no se exceda el número máximo de archivos
	if len(req.Files) > maxFiles {
		handleError(c, errors.New("Se permite un máximo de 5 archivos"), http.StatusBadRequest)
		return
	}

	// Validar y guardar cada archivo
	var archivosGuardados []string
	for _, fileHeader := range req.Files {
		// Validar que el tamaño del archivo no supere el máximo permitido
		if fileHeader.Size > maxFileSize {
			handleError(c, errors.New("El archivo "+fileHeader.Filename+" es demasiado grande. El tamaño máximo permitido es de 5 MB."), http.StatusBadRequest)
			return
		}

		// Crear un nombre de archivo único
		extension := filepath.Ext(fileHeader.Filename)
		nombreArchivo := strings.ToLower(mascota.NombreM + "-" + req.Nombre + "-" + time.Now().Format("02-01-2006") + extension)
		filePath := filepath.Join(mascotaHistorialDir, nombreArchivo)

		// Guardar el archivo en el directorio de historial clínico
		if err := c.SaveUploadedFile(fileHeader, filePath); err != nil {
			handleError(c, err, http.StatusInternalServerError)
			return
		}
		log.Println("Archivo de historial guardado en:", filePath)

		// Agregar el nombre del archivo al arreglo
		archivosGuardados = append(archivosGuardados, nombreArchivo)
	}

	// Guardar solo el directorio raíz en la base de datos, no las rutas de los archivos individuales
	historialClinicoDir := mascotaHistorialDir // Guardamos solo el directorio raíz

	// Actualizar el campo HistorialClinico de la mascota con la ruta del directorio
	if err := setup.DB.Model(&mascota).Where("uid = ?", req.UID).Update("HistorialClinico", historialClinicoDir).Error; err != nil {
		log.Println("Error al actualizar el historial clínico de la mascota:", err)
		// Limpiar los archivos si hubo un error al actualizar la base de datos
		for _, filePath := range archivosGuardados {
			os.Remove(filepath.Join(mascotaHistorialDir, filePath))
		}
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	log.Println("Historial clínico actualizado con éxito para la mascota:", mascota.UID)
	c.JSON(http.StatusOK, gin.H{"mascota": mascota})
}

func ServeHistorialClinico(c *gin.Context) {
	uid := c.Param("uid")
	log.Printf("Request received for UID: %s", uid)

	// Definir el directorio donde se encuentran los archivos del historial clínico
	mascotaDir := filepath.Join(uploadBaseDir, uid+"-HistorialClinico")

	// Leer los archivos del directorio
	files, err := os.ReadDir(mascotaDir)
	if err != nil {
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	// Lista de extensiones válidas para los archivos (ahora incluye documentos y otros tipos)
	validExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp", ".pdf", ".txt", ".docx", ".xlsx", ".csv", ".pptx", ".zip"}
	var fileUrls []string

	// Iterar sobre los archivos del directorio
	for _, file := range files {
		if !file.IsDir() {
			// Obtener la extensión del archivo
			extension := filepath.Ext(file.Name())
			for _, validExt := range validExtensions {
				// Comparar la extensión en minúsculas
				if strings.EqualFold(extension, validExt) {
					// Construir la URL para el archivo
					fileUrl := fmt.Sprintf("http://%s/mascotas/historial/%s-HistorialClinico/%s", c.Request.Host, uid, file.Name())
					fileUrls = append(fileUrls, fileUrl)
					break
				}
			}
		}
	}

	// Si no se encontraron archivos válidos, responder con un error
	if len(fileUrls) == 0 {
		handleError(c, errors.New("No hay archivos válidos para mostrar en el historial clínico"), http.StatusNotFound)
		return
	}

	// Enviar la lista de URLs de los archivos válidos
	c.JSON(http.StatusOK, gin.H{"fileUrls": fileUrls})
}

type EliminarImagenRequest struct {
	UID       string `json:"uid"`
	ImageName string `json:"imageName"`
}

func EliminarImagen(c *gin.Context) {
	// Parsear los parámetros del cuerpo de la solicitud
	var req EliminarImagenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, errors.New("Parámetros no válidos"), http.StatusBadRequest)
		return
	}

	// Obtener los parámetros del cuerpo JSON
	uid := req.UID
	imageName := req.ImageName
	mascotaDir := filepath.Join(uploadBaseDir, uid)

	// Comprobar si la mascota existe
	var mascota models.Mascotas
	if err := setup.DB.Where("uid = ?", uid).First(&mascota).Error; err != nil {
		handleError(c, errors.New("Mascota no encontrada"), http.StatusNotFound)
		return
	}

	// Construir la ruta completa de la imagen
	imagePath := filepath.Join(mascotaDir, imageName)

	// Verificar si la imagen existe en el sistema de archivos
	if _, err := os.Stat(imagePath); os.IsNotExist(err) {
		handleError(c, errors.New("La imagen no existe"), http.StatusNotFound)
		return
	}

	// Eliminar la imagen del sistema de archivos
	if err := os.Remove(imagePath); err != nil {
		handleError(c, err, http.StatusInternalServerError)
		return
	}

	// Aquí puedes agregar lógica para actualizar la base de datos si es necesario.
	// Por ejemplo, si tienes una columna para imágenes, puedes eliminarla o actualizarla.

	log.Println("Imagen eliminada correctamente:", imagePath)
	c.JSON(http.StatusOK, gin.H{"message": "Imagen eliminada correctamente"})
}

func ActualizarUIDMascota(c *gin.Context) {
	var req struct {
		OldUID string `json:"OldUID"`
		NewUID string `json:"NewUID"`
	}

	// Bind JSON to the request struct
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, err, http.StatusBadRequest)
		return
	}

	// Verificar si el UID actual existe
	var mascotaExistente models.Mascotas
	if err := setup.DB.Where("uid = ?", req.OldUID).First(&mascotaExistente).Error; err != nil {
		handleError(c, errors.New("No se encontró la mascota con el UID actual"), http.StatusBadRequest)
		return
	}
	log.Println("Mascota existente encontrada:", mascotaExistente)

	// Verificar si el nuevo UID ya existe
	var mascotaConNuevoUID models.Mascotas
	if err := setup.DB.Where("uid = ?", req.NewUID).First(&mascotaConNuevoUID).Error; err == nil {
		handleError(c, errors.New("El nuevo UID ya está en uso por otra mascota"), http.StatusBadRequest)
		return
	}
	log.Println("Nuevo UID verificado, no está en uso por otra mascota.")

	var tag models.Tag
	if err := setup.DB.Where("uid = ?", req.NewUID).First(&tag).Error; err != nil {
		handleError(c, errors.New("El nuevo UID no existe en la tabla de tags"), http.StatusBadRequest)
		return
	}
	log.Println("Nuevo UID existe en la tabla Tag.")

	// Actualizar el UID de la mascota en la base de datos
	mascotaExistente.UID = req.NewUID
	if err := setup.DB.Model(&mascotaExistente).Where("UID = ?", req.OldUID).Update("UID", req.NewUID).Error; err != nil {
		handleError(c, err, http.StatusInternalServerError)
		return
	}
	log.Println("UID actualizado con éxito en la base de datos:", mascotaExistente)

	// Definir las extensiones válidas
	validFileExtensions := []string{".pdf", ".jpg", ".jpeg", ".png", ".docx", ".xlsx", ".txt"}
	validImageExtensions := []string{".jpg", ".jpeg", ".png", ".gif", ".bmp", ".webp"}

	// 1. Actualizar los archivos de Historial Clínico
	oldHistorialDir := filepath.Join(uploadBaseDir, req.OldUID+"-HistorialClinico")
	log.Println("Verificando existencia de historial clínico para el UID:", oldHistorialDir)

	// Declarar newHistorialDir fuera del bloque
	var newHistorialDir string

	// Verificar si el directorio de historial clínico existe
	if _, err := os.Stat(oldHistorialDir); os.IsNotExist(err) {
		log.Println("El directorio de historial clínico no existe. Continuando con el siguiente paso.")
	} else {
		// Si el directorio existe, proceder con el renombramiento
		newHistorialDir = filepath.Join(uploadBaseDir, req.NewUID+"-HistorialClinico")
		if oldHistorialDir != newHistorialDir {
			log.Println("Renombrando historial clínico a nuevo directorio:", newHistorialDir)

			// Renombrar el directorio de historial clínico
			if err := os.Rename(oldHistorialDir, newHistorialDir); err != nil {
				handleError(c, err, http.StatusInternalServerError)
				return
			}

			// Renombrar archivos dentro del directorio de historial clínico
			files, err := os.ReadDir(newHistorialDir)
			if err != nil {
				handleError(c, err, http.StatusInternalServerError)
				return
			}

			var renamedFiles []string
			for _, file := range files {
				if !file.IsDir() {
					extension := filepath.Ext(file.Name())
					isValidExtension := false
					for _, validExt := range validFileExtensions {
						if strings.EqualFold(extension, validExt) {
							isValidExtension = true
							break
						}
					}

					if isValidExtension {
						oldFilePath := filepath.Join(newHistorialDir, file.Name())
						newFileName := req.NewUID + "-" + file.Name()[len(req.OldUID)+1:]
						newFilePath := filepath.Join(newHistorialDir, newFileName)

						log.Println("Renombrando archivo de historial clínico:", oldFilePath, "a", newFilePath)
						if err := os.Rename(oldFilePath, newFilePath); err != nil {
							handleError(c, err, http.StatusInternalServerError)
							return
						}

						renamedFiles = append(renamedFiles, newFileName)
					}
				}
			}

			// Actualizar la ruta del historial clínico en la base de datos
			if err := setup.DB.Model(&mascotaExistente).Where("uid = ?", req.NewUID).Update("HistorialClinico", newHistorialDir).Error; err != nil {
				handleError(c, err, http.StatusInternalServerError)
				return
			}
			log.Println("Historial clínico actualizado con éxito:", newHistorialDir)
		}
	}

	// 2. Actualizar las imágenes
	oldMascotaDir := filepath.Join(uploadBaseDir, req.OldUID)
	log.Println("Verificando existencia de imágenes para el UID:", oldMascotaDir)

	// Verificar si el directorio de imágenes existe
	if _, err := os.Stat(oldMascotaDir); os.IsNotExist(err) {
		log.Println("El directorio de imágenes no existe. Continuando con el siguiente paso.")
	} else {
		// Si el directorio existe, proceder con el renombramiento
		newMascotaDir := filepath.Join(uploadBaseDir, req.NewUID)
		if oldMascotaDir != newMascotaDir {
			log.Println("Renombrando imágenes a nuevo directorio:", newMascotaDir)

			// Renombrar el directorio de imágenes
			if err := os.Rename(oldMascotaDir, newMascotaDir); err != nil {
				handleError(c, err, http.StatusInternalServerError)
				return
			}

			// Renombrar archivos dentro del directorio de imágenes
			files, err := os.ReadDir(newMascotaDir)
			if err != nil {
				handleError(c, err, http.StatusInternalServerError)
				return
			}

			for _, file := range files {
				if !file.IsDir() {
					extension := filepath.Ext(file.Name())
					for _, validExt := range validImageExtensions {
						if strings.EqualFold(extension, validExt) {
							oldFilePath := filepath.Join(newMascotaDir, file.Name())
							newFileName := req.NewUID + "-" + file.Name()[len(req.OldUID)+1:]
							newFilePath := filepath.Join(newMascotaDir, newFileName)

							log.Println("Renombrando imagen:", oldFilePath, "a", newFilePath)
							if err := os.Rename(oldFilePath, newFilePath); err != nil {
								handleError(c, err, http.StatusInternalServerError)
								return
							}

							log.Println("Imagen renombrada exitosamente:", newFilePath)
							break
						}
					}
				}
			}

			// Actualizar la ruta de las imágenes en la base de datos
			if err := setup.DB.Model(&mascotaExistente).Where("uid = ?", req.NewUID).Update("RutaImagen", newMascotaDir).Error; err != nil {
				handleError(c, err, http.StatusInternalServerError)
				return
			}

			log.Println("Ruta de las imágenes actualizada con éxito:", newMascotaDir)
		}
	}

	// Responder con el éxito de la operación
	c.JSON(http.StatusOK, gin.H{
		"message":         "UID y rutas actualizados con éxito",
		"mascota":         mascotaExistente,
		"newHistorialDir": newHistorialDir, // this can be nil if not used
		"newMascotaDir":   oldMascotaDir,
	})
}
