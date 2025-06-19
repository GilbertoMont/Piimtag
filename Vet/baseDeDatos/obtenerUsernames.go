package basededatos

import (
	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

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

func GetStatistics(c *gin.Context) {
	var countClientes int64
	var countMascotas int64
	var countVeterinariasActivas int64
	var countDistribuidoresActivos int64

	var veterinariasPorEstado []struct {
		Estado string `json:"estado"`
		Total  int    `json:"total"`
	}
	var distribuidoresPorEstado []struct {
		Estado string `json:"estado"`
		Total  int    `json:"total"`
	}

	var estadosVeterinarias []string
	var estadosDistribuidores []string

	// Contar clientes activos
	if err := setup.DB.Model(&models.Usuario{}).
		Where("usertype = ? AND status = ?", "Cliente", 1).
		Count(&countClientes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al contar clientes: " + err.Error()})
		return
	}

	// Contar mascotas
	if err := setup.DB.Model(&models.Mascotas{}).Count(&countMascotas).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al contar mascotas: " + err.Error()})
		return
	}

	// Contar veterinarias activas
	if err := setup.DB.Model(&models.Veterinarias{}).
		Where("status = ?", 1).
		Count(&countVeterinariasActivas).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al contar veterinarias: " + err.Error()})
		return
	}

	// Contar distribuidores activos
	if err := setup.DB.Model(&models.Distribuidores{}).
		Where("status = ?", 1).
		Count(&countDistribuidoresActivos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al contar distribuidores: " + err.Error()})
		return
	}

	// Veterinarias por estado
	if err := setup.DB.Model(&models.Veterinarias{}).
		Where("status = ?", 1).
		Select("estado, COUNT(*) as total").
		Group("estado").
		Scan(&veterinariasPorEstado).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error agrupando veterinarias: " + err.Error()})
		return
	}

	// Distribuidores por estado
	if err := setup.DB.Model(&models.Distribuidores{}).
		Where("status = ?", 1).
		Select("estado, COUNT(*) as total").
		Group("estado").
		Scan(&distribuidoresPorEstado).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error agrupando distribuidores: " + err.Error()})
		return
	}

	// Obtener estados únicos
	if err := setup.DB.Model(&models.Veterinarias{}).
		Where("status = ?", 1).
		Distinct().Pluck("estado", &estadosVeterinarias).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error obteniendo estados de veterinarias: " + err.Error()})
		return
	}

	if err := setup.DB.Model(&models.Distribuidores{}).
		Where("status = ?", 1).
		Distinct().Pluck("estado", &estadosDistribuidores).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error obteniendo estados de distribuidores: " + err.Error()})
		return
	}

	// Unificar estados sin duplicados
	estadoSet := make(map[string]bool)
	for _, estado := range estadosVeterinarias {
		estadoSet[estado] = true
	}
	for _, estado := range estadosDistribuidores {
		estadoSet[estado] = true
	}

	var estadosUnicos []string
	for estado := range estadoSet {
		estadosUnicos = append(estadosUnicos, estado)
	}

	// Respuesta final
	c.JSON(http.StatusOK, gin.H{
		"totalClientesActivos":       countClientes,
		"totalMascotas":              countMascotas,
		"totalVeterinariasActivas":   countVeterinariasActivas,
		"totalDistribuidoresActivos": countDistribuidoresActivos,
		"veterinariasPorEstado":      veterinariasPorEstado,
		"distribuidoresPorEstado":    distribuidoresPorEstado,
		"estadosConPresencia":        estadosUnicos,
	})
}

func GetUsersbyDate(c *gin.Context) {
	type DailyCount struct {
		Date  time.Time `json:"date"`
		Count int       `json:"count"`
	}

	daysParam := c.DefaultQuery("dias", "7")
	days, err := strconv.Atoi(daysParam)
	if err != nil || days <= 0 {
		days = 7
	}

	startDate := time.Now().AddDate(0, 0, -days).Truncate(24 * time.Hour)

	// Consulta los datos existentes
	var results []DailyCount
	if err := setup.DB.
		Model(&models.Usuario{}).
		Select("DATE(CreatedAt) as date, COUNT(*) as count").
		Where("usertype = ? AND CreatedAt >= ?", "Cliente", startDate).
		Group("DATE(CreatedAt)").
		Order("date ASC").
		Scan(&results).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Crear un mapa de fechas -> conteo
	countMap := make(map[string]int)
	for _, r := range results {
		countMap[r.Date.Format("2006-01-02")] = r.Count
	}

	// Completar con días faltantes
	var filledResults []DailyCount
	for i := 0; i <= days; i++ {
		date := startDate.AddDate(0, 0, i)
		dateStr := date.Format("2006-01-02")
		count := countMap[dateStr]
		filledResults = append(filledResults, DailyCount{
			Date:  date,
			Count: count,
		})
	}

	c.JSON(http.StatusOK, filledResults)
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
	var veterinarias []models.Veterinarias
	var distribuidores []models.Distribuidores

	// Buscar veterinarias con status = true
	if err := setup.DB.Where("status = ?", true).Find(&veterinarias).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener veterinarias: " + err.Error()})
		return
	}

	// Buscar distribuidores con status = true
	if err := setup.DB.Where("status = ?", true).Find(&distribuidores).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener distribuidores: " + err.Error()})
		return
	}

	// Devolver ambas listas en la respuesta
	c.JSON(http.StatusOK, gin.H{
		"veterinarias":   veterinarias,
		"distribuidores": distribuidores,
	})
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
		Email:  Veterinaria.Email,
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

func BuscarDistHandler(c *gin.Context) {
	// Obtener todos los distribuidores sin filtrar por status
	var distribuidores []models.Distribuidores

	if err := setup.DB.Find(&distribuidores).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener distribuidores"})
		return
	}

	// Responder con el listado de distribuidores
	log.Printf("Distribuidores obtenidos: %v", distribuidores)
	c.JSON(http.StatusOK, distribuidores)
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
	var compra models.Placas // o el modelo que corresponda

	// Estructura para recibir el JSON con el campo 'codigo'
	var requestData struct {
		Codigo string `json:"codigo"`
	}

	// Bind JSON del cuerpo de la solicitud a la estructura requestData
	if err := c.ShouldBindJSON(&requestData); err != nil {
		log.Println("Error al hacer BindJSON:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON data"})
		return
	}

	log.Println("Código recibido para consulta:", requestData.Codigo)

	// Filtrar por el 'codigo' recibido
	if err := setup.DB.Where("codigo = ?", requestData.Codigo).First(&compra).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "No se encontraron registros con el código especificado"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	// Verificar si ya fue canjeado
	if compra.Status {
		log.Println("El código ya fue canjeado:", requestData.Codigo)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Este código de compra ya fue canjeado"})
		return
	}

	// Respuesta exitosa
	log.Println(compra)
	c.JSON(http.StatusOK, []models.Placas{compra})
}
