package emailservices

import (
	"bytes"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"gopkg.in/gomail.v2"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	utils "Vet-Unificado/Vet/Utils"
)

// SendEmailWithTemplate envía un correo usando una plantilla HTML
func SendEmailWithTemplate(to string, subject string, data models.EmailData) error {
	// Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/support_message.html")
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// Crear un nuevo mensaje de correo
	m := gomail.NewMessage()
	m.SetHeader("From", "noreply@piimtag.com")
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", body.String()) // Usamos el contenido HTML

	dialer := gomail.NewDialer(
		"smtp.titan.email",
		587,
		"noreply@piimtag.com",
		"P1mtag2025",
	)

	// Intentar enviar el correo
	if err := dialer.DialAndSend(m); err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo enviado exitosamente.")
	return nil
}

// SendEmail envía un correo electrónico utilizando gomail
func SendEmail(to string, subject string, body string) error {
	// Crear un nuevo mensaje de correo
	m := gomail.NewMessage()
	m.SetHeader("From", "noreply@piimtag.com") // Aquí colocas el correo desde el cual enviarás
	m.SetHeader("To", to)                      // Destinatario
	m.SetHeader("Subject", subject)            // Asunto
	m.SetBody("text/plain", body)              // Cuerpo del mensaje

	dialer := gomail.NewDialer(
		"smtp.titan.email",
		587,
		"noreply@piimtag.com",
		"P1mtag2025",
	)

	// Intentar enviar el correo
	if err := dialer.DialAndSend(m); err != nil {
		log.Printf("Error al enviar correo: %v", err)
		return err
	}

	log.Println("Correo enviado exitosamente")
	return nil
}

func EnviarCorreoActivacion(to, nombre, token string) error {
	// Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/activate-Account.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// Crear los datos para la plantilla
	data := struct {
		Nombre string
		Link   string
	}{
		Nombre: nombre,
		Link:   fmt.Sprintf("https://piimtag.com/activate/%s", token), // Generar el enlace de activación
	}

	// Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// Crear un nuevo mensaje de correo
	m := gomail.NewMessage()
	m.SetHeader("From", "noreply@piimtag.com")     // Dirección del remitente
	m.SetHeader("To", to)                          // Dirección del destinatario
	m.SetHeader("Subject", "Activación de cuenta") // Asunto del correo
	m.SetBody("text/html", body.String())          // Usamos el contenido HTML generado por la plantilla

	// Configuración del servidor SMTP
	dialer := gomail.NewDialer(
		"smtp.titan.email",
		587,
		"noreply@piimtag.com",
		"P1mtag2025",
	)

	// Intentar enviar el correo
	if err := dialer.DialAndSend(m); err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo de activación enviado exitosamente.")
	return nil
}

func EnviarAccesoPeticion(to, nombre, token, UIDVets, VetName string) error {
	// Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/access-Petition.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// Crear los datos para la plantilla
	data := struct {
		VetName string
		Nombre  string
		Link    string
	}{
		VetName: VetName,
		Nombre:  nombre,
		Link:    fmt.Sprintf("https://piimtag.com/acceso/%s/%s", token, UIDVets),
	}

	// Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// Crear un nuevo mensaje de correo
	m := gomail.NewMessage()
	m.SetHeader("From", "noreply@piimtag.com")                // Dirección del remitente
	m.SetHeader("To", to)                                     // Dirección del destinatario
	m.SetHeader("Subject", "Solicitud de acceso Veterinaria") // Asunto del correo
	m.SetBody("text/html", body.String())                     // Usamos el contenido HTML generado por la plantilla

	// Configuración del servidor SMTP
	dialer := gomail.NewDialer(
		"smtp.titan.email",
		587,
		"noreply@piimtag.com",
		"P1mtag2025",
	)

	// Intentar enviar el correo
	if err := dialer.DialAndSend(m); err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo de peticion de acceso enviado exitosamente.")
	return nil
}

