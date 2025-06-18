package basededatos

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	utils "Vet-Unificado/Vet/Utils"
	email "Vet-Unificado/Vet/emailServices"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func ObtenerCitas(c *gin.Context) {
	// Crear una variable para almacenar los parámetros recibidos en el cuerpo de la solicitud
	var params models.RequestParams

	log.Println(params)

	// Validar el JSON recibido
	if err := c.ShouldBindJSON(&params); err != nil {
		log.Printf("Error al recibir parámetros: %s", err.Error()) // Debugging para error de parámetros
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parámetros inválidos o faltantes", "details": err.Error()})
		return
	}

	// Obtiene la fecha y hora actual
	now := time.Now()
	log.Printf("Fecha y hora actual: %s", now) // Debugging para la fecha y hora actual

	var citas []models.Citas
	var rows *sql.Rows
	var err error

	// Si el límite es 0, no se aplica el filtro de fecha, solo se filtra por UIDVets
	if params.Limit == 0 {
		rows, err = setup.DB.Table("citas").
			Select("citas.ID, citas.Cliente, citas.EmailCliente, citas.Mascota, citas.Fecha, citas.Hora, citas.Veterinaria, citas.Veterinario, citas.Descripcion, citas.Status, citas.UIDVets").
			Where("citas.UIDVets = ?", params.UIDVets).
			Order("CONCAT(citas.Fecha, ' ', citas.Hora) ASC"). // Se mantiene el orden, pero sin filtro de fecha/hora
			Rows()                                             // Sin límite y sin filtro de fecha/hora
	} else {
		// Si el límite es mayor a 0, se aplica el límite y el filtro por fecha/hora
		rows, err = setup.DB.Table("citas").
			Select("citas.ID, citas.Cliente, citas.EmailCliente, citas.Mascota, citas.Fecha, citas.Hora, citas.Veterinaria, citas.Veterinario, citas.Descripcion, citas.Status, citas.UIDVets").
			Where("citas.UIDVets = ? AND CONCAT(citas.Fecha, ' ', citas.Hora) > ?", params.UIDVets, now).
			Order("CONCAT(citas.Fecha, ' ', citas.Hora) ASC").
			Limit(params.Limit).
			Rows() // Aplicando el límite y el filtro por fecha/hora
	}

	if err != nil {
		log.Printf("Error al obtener las citas: %s", err.Error()) // Debugging para error en la consulta
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener las citas", "details": err.Error()})
		return
	}
	defer rows.Close()

	// Iteramos sobre las filas obtenidas
	for rows.Next() {
		var cita models.Citas
		var fechaRaw, horaRaw []byte // Para almacenar los valores raw de Fecha y Hora

		// Escaneamos las filas y obtenemos las fechas como bytes
		if err := rows.Scan(&cita.ID, &cita.Cliente, &cita.EmailCliente, &cita.Mascota, &fechaRaw, &horaRaw, &cita.Veterinaria, &cita.Veterinario, &cita.Descripcion, &cita.Status, &cita.UIDVets); err != nil {
			log.Printf("Error al escanear la cita: %s", err.Error()) // Debugging para error al escanear
			continue
		}

		// Convertir fecha y hora de raw bytes a time.Time
		fechaHoraStr := string(fechaRaw) + " " + string(horaRaw)

		// Reemplazar 'T' con espacio y eliminar la zona horaria si existe
		fechaHoraStr = strings.Replace(fechaHoraStr, "T", " ", 1) // Reemplazar 'T' por un espacio

		// Buscar la posición de la zona horaria (si existe) y eliminarla
		if strings.Contains(fechaHoraStr, "-") || strings.Contains(fechaHoraStr, "+") {
			// Separamos la cadena por la presencia de la zona horaria (después del primer espacio)
			parts := strings.Split(fechaHoraStr, " ")
			// La fecha y la hora con la zona horaria
			datePart := parts[0]
			timePart := parts[2]

			// Reconstruimos la cadena de fecha y hora
			fechaHoraStr = datePart + " " + timePart
		}

		fechaHora, err := time.Parse("2006-01-02 15:04:05", fechaHoraStr)
		if err != nil {
			log.Printf("Error al convertir la fecha y hora para la cita ID %s: %s", cita.ID, err.Error()) // Debugging para error de parseo
			continue
		}

		cita.Fecha = fechaHora
		cita.Hora = fechaHora // Asignamos la fecha y hora combinadas

		// Almacenar la cita en el slice de citas
		citas = append(citas, cita)
	}

	// Devolver las citas obtenidas
	log.Printf("Citas obtenidas: %v", citas) // Debugging para mostrar las citas obtenidas
	c.JSON(http.StatusOK, citas)
}

