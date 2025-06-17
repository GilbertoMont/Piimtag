package basededatos

import (
	"log"
	"net/http"
	"time"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	utils "Vet-Unificado/Vet/Utils"
	email "Vet-Unificado/Vet/emailServices"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func InsertarAcceso(c *gin.Context) {
	var req struct {
		Cliente string `form:"cliente" binding:"required"`
		UIDVets string `form:"UIDVets" binding:"required"`
	}

	// Usar ShouldBind para manejar datos del formulario tradicional
	if err := c.ShouldBind(&req); err != nil {
		log.Println("Error al recibir datos:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Verificar si el cliente existe en la tabla 'usuarios'
	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", req.Cliente).First(&usuario).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Si no se encuentra al cliente en la tabla 'usuarios', devolver un error
			log.Println("Cliente no encontrado en la tabla 'usuarios'")
			c.JSON(http.StatusNotFound, gin.H{"error": "El cliente no existe en la base de datos."})
			return
		}
		// Si ocurre un error en la consulta
		log.Println("Error al buscar cliente:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al verificar el cliente."})
		return
	}

	// Verificar si ya existe un acceso para este cliente y UIDVets
	var accesoExistente models.Accesos
	if err := setup.DB.Where("cliente = ? AND UIDVets = ?", req.Cliente, req.UIDVets).First(&accesoExistente).Error; err == nil {
		// Si ya existe un acceso, devolver un mensaje indicando que el acceso ya existe
		log.Println("El acceso ya existe para este cliente y veterinario.")
		c.JSON(http.StatusConflict, gin.H{"error": "Ya existe un acceso para este cliente y veterinario."})
		return
	}

	// Generar un ID de 6 dígitos para el acceso
	accesoID := utils.GenerarContraseña(6)
	log.Printf("Generando ID de acceso: %s", accesoID)

	// Crear una nueva instancia de Accesos
	acceso := models.Accesos{
		ID:      accesoID,    // ID generado
		Cliente: req.Cliente, // Cliente recibido
		UIDVets: req.UIDVets, // UIDVets recibido
		Fecha:   time.Now(),  // Fecha actual
	}

	// Insertar el acceso en la base de datos
	if err := setup.DB.Create(&acceso).Error; err != nil {
		log.Println("Error al insertar acceso:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar el acceso"})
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

	// Almacenar el token en la base de datos
	newToken := models.Token{
		ID:        id,
		Email:     req.Cliente,
		Token:     token,
		ExpiresAt: expiration,
		Used:      false,
	}

	if err := setup.DB.Create(&newToken).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear el enlace único"})
		return
	}

	var Veterinaria models.Veterinarias
	// Busca al usuario por su correo electrónico
	if err := setup.DB.Where("UIDVets = ? ", req.UIDVets).First(&Veterinaria).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
		return
	}

	// Enviar el correo electrónico con el enlace único
	err = email.EnviarAccesoPeticion(req.Cliente, usuario.Nombre, token, req.UIDVets, Veterinaria.Nombre)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al enviar el correo de activación"})
		return
	}

	// Responder con el acceso insertado
	c.JSON(http.StatusOK, gin.H{"acceso": acceso})
}

