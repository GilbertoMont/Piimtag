package basededatos

import (
	"net/http"
	"strconv"
	"time"

	models "Vet-Unificado/Vet/Models" // Ajusta según la ruta de tus modelos
	setup "Vet-Unificado/Vet/Setup"   // Ajusta según la ruta de configuración de tu base de datos

	"github.com/gin-gonic/gin"
)

// BuscarMascotasHandler maneja la solicitud para buscar mascotas por nombre de usuario
func BuscarMascotasHandler(c *gin.Context) {
	var request models.BuscarMascotasRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	var usuario models.Usuario
	// Primero, intentamos buscar el usuario en la tabla `Usuario`
	if err := setup.DB.Where("email = ?", request.Email).First(&usuario).Error; err != nil {
		// Si no lo encontramos en la tabla `Usuario`, buscamos en `UsuariosNoPiimtag`
		var usuarioNoPiimtag models.UsuariosNoPiimtag
		if err := setup.DB.Where("email = ?", request.Email).First(&usuarioNoPiimtag).Error; err != nil {
			// Si tampoco lo encontramos en `UsuariosNoPiimtag`, respondemos con un error
			c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
			return
		}
		// Si encontramos el usuario en `UsuariosNoPiimtag`, lo mapeamos a la estructura `Usuario`
		usuario = models.Usuario{
			Email:     usuarioNoPiimtag.Email,
			Nombre:    usuarioNoPiimtag.Nombre,
			Direccion: usuarioNoPiimtag.Direccion,
			Telefono:  usuarioNoPiimtag.Telefono,
			// Asignar valores por defecto o vacíos a los campos que no están en `UsuariosNoPiimtag`
			Municipio:       new(string),
			Estado:          new(string),
			UserType:        "",
			StatusEmail:     false,
			StatusTelefono:  false,
			StatusDireccion: false,
			FotoPerfil:      "",
		}
	}

	// Ahora buscamos las mascotas asociadas al usuario (ya sea de `Usuario` o `UsuariosNoPiimtag`)
	var mascotas []models.Mascotas
	if err := setup.DB.Where("email = ?", usuario.Email).Find(&mascotas).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Si no se encuentran mascotas, devolvemos una respuesta vacía con código 200
	if len(mascotas) == 0 {
		// No es necesario hacer nada, simplemente devolvemos un 200 OK sin contenido
		c.JSON(http.StatusOK, []models.MascotaResponse{})
		return
	}

	// Preparamos las respuestas con la información de las mascotas
	var respuestas []models.MascotaResponse
	for _, m := range mascotas {
		respuestas = append(respuestas, models.MascotaResponse{
			Nombre:          m.NombreM,
			UID:             m.UID,
			Especie:         m.Especie,
			Raza:            m.Raza,
			FechaNacimiento: m.FechaNacimiento,
			Extraviado:      m.Extraviado,
			RutaImagen:      m.RutaImagen,
		})
	}

	// Respondemos con la lista de mascotas encontradas (vacía si no hay)
	c.JSON(http.StatusOK, respuestas)
}

func BuscarMascotasPiimtagHandler(c *gin.Context) {
	var request models.BuscarMascotasRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", request.Email).First(&usuario).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	var mascotas []models.Mascotas
	// Busca mascotas asociadas al usuario por su nombre
	if err := setup.DB.Where("email = ?", usuario.Email).Find(&mascotas).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var respuestas []models.MascotaResponse
	for _, m := range mascotas {
		// Verificar si el UID de la mascota existe en la tabla tags
		var tag models.Tag
		if err := setup.DB.Where("uid = ?", m.UID).First(&tag).Error; err == nil {
			// Si el UID existe en la tabla tags, agregar la mascota al array de respuestas
			respuestas = append(respuestas, models.MascotaResponse{
				Nombre:          m.NombreM,
				UID:             m.UID,
				Especie:         m.Especie,
				Raza:            m.Raza,
				FechaNacimiento: m.FechaNacimiento,
				Extraviado:      m.Extraviado,
				RutaImagen:      m.RutaImagen,
			})
		}
	}

	// Si no se encuentran mascotas con el UID en tags, responder con una lista vacía
	if len(respuestas) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "No se encontraron mascotas con el UID en tags"})
		return
	}

	c.JSON(http.StatusOK, respuestas)
}

func BuscarMascotasSinPiimtagHandler(c *gin.Context) {
	var request models.BuscarMascotasRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", request.Email).First(&usuario).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario no encontrado"})
		return
	}

	var mascotas []models.Mascotas
	// Busca mascotas asociadas al usuario por su nombre
	if err := setup.DB.Where("email = ?", usuario.Email).Find(&mascotas).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var respuestas []models.MascotaResponse
	for _, m := range mascotas {
		// Verificar si el UID de la mascota existe en la tabla tags
		var tag models.Tag
		if err := setup.DB.Where("uid = ?", m.UID).First(&tag).Error; err != nil { // Cambié la condición aquí
			// Si el UID no existe en la tabla tags, agregar la mascota al array de respuestas
			respuestas = append(respuestas, models.MascotaResponse{
				Nombre:          m.NombreM,
				UID:             m.UID,
				Especie:         m.Especie,
				Raza:            m.Raza,
				FechaNacimiento: m.FechaNacimiento,
				Extraviado:      m.Extraviado,
				RutaImagen:      m.RutaImagen,
			})
		}
	}

	// Si no se encuentran mascotas con el UID en tags, responder con una lista vacía
	if len(respuestas) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "No se encontraron mascotas con el UID en tags"})
		return
	}

	c.JSON(http.StatusOK, respuestas)
}

func GetMascotasByDate(c *gin.Context) {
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

	// Consulta los datos existentes de mascotas
	var results []DailyCount
	if err := setup.DB.
		Model(&models.Mascotas{}).
		Select("DATE(CreatedAt) as date, COUNT(*) as count").
		Where("CreatedAt >= ?", startDate).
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