// Función que maneja la creación de una nueva cita
func RegistrarCita(c *gin.Context) {
	// Crear una variable para almacenar los parámetros recibidos en el cuerpo de la solicitud
	var request models.CreateCitaRequest

	// Validar el JSON recibido
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parámetros inválidos", "details": err.Error()})
		return
	}

	// Depuración: Imprimir los parámetros recibidos
	fmt.Println("Parámetros recibidos:", request)

	// Convertir la fecha a time.Time
	fecha, err := time.Parse("2006-01-02", request.Fecha) // Formato de solo fecha
	if err != nil {
		// Imprimir el error de conversión de la fecha
		fmt.Println("Error al convertir la fecha:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Fecha inválida", "details": err.Error()})
		return
	}
	fmt.Println("Fecha convertida correctamente:", fecha)

	// Convertir la hora a time.Time
	hora, err := time.Parse("15:04", request.Hora) // Formato de solo hora
	if err != nil {
		// Imprimir el error de conversión de la hora
		fmt.Println("Error al convertir la hora:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Hora inválida", "details": err.Error()})
		return
	}
	fmt.Println("Hora convertida correctamente:", hora)

	// Combinar la fecha y la hora en un solo time.Time
	fechaHora := time.Date(
		fecha.Year(), fecha.Month(), fecha.Day(),
		hora.Hour(), hora.Minute(), hora.Second(), 0, time.Local)
	fmt.Println("Fecha y hora combinadas:", fechaHora)

	// Validación: Verificar que la fecha y hora no sean anteriores a ahora
	ahora := time.Now()
	if fechaHora.Before(ahora) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No se puede registrar una cita en una fecha y hora pasadas",
		})
		return
	}

	// Buscar el nombre de la veterinaria usando el UIDVets
	var veterinaria models.Veterinarias
	if err := setup.DB.Where("UIDVets = ?", request.UIDVets).First(&veterinaria).Error; err != nil {
		// Si no se encuentra la veterinaria, devolver un error
		fmt.Println("Error al buscar la veterinaria:", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "Veterinaria no encontrada", "details": err.Error()})
		return
	}
	fmt.Println("Veterinaria encontrada:", veterinaria.Nombre)

	// Generar un ID de 6 dígitos para la cita
	id := utils.GenerarContraseña(6)
	fmt.Println("ID generado para la cita:", id)

	// Crear una nueva cita con los datos recibidos y el nombre de la veterinaria
	nuevaCita := models.Citas{
		ID:           id,
		Cliente:      request.Cliente,
		EmailCliente: request.EmailCliente,
		Mascota:      request.Mascota,
		Fecha:        fechaHora, // Usamos la fecha y hora combinadas
		Hora:         fechaHora,
		Veterinaria:  veterinaria.Nombre, // Asignamos el nombre de la veterinaria obtenida
		Veterinario:  request.Veterinario,
		Descripcion:  request.Descripcion,
		UIDVets:      request.UIDVets,
	}

	// Guardar la cita en la base de datos
	if err := setup.DB.Create(&nuevaCita).Error; err != nil {
		// Imprimir el error de la base de datos
		fmt.Println("Error al guardar la cita en la base de datos:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al registrar la cita", "details": err.Error()})
		return
	}

	email.EnviarCorreoProgramacion(nuevaCita)

	// Responder con un mensaje de éxito
	fmt.Println("Cita registrada con éxito:", nuevaCita)
	c.JSON(http.StatusOK, gin.H{"message": "Cita registrada con éxito", "cita": nuevaCita})
}