func InsertarClienteSinPiimtag(c *gin.Context) {
	var req struct {
		Cliente   string `form:"cliente" binding:"required"`
		Nombre    string `form:"nombre" binding:"required"`
		Direccion string `form:"direccion" binding:"required"`
		Telefono  string `form:"telefono" binding:"required"`
		UIDVets   string `form:"UIDVets" binding:"required"`
	}

	// Usar ShouldBind para manejar datos del formulario tradicional
	if err := c.ShouldBind(&req); err != nil {
		log.Println("Error al recibir datos:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// Verificar si el cliente existe en la tabla 'usuarios'
	var usuario models.Usuario
	if err := setup.DB.Where("email = ?", req.Cliente).First(&usuario).Error; err == nil {
		// Si el cliente ya existe en la tabla 'usuarios', devolver un error
		log.Println("Cliente ya encontrado en la tabla 'usuarios'")
		c.JSON(http.StatusConflict, gin.H{"error": "El cliente ya existe en la base de datos."})
		return
	}

	// Verificar si ya existe un acceso para este cliente y UIDVets
	var accesoExistente models.Accesos
	if err := setup.DB.Where("cliente = ? AND UIDVets = ?", req.Cliente, req.UIDVets).First(&accesoExistente).Error; err == nil {
		// Si ya existe un acceso, devolver un mensaje indicando que el acceso ya existe
		log.Println("El acceso ya existe para este cliente y veterinario.")
		c.JSON(http.StatusConflict, gin.H{"error": "Ya existe un acceso para este cliente y veterinario."})
		return
	}

	// Generar un ID de 6 dígitos para el acceso
	accesoID := utils.GenerarContraseña(6)
	log.Printf("Generando ID de acceso: %s", accesoID)

	// Crear una nueva instancia de Accesos
	acceso := models.Accesos{
		ID:           accesoID,    // ID generado
		Cliente:      req.Cliente, // Cliente recibido
		UIDVets:      req.UIDVets, // UIDVets recibido
		Fecha:        time.Now(),  // Fecha actual
		Autorizacion: true,
	}

	// Insertar el acceso en la base de datos
	if err := setup.DB.Create(&acceso).Error; err != nil {
		log.Println("Error al insertar acceso:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar el acceso"})
		return
	}

	// Insertar el cliente en la tabla 'UsuariosNoPiimtag'
	nuevoUsuario := models.UsuariosNoPiimtag{
		Email:     req.Cliente,
		Nombre:    req.Nombre,
		Direccion: req.Direccion,
		Telefono:  req.Telefono,
	}

	if err := setup.DB.Create(&nuevoUsuario).Error; err != nil {
		log.Println("Error al insertar el usuario en UsuariosNoPiimtag:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al registrar el cliente en UsuariosNoPiimtag"})
		return
	}

	// Responder con el acceso insertado
	c.JSON(http.StatusOK, gin.H{"acceso": acceso, "usuario": nuevoUsuario})
}

func ObtenerAccesosPorUIDVets(c *gin.Context) {
	// Definir la estructura de los parámetros que se recibirán en el cuerpo de la solicitud
	var req struct {
		UIDVets string `json:"UIDVets" binding:"required"`      // UIDVets es obligatorio
		Limit   int    `json:"limit" binding:"omitempty,min=0"` // Límite opcional, debe ser >= 0
	}

	// Validar el JSON recibido
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("Error al recibir datos:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos", "details": err.Error()})
		return
	}

	// Inicializar el slice de accesos
	var accesos []models.Accesos
	var err error

	// Si el límite es 0, no se aplica límite en la consulta
	if req.Limit == 0 {
		err = setup.DB.Where("UIDVets = ?", req.UIDVets).
			Order("Fecha ASC").
			Find(&accesos).Error
	} else {
		// Si el límite es mayor a 0, se aplica el límite
		err = setup.DB.Where("UIDVets = ?", req.UIDVets).
			Order("Fecha ASC").
			Limit(req.Limit).
			Find(&accesos).Error
	}

	// Si ocurre un error en la consulta
	if err != nil {
		log.Println("Error al obtener los accesos:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los accesos"})
		return
	}

	// Verificar si no se encontraron accesos
	if len(accesos) == 0 {
		log.Println("No se encontraron accesos para el UIDVets proporcionado")
		c.JSON(http.StatusNotFound, gin.H{"error": "No se encontraron accesos para el UIDVets proporcionado"})
		return
	}

	// Responder con la lista de accesos obtenidos
	log.Printf("Accesos obtenidos: %v", accesos)
	c.JSON(http.StatusOK, gin.H{"accesos": accesos})
}