func EnviarPeticionHistorial(to, nombre, UID string) error {
	var mascota models.Mascotas
	// Buscar la mascota por UID
	if err := setup.DB.Where("UID = ?", UID).First(&mascota).Error; err != nil {
		log.Println("Error al buscar el email del dueño:", err)
		return err
	}

	// Generar el enlace único para la activación de la cuenta
	token, expiration, err := utils.GenerarToken128()
	if err != nil {
		log.Println("Error al generar el token:", err)
		return err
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
				return err
			}
		} else {
			// Si no existe, salir del ciclo
			break
		}
	}

	// Almacenar el token en la base de datos
	newToken := models.Token{
		ID:        id,
		Email:     &to,
		Token:     token,
		ExpiresAt: expiration,
		Used:      false,
	}

	if err := setup.DB.Create(&newToken).Error; err != nil {
		log.Println("Error al crear el token:", err)
		return err
	}

	// Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/historial-Petition.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// Crear los datos para la plantilla
	data := struct {
		PetName string
		Nombre  string
		LinkA   string
		LinkD   string
	}{
		PetName: mascota.NombreM,
		Nombre:  nombre,
		LinkA:   fmt.Sprintf("https://piimtag.com/accesohistorial-aproved/%s/%s", token, UID),
		LinkD:   fmt.Sprintf("https://piimtag.com/accesohistorial-deneged/%s/%s", token, UID),
	}

	// Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// Crear un nuevo mensaje de correo
	m := gomail.NewMessage()
	m.SetHeader("From", "noreply@piimtag.com")                         // Dirección del remitente
	m.SetHeader("To", mascota.Email)                                   // Dirección del destinatario
	m.SetHeader("Subject", "Solicitud de acceso al Historial Clinico") // Asunto del correo
	m.SetBody("text/html", body.String())                              // Usamos el contenido HTML generado por la plantilla

	// Configuración del servidor SMTP
	dialer := gomail.NewDialer(
		"smtp.titan.email",
		587,
		"noreply@piimtag.com",
		"P1mtag2025",
	)

	// Intentar enviar el correo
	if err := dialer.DialAndSend(m); err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo de peticion enviado exitosamente.")
	return nil
}

func ConfirmarAccesoHistorial(c *gin.Context) {
	token := c.Param("token")
	uid := c.Param("UID")

	// Procesar acceso
	if err := procesarAcceso(token, uid, true); err != nil {
		// Si hay error, redirigir con un mensaje de error
		c.Redirect(http.StatusFound, "/messages?message="+url.QueryEscape("Error al confirmar el acceso: "+err.Error()))
		return
	}

	// Si se procesó correctamente, redirigir con mensaje de éxito
	c.Redirect(http.StatusFound, "/messages?message="+url.QueryEscape("Acceso al historial aprobado exitosamente."))
}

func DenegarAccesoHistorial(c *gin.Context) {
	token := c.Param("token")
	uid := c.Param("UID")

	// Procesar denegación de acceso
	if err := procesarAcceso(token, uid, false); err != nil {
		// Si hay error, redirigir con un mensaje de error
		c.Redirect(http.StatusFound, "/messages?message="+url.QueryEscape("Error al denegar el acceso: "+err.Error()))
		return
	}

	// Si se procesó correctamente, redirigir con mensaje de éxito
	c.Redirect(http.StatusFound, "/messages?message="+url.QueryEscape("Acceso al historial denegado exitosamente."))
}

// Función común para procesar el acceso o la denegación del historial
func procesarAcceso(token string, uid string, accesoAprobado bool) error {
	// Buscar el token en la base de datos
	var t models.Token
	if err := setup.DB.Where("Token = ?", token).First(&t).Error; err != nil {
		log.Println("Token no encontrado:", err)
		return fmt.Errorf("token no encontrado")
	}

	// Verificar si el token ya fue usado
	if t.Used {
		log.Println("Este token ya fue utilizado.")
		return fmt.Errorf("el token ya fue utilizado")
	}

	// Marcar el token como usado
	t.Used = true
	if err := setup.DB.Save(&t).Error; err != nil {
		log.Println("Error al actualizar el token:", err)
		return err
	}

	// Obtener los datos de la mascota usando el token
	var mascota models.Mascotas
	if err := setup.DB.Where("UID = ?", uid).First(&mascota).Error; err != nil {
		log.Println("Error al obtener la mascota:", err)
		return err
	}

	// Enviar los correos correspondientes
	if accesoAprobado {
		// Enviar correo al dueño confirmando acceso
		if err := enviarCorreoConfirmacionAcceso(*t.Email, mascota.Email); err != nil {
			log.Println("Error al enviar correo al dueño:", err)
			return err
		}
	} else {
		// Enviar correo al dueño notificando la denegación
		if err := enviarCorreoDenegacionAcceso(*t.Email, mascota.Email); err != nil {
			log.Println("Error al enviar correo al dueño:", err)
			return err
		}
	}

	log.Println("Procesamiento de acceso completado.")
	return nil
}