func ObtenerCitasCliente(c *gin.Context) {
	// Crear una variable para almacenar los parámetros recibidos en el cuerpo de la solicitud
	var params models.RequestClienteParams

	log.Println(params)

	// Validar el JSON recibido
	if err := c.ShouldBindJSON(&params); err != nil {
		log.Printf("Error al recibir parámetros: %s", err.Error()) // Debugging para error de parámetros
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parámetros inválidos o faltantes", "details": err.Error()})
		return
	}

	// Obtiene la fecha y hora actual
	now := time.Now()
	log.Printf("Fecha y hora actual: %s", now) // Debugging para la fecha y hora actual

	var citas []models.Citas
	var rows *sql.Rows
	var err error

	// Si el límite es 0, no se aplica el filtro de fecha, solo se filtra por UIDVets y EmailCliente
	if params.Limit == 0 {
		rows, err = setup.DB.Table("citas").
			Select("citas.ID, citas.Cliente, citas.EmailCliente, citas.Mascota, citas.Fecha, citas.Hora, citas.Veterinaria, citas.Veterinario, citas.Descripcion, citas.Status, citas.UIDVets").
			Where("citas.EmailCliente = ?", params.Email).
			Order("CONCAT(citas.Fecha, ' ', citas.Hora) ASC"). // Se mantiene el orden, pero sin filtro de fecha/hora
			Rows()                                             // Sin límite y sin filtro de fecha/hora
	} else {
		// Si el límite es mayor a 0, se aplica el límite y el filtro por fecha/hora
		rows, err = setup.DB.Table("citas").
			Select("citas.ID, citas.Cliente, citas.EmailCliente, citas.Mascota, citas.Fecha, citas.Hora, citas.Veterinaria, citas.Veterinario, citas.Descripcion, citas.Status, citas.UIDVets").
			Where("CONCAT(citas.Fecha, ' ', citas.Hora) > ? AND citas.EmailCliente = ?", now, params.Email).
			Order("CONCAT(citas.Fecha, ' ', citas.Hora) ASC").
			Limit(params.Limit).
			Rows() // Aplicando el límite, el filtro por fecha/hora, y el filtro por EmailCliente
	}

	if err != nil {
		log.Printf("Error al obtener las citas: %s", err.Error()) // Debugging para error en la consulta
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener las citas", "details": err.Error()})
		return
	}
	defer rows.Close()

	// Iteramos sobre las filas obtenidas
	for rows.Next() {
		var cita models.Citas
		var fechaRaw, horaRaw []byte // Para almacenar los valores raw de Fecha y Hora

		// Escaneamos las filas y obtenemos las fechas como bytes
		if err := rows.Scan(&cita.ID, &cita.Cliente, &cita.EmailCliente, &cita.Mascota, &fechaRaw, &horaRaw, &cita.Veterinaria, &cita.Veterinario, &cita.Descripcion, &cita.Status, &cita.UIDVets); err != nil {
			log.Printf("Error al escanear la cita: %s", err.Error()) // Debugging para error al escanear
			continue
		}

		// Convertir fecha y hora de raw bytes a time.Time
		fechaHoraStr := string(fechaRaw) + " " + string(horaRaw)

		// Reemplazar 'T' con espacio y eliminar la zona horaria si existe
		fechaHoraStr = strings.Replace(fechaHoraStr, "T", " ", 1) // Reemplazar 'T' por un espacio

		// Buscar la posición de la zona horaria (si existe) y eliminarla
		if strings.Contains(fechaHoraStr, "-") || strings.Contains(fechaHoraStr, "+") {
			// Separamos la cadena por la presencia de la zona horaria (después del primer espacio)
			parts := strings.Split(fechaHoraStr, " ")
			// La fecha y la hora con la zona horaria
			datePart := parts[0]
			timePart := parts[2]

			// Reconstruimos la cadena de fecha y hora
			fechaHoraStr = datePart + " " + timePart
		}

		fechaHora, err := time.Parse("2006-01-02 15:04:05", fechaHoraStr)
		if err != nil {
			log.Printf("Error al convertir la fecha y hora para la cita ID %s: %s", cita.ID, err.Error()) // Debugging para error de parseo
			continue
		}

		cita.Fecha = fechaHora
		cita.Hora = fechaHora // Asignamos la fecha y hora combinadas

		// Almacenar la cita en el slice de citas
		citas = append(citas, cita)
	}

	// Devolver las citas obtenidas
	log.Printf("Citas obtenidas: %v", citas) // Debugging para mostrar las citas obtenidas
	c.JSON(http.StatusOK, citas)
}