func ObtenerAccesosFiltradosPorUIDVets(c *gin.Context) {
	var req struct {
		UIDVets string `json:"UIDVets" binding:"required"`
		Limit   int    `json:"limit" binding:"omitempty,min=0"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("Error al recibir datos:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos", "details": err.Error()})
		return
	}

	var accesos []models.Accesos
	var err error

	if req.Limit == 0 {
		err = setup.DB.Where("UIDVets = ?", req.UIDVets).
			Order("Fecha ASC").
			Find(&accesos).Error
	} else {
		err = setup.DB.Where("UIDVets = ?", req.UIDVets).
			Order("Fecha ASC").
			Limit(req.Limit).
			Find(&accesos).Error
	}

	if err != nil {
		log.Println("Error al obtener los accesos:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los accesos"})
		return
	}

	if len(accesos) == 0 {
		log.Println("No se encontraron accesos para el UIDVets proporcionado")
		c.JSON(http.StatusNotFound, gin.H{"error": "No se encontraron accesos para el UIDVets proporcionado"})
		return
	}

	// Obtener lista de correos permitidos desde UsuariosNoPiimtag
	var usuariosPermitidos []string
	if err := setup.DB.Table("UsuariosNoPiimtag").
		Select("email").
		Scan(&usuariosPermitidos).Error; err != nil {
		log.Println("Error al obtener los usuarios permitidos:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al filtrar accesos"})
		return
	}

	// Convertir a map para búsqueda rápida
	usuariosMap := make(map[string]bool)
	for _, email := range usuariosPermitidos {
		usuariosMap[email] = true
	}

	// Filtrar los accesos
	var accesosFiltrados []models.Accesos
	for _, acceso := range accesos {
		if usuariosMap[acceso.Cliente] {
			accesosFiltrados = append(accesosFiltrados, acceso)
		}
	}

	if len(accesosFiltrados) == 0 {
		log.Println("No hay accesos válidos según la tabla UsuariosNoPiimtag")
		c.JSON(http.StatusNotFound, gin.H{"error": "No hay accesos válidos para mostrar"})
		return
	}

	log.Printf("Accesos filtrados: %v", accesosFiltrados)
	c.JSON(http.StatusOK, gin.H{"accesos": accesosFiltrados})
}

// ModificarAutorizacion permite modificar el estado de autorización de un acceso
func ModificarAutorizacion(c *gin.Context) {
	// Obtener el ID y el nuevo estado de autorización desde el cuerpo de la solicitud
	var requestData struct {
		ID           string `json:"ID"`           // ID del acceso
		Autorizacion bool   `json:"autorizacion"` // Nuevo estado de autorización
	}

	if err := c.ShouldBindJSON(&requestData); err != nil {
		log.Println("Error al leer el cuerpo de la solicitud:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Solicitud inválida"})
		return
	}

	// Buscar el acceso por ID
	var acceso models.Accesos
	if err := setup.DB.Where("id = ?", requestData.ID).First(&acceso).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Println("Acceso no encontrado con ID:", requestData.ID)
			c.JSON(http.StatusNotFound, gin.H{"error": "Acceso no encontrado"})
			return
		}
		log.Println("Error al buscar el acceso:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al buscar el acceso"})
		return
	}

	// Cambiar el estado de autorización al valor recibido en la solicitud
	acceso.Autorizacion = requestData.Autorizacion

	// Guardar los cambios en la base de datos
	if err := setup.DB.Save(&acceso).Error; err != nil {
		log.Println("Error al actualizar el acceso:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar el acceso"})
		return
	}

	// Responder con el estado actualizado del acceso
	c.JSON(http.StatusOK, gin.H{
		"acceso":  acceso,
		"mensaje": "Estado de autorización actualizado con éxito",
	})
}

func ObtenerAccesosPorEmail(c *gin.Context) {
	// Definir la estructura de los parámetros que se recibirán en el cuerpo de la solicitud
	var req struct {
		Email string `json:"email" binding:"required"`        // UIDVets es obligatorio
		Limit int    `json:"limit" binding:"omitempty,min=0"` // Límite opcional, debe ser >= 0
	}

	// Validar el JSON recibido
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Println("Error al recibir datos:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos", "details": err.Error()})
		return
	}

	// Inicializar el slice de accesos
	var accesos []models.Accesos
	var err error

	// Si el límite es 0, no se aplica límite en la consulta
	if req.Limit == 0 {
		err = setup.DB.Where("Cliente = ?", req.Email).
			Order("Fecha ASC").
			Find(&accesos).Error
	} else {
		// Si el límite es mayor a 0, se aplica el límite
		err = setup.DB.Where("Cliente = ?", req.Email).
			Order("Fecha ASC").
			Limit(req.Limit).
			Find(&accesos).Error
	}

	// Si ocurre un error en la consulta
	if err != nil {
		log.Println("Error al obtener los accesos:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener los accesos"})
		return
	}

	// Verificar si no se encontraron accesos
	if len(accesos) == 0 {
		log.Println("No se encontraron accesos para el Email proporcionado")
		c.JSON(http.StatusNotFound, gin.H{"error": "No se encontraron accesos para el UIDVets proporcionado"})
		return
	}

	// Responder con la lista de accesos obtenidos
	log.Printf("Accesos obtenidos: %v", accesos)
	c.JSON(http.StatusOK, gin.H{"accesos": accesos})
}