// Función para enviar el correo de confirmación de acceso usando plantillas HTML
func enviarCorreoConfirmacionAcceso(to string, mascotaEmail string) error {
	// Generar token y id
	token, expiration, err := utils.GenerarToken128()
	if err != nil {
		log.Println("Error al generar el token:", err)
		return err
	}

	var id = utils.GenerarContraseña(6)

	// Almacenar el token en la base de datos
	newToken := models.Token{
		ID:        id,
		Email:     &mascotaEmail,
		Token:     token,
		ExpiresAt: expiration,
		Used:      false,
	}

	if err := setup.DB.Create(&newToken).Error; err != nil {
		log.Println("Error al crear el token:", err)
		return err
	}

	// Enviar correo al dueño (plantilla 1)
	tmplDueño, err := template.ParseFiles("templates/codigo-historial.html") // Plantilla para el dueño
	if err != nil {
		log.Printf("Error al cargar la plantilla para el dueño: %v", err)
		return err
	}

	// Renderizar la plantilla para el dueño
	var bodyDueño bytes.Buffer
	if err := tmplDueño.Execute(&bodyDueño, map[string]interface{}{"ID": id}); err != nil {
		log.Printf("Error al renderizar la plantilla para el dueño: %v", err)
		return err
	}

	// Crear el mensaje para el dueño
	m := gomail.NewMessage()
	m.SetHeader("From", "noreply@piimtag.com")
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Acceso aprobado al historial de tu mascota")
	m.SetBody("text/html", bodyDueño.String()) // Usar el contenido renderizado de la plantilla

	// Crear el dialer SMTP
	dialer := gomail.NewDialer(
		"smtp.titan.email",
		587,
		"noreply@piimtag.com",
		"P1mtag2025",
	)

	// Enviar el correo al dueño
	if err := dialer.DialAndSend(m); err != nil {
		log.Printf("Error al enviar el correo al dueño: %v", err)
		return err
	}

	// Enviar correo a la mascota (plantilla 2)
	tmplMascota, err := template.ParseFiles("templates/acceso-autorizado.html") // Plantilla para la mascota
	if err != nil {
		log.Printf("Error al cargar la plantilla para la mascota: %v", err)
		return err
	}

	// Renderizar la plantilla para la mascota (sin datos dinámicos, solo texto fijo)
	var bodyMascota bytes.Buffer
	if err := tmplMascota.Execute(&bodyMascota, nil); err != nil {
		log.Printf("Error al renderizar la plantilla para la mascota: %v", err)
		return err
	}

	// Crear el mensaje para la mascota
	m.SetHeader("To", mascotaEmail)
	m.SetHeader("Subject", "Acceso concedido al historial de tu mascota")
	m.SetBody("text/html", bodyMascota.String()) // Usar el contenido renderizado de la plantilla

	// Enviar el correo a la mascota
	if err := dialer.DialAndSend(m); err != nil {
		log.Printf("Error al enviar el correo a la mascota: %v", err)
		return err
	}

	return nil
}