func ActualizarCita(c *gin.Context) {
	// Obtener el ID de la cita de los parámetros de la URL
	citaID := c.Param("id")

	// Crear una variable para almacenar los parámetros recibidos en el cuerpo de la solicitud
	var request models.UpdateCitaRequest

	// Validar el JSON recibido
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parámetros inválidos", "details": err.Error()})
		return
	}

	// Depuración: Imprimir los parámetros recibidos
	fmt.Println("Parámetros recibidos:", request)

	// Convertir la nueva fecha a time.Time
	fecha, err := time.Parse("2006-01-02", request.Fecha)
	if err != nil {
		fmt.Println("Error al convertir la fecha:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Fecha inválida", "details": err.Error()})
		return
	}

	// Convertir la nueva hora a time.Time
	horaStr := request.Hora                   // "HH:mm" recibido como string
	hora, err := time.Parse("15:04", horaStr) // Convertir a time.Time
	if err != nil {
		fmt.Println("Error al convertir la hora:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Hora inválida", "details": err.Error()})
		return
	}
	fmt.Println("Hora convertida correctamente:", hora)

	// Combinar la nueva fecha y hora en un solo time.Time
	fechaHora := time.Date(
		fecha.Year(), fecha.Month(), fecha.Day(),
		hora.Hour(), hora.Minute(), hora.Second(), 0, time.Local)
	fmt.Println("Fecha y hora combinadas:", fechaHora)

	// Validación: Verificar que la fecha y hora no sean anteriores a ahora
	ahora := time.Now()
	if fechaHora.Before(ahora) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No se puede registrar una cita en una fecha y hora pasadas",
		})
		return
	}

	// Realizar el update directo de los campos Fecha y Hora
	if err := setup.DB.Model(&models.Citas{}).
		Where("ID = ?", citaID).
		UpdateColumns(map[string]interface{}{
			"Fecha":  fechaHora,
			"Hora":   fechaHora,
			"Status": request.Status,
		}).Error; err != nil {
		fmt.Println("Error al actualizar la cita en la base de datos:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar la cita", "details": err.Error()})
		return
	}

	// Responder con un mensaje de éxito
	fmt.Println("Cita actualizada con éxito")
	c.JSON(http.StatusOK, gin.H{"message": "Cita actualizada con éxito"})
}

