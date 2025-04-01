package basededatos

import (
	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetColumn obtiene los emails de los usuarios que son Veterinario y SuperUsuario
func GetUsers(c *gin.Context) {
	var usuarios []models.Usuario // Cambiado a Usuario

	if err := setup.DB.Where("usertype IN ?", []string{"Cliente"}).Find(&usuarios).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, usuarios) // Responder con la lista de usuarios
}

func GetSuperusers(c *gin.Context) {
	var usuarios []models.Usuario // Cambiado a Usuario

	if err := setup.DB.Where("usertype IN ?", []string{"SuperUsuario"}).Find(&usuarios).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, usuarios) // Responder con la lista de usuarios
}

func GetMedVets(c *gin.Context) {
	var usuarios []models.Veterinarios // Cambiado a Usuario

	if err := setup.DB.Find(&usuarios).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, usuarios) // Responder con la lista de usuarios
}

func GetVets(c *gin.Context) {
	var usuarios []models.Veterinarias // Cambiado a Usuario

	// Agregar condición para filtrar solo las veterinarias con Status = true
	if err := setup.DB.Where("status = ?", true).Find(&usuarios).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, usuarios) // Responder con la lista filtrada de usuarios
}

func GetVetsList(c *gin.Context) {
	var usuarios []models.Veterinarias // Cambiado a Usuario

	// Agregar condición para filtrar solo las veterinarias con Status = true
	if err := setup.DB.Find(&usuarios).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, usuarios) // Responder con la lista filtrada de usuarios
}

func GetUsersVet(c *gin.Context) {
	var requestBody struct {
		UIDVets string `json:"UIDVets"` // Definimos un campo para UIDVets
	}

	// Leer el cuerpo JSON de la solicitud
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		// Si hay un error al parsear el JSON, responder con error
		c.JSON(http.StatusBadRequest, gin.H{"error": "Solicitud incorrecta, UIDVets es requerido"})
		return
	}

	UIDVets := requestBody.UIDVets // Obtener el valor de UIDVets del cuerpo JSON

	// Imprimir el valor de UIDVets para depuración
	fmt.Println("UIDVets recibido:", UIDVets)

	if UIDVets == "" {
		// Si UIDVets está vacío, devolver un error
		c.JSON(http.StatusBadRequest, gin.H{"error": "UIDVets es requerido"})
		return
	}

	var usuarios []models.Veterinarios // Cambiado a Usuario

	// Realizar la consulta en la base de datos con UIDVets
	fmt.Println("Consultando usuarios de tipo 'Veterinario' con UIDVets:", UIDVets)

	if err := setup.DB.Where("UIDVets = ? AND Status != ?", UIDVets, 2).Find(&usuarios).Error; err != nil {
		// Si ocurre un error en la consulta a la base de datos, devolverlo
		fmt.Println("Error al realizar la consulta:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Imprimir cuántos usuarios se encontraron para depuración
	fmt.Printf("Usuarios encontrados: %d\n", len(usuarios))

	// Responder con la lista de usuarios encontrados
	c.JSON(http.StatusOK, usuarios)
}

func BuscarUsuarioHandler(c *gin.Context) {
	var request models.BuscarMascotasRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	var usuario models.Usuario
	// Primero buscar al usuario en la tabla 'usuarios'
	if err := setup.DB.Where("email = ?", request.Email).First(&usuario).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Si no lo encuentra en 'usuarios', buscar en 'UsuariosSinPiimtag'
			var usuarioSinPiimtag models.UsuariosNoPiimtag
			if err := setup.DB.Where("email = ?", request.Email).First(&usuarioSinPiimtag).Error; err != nil {
				// Si tampoco se encuentra en 'UsuariosSinPiimtag'
				c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
				return
			}

			// Si lo encuentra en 'UsuariosSinPiimtag'
			response := models.UsuarioResponse{
				Nombre: usuarioSinPiimtag.Nombre,
			}

			c.JSON(http.StatusOK, response)
			return
		}
		// Si ocurre un error diferente al no encontrar el usuario en 'usuarios'
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al buscar usuario"})
		return
	}

	// Si lo encuentra en 'usuarios'
	response := models.UsuarioResponse{
		Nombre: usuario.Nombre,
	}

	c.JSON(http.StatusOK, response)
}

func BuscarPetNameHandler(c *gin.Context) {
	var request models.BuscarMascotaNameRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	var mascota models.Mascotas
	// Busca al usuario por su correo electrónico
	if err := setup.DB.Where("email = ? AND NombreM = ?", request.Email, request.NombreM).First(&mascota).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
		return
	}

	// Crear una respuesta con solo el nombre del usuario
	response := models.UidRequest{
		Uid: mascota.UID,
	}

	c.JSON(http.StatusOK, response)
}

func BuscarVetNameHandler(c *gin.Context) {
	var request struct {
		UIDVets string `json:"UIDVets" binding:"required"` // UIDVets es obligatorio
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	var Veterinaria models.Veterinarias
	// Busca al usuario por su correo electrónico
	if err := setup.DB.Where("UIDVets = ? ", request.UIDVets).First(&Veterinaria).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
		return
	}

	// Crear una respuesta con solo el nombre del usuario
	response := models.NameResponse{
		Nombre: Veterinaria.Nombre,
	}

	c.JSON(http.StatusOK, response)
}

func BuscarEmailMascota(uid string) (string, error) {
	var mascota models.Mascotas

	// Buscar la mascota por UID
	if err := setup.DB.Where("UID = ?", uid).First(&mascota).Error; err != nil {
		// Retorna error si no se encuentra o hay algún problema
		return "", err
	}

	// Retorna el email de la mascota encontrado
	return mascota.Email, nil
}

func BuscarVetsHandler(c *gin.Context) {
	// Obtener todas las veterinarias cuyo Status sea 1
	var veterinarias []models.Veterinarias

	// Filtrar por Status = 1
	if err := setup.DB.Where("status = ?", 1).Find(&veterinarias).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener veterinarias"})
		return
	}

	// Responder con el listado de veterinarias filtradas
	log.Printf("Veterinarias obtenidas: %v", veterinarias)
	c.JSON(http.StatusOK, veterinarias)
}

func GetCompras(c *gin.Context) {
	var Compras []models.Placas // Cambiado a Usuario

	// Agregar condición para filtrar solo las veterinarias con Status = true
	if err := setup.DB.Find(&Compras).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, Compras) // Responder con la lista filtrada de usuarios
}

func GetCompra(c *gin.Context) {
	var compras []models.Placas // Cambiado a Placas (o Usuario según el caso)

	// Estructura para recibir el JSON con el campo 'codigo'
	var requestData struct {
		Codigo string `json:"codigo"`
	}

	// Bind JSON del cuerpo de la solicitud a la estructura requestData
	if err := c.ShouldBindJSON(&requestData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON data"})
		return
	}

	// Filtrar por el 'codigo' recibido
	if err := setup.DB.Where("codigo = ?", requestData.Codigo).Find(&compras).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se encuentran registros, devolver mensaje de error
	if len(compras) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "No se encontraron registros con el código especificado"})
		return
	}

	// Responder con los registros encontrados
	c.JSON(http.StatusOK, compras)
}