// Función para enviar el correo de denegación de acceso usando una plantilla HTML
func enviarCorreoDenegacionAcceso(to string, mascotaEmail string) error {
	// Cargar la plantilla HTML para el dueño
	tmpl, err := template.ParseFiles("templates/acceso-denegado.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla para el dueño: %v", err)
		return err
	}

	// Renderizar la plantilla para el dueño
	var bodyDueño bytes.Buffer
	if err := tmpl.Execute(&bodyDueño, nil); err != nil { // No pasa datos a la plantilla
		log.Printf("Error al renderizar la plantilla para el dueño: %v", err)
		return err
	}

	// Crear el mensaje para el dueño
	m := gomail.NewMessage()
	m.SetHeader("From", "noreply@piimtag.com")
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Acceso denegado al historial de la mascota")
	m.SetBody("text/html", bodyDueño.String()) // Usar el contenido renderizado de la plantilla

	// Crear el dialer SMTP
	dialer := gomail.NewDialer(
		"smtp.titan.email",
		587,
		"noreply@piimtag.com",
		"P1mtag2025",
	)

	// Enviar el correo al dueño
	if err := dialer.DialAndSend(m); err != nil {
		log.Printf("Error al enviar el correo al dueño: %v", err)
		return err
	}

	// Enviar correo a la mascota (plantilla 2)
	tmplMascota, err := template.ParseFiles("templates/acceso-denegadodueño.html") // Plantilla para la mascota
	if err != nil {
		log.Printf("Error al cargar la plantilla para la mascota: %v", err)
		return err
	}

	// Renderizar la plantilla para la mascota (sin datos dinámicos, solo texto fijo)
	var bodyMascota bytes.Buffer
	if err := tmplMascota.Execute(&bodyMascota, nil); err != nil {
		log.Printf("Error al renderizar la plantilla para la mascota: %v", err)
		return err
	}

	// Crear el mensaje para la mascota
	m.SetHeader("To", mascotaEmail)
	m.SetHeader("Subject", "Acceso denegado al historial de tu mascota")
	m.SetBody("text/html", bodyMascota.String()) // Usar el contenido renderizado de la plantilla

	// Enviar el correo a la mascota
	if err := dialer.DialAndSend(m); err != nil {
		log.Printf("Error al enviar el correo a la mascota: %v", err)
		return err
	}

	return nil
}

func EnviarCodigoReset(to string) error {
	var usuario models.Usuario
	// Buscar la mascota por UID
	if err := setup.DB.Where("Email = ?", to).First(&usuario).Error; err != nil {
		log.Println("Error al buscar el email del dueño:", err)
	}

	// Generar el enlace único para la activación de la cuenta
	token, expiration, err := utils.GenerarToken128()
	if err != nil {
		log.Println("Error al generar el token:", err)
	}

	var id = utils.GenerarContraseña(6)

	// Almacenar el token en la base de datos
	newToken := models.Token{
		ID:        id,
		Email:     &to,
		Token:     token,
		ExpiresAt: expiration,
		Used:      false,
	}

	if err := setup.DB.Create(&newToken).Error; err != nil {
		log.Println("Error al crear el token:", err)
	}
	// Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/codigo-resetpassword.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// Crear los datos para la plantilla
	data := struct {
		ID     string
		Nombre string
	}{
		ID:     id,
		Nombre: usuario.Nombre,
	}

	// Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// Crear un nuevo mensaje de correo
	m := gomail.NewMessage()
	m.SetHeader("From", "noreply@piimtag.com")                  // Dirección del remitente
	m.SetHeader("To", to)                                       // Dirección del destinatario
	m.SetHeader("Subject", "Solicitud de cambio de contraseña") // Asunto del correo
	m.SetBody("text/html", body.String())                       // Usamos el contenido HTML generado por la plantilla

	// Configuración del servidor SMTP
	dialer := gomail.NewDialer(
		"smtp.titan.email",
		587,
		"noreply@piimtag.com",
		"P1mtag2025",
	)

	// Intentar enviar el correo
	if err := dialer.DialAndSend(m); err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo de cambio de contraseña enviado exitosamente.")
	return nil
}

func EnviarCorreoConfirmacionPassword(to string) error {
	var usuario models.Usuario
	// Buscar la mascota por UID
	if err := setup.DB.Where("Email = ?", to).First(&usuario).Error; err != nil {
		log.Println("Error al buscar el email del dueño:", err)
	}

	// Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/confirmacion-password.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// Crear los datos para la plantilla
	data := struct {
		Nombre string
	}{
		Nombre: usuario.Nombre,
	}

	// Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	m := gomail.NewMessage()
	m.SetHeader("From", "noreply@piimtag.com")
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Confirmacion de cambio de contraseña")
	m.SetBody("text/html", body.String())

	dialer := gomail.NewDialer(
		"smtp.titan.email",
		587,
		"noreply@piimtag.com",
		"P1mtag2025",
	)

	if err := dialer.DialAndSend(m); err != nil {
		log.Printf("Error al enviar el correo al dueño: %v", err)
		return err
	}

	return nil
}