func CitaDetalles(c *gin.Context) {
	citaID := c.Param("id")

	session := sessions.Default(c)
	userEmail := session.Get("email")
	UserType := session.Get("user_type")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	// Inicializar las variables para la cita
	var rows *sql.Rows
	var err error

	// Realizar la consulta para obtener los detalles de la cita
	rows, err = setup.DB.Table("citas").
		Select("citas.ID, citas.Cliente, citas.EmailCliente, citas.Mascota, citas.Fecha, citas.Hora, citas.Veterinaria, citas.Veterinario, citas.Descripcion, citas.Status, citas.UIDVets").
		Where("citas.ID = ?", citaID).
		Rows() // Usamos Rows para obtener los resultados

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al buscar la cita", "details": err.Error()})
		return
	}
	defer rows.Close()

	// Verificamos si se encontraron filas
	if !rows.Next() {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cita no encontrada"})
		return
	}

	// Declaramos variables para almacenar los datos de la cita
	var cita models.Citas
	var fechaRaw, horaRaw []byte // Variables para almacenar la fecha y hora en formato raw

	// Escaneamos las filas y obtenemos los datos
	if err := rows.Scan(&cita.ID, &cita.Cliente, &cita.EmailCliente, &cita.Mascota, &fechaRaw, &horaRaw, &cita.Veterinaria, &cita.Veterinario, &cita.Descripcion, &cita.Status, &cita.UIDVets); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al escanear los datos de la cita", "details": err.Error()})
		return
	}

	// Convertimos la fecha y hora de raw bytes a time.Time
	fechaHoraStr := string(fechaRaw) + " " + string(horaRaw)

	// Reemplazamos 'T' con un espacio, si existe
	fechaHoraStr = strings.Replace(fechaHoraStr, "T", " ", 1)

	// Si la cadena tiene una zona horaria, la eliminamos
	if strings.Contains(fechaHoraStr, "-") || strings.Contains(fechaHoraStr, "+") {
		parts := strings.Split(fechaHoraStr, " ")
		datePart := parts[0] // Fecha sin zona horaria
		timePart := parts[2] // Hora sin zona horaria
		fechaHoraStr = datePart + " " + timePart
	}

	// Parseamos la cadena a un tipo time.Time
	fechaHora, err := time.Parse("2006-01-02 15:04:05", fechaHoraStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al convertir la fecha y hora", "details": err.Error()})
		return
	}

	// Asignamos la fecha y hora combinada a la cita
	cita.Fecha = fechaHora
	cita.Hora = fechaHora // Si necesitas una hora diferente, puedes asignarla de forma independiente

	// Creamos las variables para enviar los valores formateados al template
	fechaFormateada := cita.Fecha.Format("02-01-2006") // dd-mm-aaaa
	horaFormateada := cita.Hora.Format("15:04")        // hh:mm

	// Buscamos la mascota asociada a la cita
	var mascota models.Mascotas
	if err := setup.DB.Where("Email = ? AND NombreM = ?", cita.EmailCliente, cita.Mascota).First(&mascota).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
		return
	}

	// Formatear fecha de nacimiento de la mascota
	var fechaNacimientoFormateada string
	if mascota.FechaNacimiento != "" {
		if fechaNacimiento, err := time.Parse(time.RFC3339, mascota.FechaNacimiento); err == nil {
			fechaNacimientoFormateada = fechaNacimiento.Format("02-01-2006")
		} else {
			fechaNacimientoFormateada = mascota.FechaNacimiento // fallback si no se pudo parsear
		}
	} else {
		fechaNacimientoFormateada = ""
	}

	log.Printf("Detalles de la Cita: %+v", cita) // Esto imprime los detalles de la cita
	log.Printf("Detalles de la Mascota: %+v", mascota)

	// Devolvemos los detalles de la cita en la vista
	c.HTML(http.StatusOK, "dateDetails.html", gin.H{
		"Cita":            cita,
		"Mascota":         mascota,
		"email":           userEmail,
		"user_type":       UserType,
		"Fecha":           fechaFormateada,
		"Hora":            horaFormateada,
		"FechaNacimiento": fechaNacimientoFormateada,
		"municipio":       municipio,
		"estado":          estado,
	})
}

type TokenRequest struct {
	Token string `json:"token" binding:"required"` // Token obligatorio en el JSON
}

func ObtenerCitasFecha(c *gin.Context) {
	// Parsear el JSON recibido con el token
	var req TokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("Error al vincular el JSON: %s", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": "Token requerido"})
		return
	}

	// Validar el token
	if !validarToken(req.Token) {
		log.Printf("Token inválido: %s", req.Token)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token inválido"})
		return
	}

	// Ahora que el token es válido, continuamos con la lógica de obtener citas

	// Obtiene la fecha y hora actual
	now := time.Now()

	// Obtiene el siguiente día
	nextDay := now.Add(24 * time.Hour)

	// Log para verificar las fechas
	log.Printf("Fecha actual: %s, Fecha siguiente: %s", now.Format("2006-01-02"), nextDay.Format("2006-01-02"))

	var citas []models.Citas
	var rows *sql.Rows
	var err error

	// Consultamos las citas entre el día de hoy y el siguiente
	rows, err = setup.DB.Table("citas").
		Select("citas.ID, citas.Cliente, citas.EmailCliente, citas.Mascota, citas.Fecha, citas.Hora, citas.Veterinaria, citas.Veterinario, citas.Descripcion, citas.Status, citas.UIDVets").
		Where("CONCAT(citas.Fecha, ' ', citas.Hora) BETWEEN ? AND ?", now.Format("2006-01-02 15:04:05"), nextDay.Format("2006-01-02 15:04:05")).
		Order("CONCAT(citas.Fecha, ' ', citas.Hora) ASC").
		Rows()

	if err != nil {
		log.Printf("Error al obtener las citas: %s", err.Error()) // Debugging para error en la consulta
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al obtener las citas", "details": err.Error()})
		return
	}
	defer rows.Close()

	// Iteramos sobre las filas obtenidas
	for rows.Next() {
		var cita models.Citas
		var fechaRaw, horaRaw []byte // Para almacenar los valores raw de Fecha y Hora

		// Escaneamos las filas y obtenemos las fechas como bytes
		if err := rows.Scan(&cita.ID, &cita.Cliente, &cita.EmailCliente, &cita.Mascota, &fechaRaw, &horaRaw, &cita.Veterinaria, &cita.Veterinario, &cita.Descripcion, &cita.Status, &cita.UIDVets); err != nil {
			log.Printf("Error al escanear la cita: %s", err.Error()) // Debugging para error al escanear
			continue
		}

		// Convertir fecha y hora de raw bytes a time.Time
		fechaHoraStr := string(fechaRaw) + " " + string(horaRaw)

		// Reemplazar 'T' con espacio y eliminar la zona horaria si existe
		fechaHoraStr = strings.Replace(fechaHoraStr, "T", " ", 1) // Reemplazar 'T' por un espacio

		// Buscar la posición de la zona horaria (si existe) y eliminarla
		if strings.Contains(fechaHoraStr, "-") || strings.Contains(fechaHoraStr, "+") {
			// Separamos la cadena por la presencia de la zona horaria (después del primer espacio)
			parts := strings.Split(fechaHoraStr, " ")
			// La fecha y la hora con la zona horaria
			datePart := parts[0]
			timePart := parts[2]

			// Reconstruimos la cadena de fecha y hora
			fechaHoraStr = datePart + " " + timePart
		}

		fechaHora, err := time.Parse("2006-01-02 15:04:05", fechaHoraStr)
		if err != nil {
			log.Printf("Error al convertir la fecha y hora para la cita ID %s: %s", cita.ID, err.Error()) // Debugging para error de parseo
			continue
		}

		cita.Fecha = fechaHora
		cita.Hora = fechaHora // Asignamos la fecha y hora combinadas

		// Almacenar la cita en el slice de citas
		citas = append(citas, cita)

		// Llamar a la función EnviarCorreoRecordatorio para cada cita
		go email.EnviarCorreoRecordatorio(cita) // Usamos goroutine para no bloquear la respuesta
	}

	// Devolver las citas obtenidas
	log.Printf("Citas obtenidas: %v", citas)   // Debugging para mostrar las citas obtenidas
	c.JSON(http.StatusOK, gin.H{"citas": nil}) // Retornar las citas al cliente en formato JSON
}

// Función para validar el token
func validarToken(token string) bool {
	// Compara el token recibido con el token esperado
	return token == "P11mT4g"
}
