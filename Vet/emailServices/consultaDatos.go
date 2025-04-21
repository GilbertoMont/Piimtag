package emailservices

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"html/template"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
	"gopkg.in/gomail.v2"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	utils "Vet-Unificado/Vet/Utils"
)

func SendEmailWithTemplate(to string, subject string, data models.EmailData) error {
	// 1. Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/support_message.html")
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// 2. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// 3. Crear mensaje codificado en base64
	rawMessage := encodeWeb64String(body.String(), subject, to)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 4. Enviar el correo usando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo enviado exitosamente.")
	return nil
}

func encodeWeb64String(messageBody, subject, to string) string {
	// Codificar el asunto en Base64
	encodedSubject := base64.StdEncoding.EncodeToString([]byte(subject))

	raw := fmt.Sprintf(
		"From: noreply@piimtag.com\r\n"+
			"To: %s\r\n"+
			"Subject: =?UTF-8?B?%s?=\r\n"+
			"Content-Type: text/html; charset=UTF-8\r\n\r\n%s",
		to, encodedSubject, messageBody,
	)

	return base64.URLEncoding.EncodeToString([]byte(raw))
}

func getServiceWithImpersonation(userToImpersonate string) (*gmail.Service, error) {
	credentialsFile := os.Getenv("GOOGLE_CREDENTIALS_JSON")
	data, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("error leyendo credenciales: %w", err)
	}

	config, err := google.JWTConfigFromJSON(data, gmail.GmailSendScope)
	if err != nil {
		return nil, fmt.Errorf("error creando JWT config: %w", err)
	}

	config.Subject = userToImpersonate

	ctx := context.Background()
	client := config.Client(ctx)

	return gmail.NewService(ctx, option.WithHTTPClient(client))
}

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

func EnviarCorreoActivacionSendgrid(toEmail, nombre, token string) error {
	// Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/activate-Account.html")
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
		Link:   fmt.Sprintf("https://piimtag.com/activate/%s", token),
	}

	// Renderizar la plantilla
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// Crear el correo
	from := mail.NewEmail("Piimtag", "noreply@piimtag.com")
	subject := "Activación de cuenta"
	to := mail.NewEmail(nombre, toEmail)
	message := mail.NewSingleEmail(from, subject, to, "", body.String())

	// Obtener API Key desde variable de entorno (mejor práctica)
	apiKey := os.Getenv("SENDGRID_API_KEY")
	client := sendgrid.NewSendClient(apiKey)

	// Enviar el correo
	response, err := client.Send(message)
	if err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Printf("Correo enviado. Status: %d", response.StatusCode)
	return nil
}

func EnviarCorreoActivacion(to, nombre, token string) error {
	// 1. Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/activate-Account.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// 2. Crear los datos para la plantilla
	data := struct {
		Nombre string
		Link   string
	}{
		Nombre: nombre,
		Link:   fmt.Sprintf("https://piimtag.com/activate/%s", token), // Generar el enlace de activación
	}

	// 3. Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// 4. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// 5. Crear el mensaje en formato raw
	rawMessage := encodeWeb64String(body.String(), "Activación de cuenta", to)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 6. Enviar el correo usando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo de activación enviado exitosamente.")
	return nil
}

func EnviarCorreoActivacionVet(to, nombre, token string) error {
	// 1. Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/activate-AccountVet.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// 2. Crear los datos para la plantilla
	data := struct {
		Nombre string
		Link   string
	}{
		Nombre: nombre,
		Link:   fmt.Sprintf("https://piimtag.com/activate/%s", token), // Generar el enlace de activación
	}

	// 3. Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// 4. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// 5. Crear el mensaje en formato raw
	rawMessage := encodeWeb64String(body.String(), "Activación de cuenta", to)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 6. Enviar el correo usando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo de activación enviado exitosamente.")
	return nil
}

func EnviarCorreoActivacionSuperuser(to, nombre, token string) error {
	// 1. Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/activate-AccountSuperuser.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// 2. Crear los datos para la plantilla
	data := struct {
		Nombre string
		Link   string
	}{
		Nombre: nombre,
		Link:   fmt.Sprintf("https://piimtag.com/activate/%s", token), // Generar el enlace de activación
	}

	// 3. Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// 4. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// 5. Crear el mensaje en formato raw
	rawMessage := encodeWeb64String(body.String(), "Activación de cuenta", to)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 6. Enviar el correo usando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo de activación enviado exitosamente.")
	return nil
}

func EnviarCorreoReactivacion(to, nombre, token string) error {
	// 1. Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/reactivate-Account.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// 2. Crear los datos para la plantilla
	data := struct {
		Nombre string
		Link   string
	}{
		Nombre: nombre,
		Link:   fmt.Sprintf("https://piimtag.com/activate/%s", token), // Generar el enlace de reactivación
	}

	// 3. Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// 4. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// 5. Crear el mensaje en formato raw
	rawMessage := encodeWeb64String(body.String(), "Reactivación de cuenta", to)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 6. Enviar el correo usando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo de reactivación enviado exitosamente.")
	return nil
}

func EnviarAccesoPeticion(to, nombre, token, UIDVets, VetName string) error {
	// 1. Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/access-Petition.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// 2. Crear los datos para la plantilla
	data := struct {
		VetName string
		Nombre  string
		Link    string
	}{
		VetName: VetName,
		Nombre:  nombre,
		Link:    fmt.Sprintf("https://piimtag.com/acceso/%s/%s", token, UIDVets),
	}

	// 3. Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// 4. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// 5. Crear el mensaje en formato raw
	rawMessage := encodeWeb64String(body.String(), "Solicitud de acceso Veterinaria", to)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 6. Enviar el correo usando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo de solicitud de acceso enviado exitosamente.")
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
		Email:     to,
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

	// 1. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// 2. Crear el mensaje en formato raw
	rawMessage := encodeWeb64String(body.String(), "Solicitud de acceso al Historial Clinico", mascota.Email)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 3. Enviar el correo usando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo de petición enviado exitosamente.")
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
		if err := enviarCorreoConfirmacionAcceso(t.Email, mascota.Email); err != nil {
			log.Println("Error al enviar correo al dueño:", err)
			return err
		}
	} else {
		// Enviar correo al dueño notificando la denegación
		if err := enviarCorreoDenegacionAcceso(t.Email, mascota.Email); err != nil {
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
		Email:     mascotaEmail,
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

	// 1. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// 2. Codificar y crear el mensaje para el dueño
	rawMessageDueño := encodeWeb64String(bodyDueño.String(), "Acceso aprobado al historial de tu mascota", to)
	msgDueño := &gmail.Message{
		Raw: rawMessageDueño,
	}

	// 3. Enviar el correo al dueño
	_, err = srv.Users.Messages.Send("me", msgDueño).Do()
	if err != nil {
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

	// 4. Codificar y crear el mensaje para la mascota
	rawMessageMascota := encodeWeb64String(bodyMascota.String(), "Acceso concedido al historial de tu mascota", mascotaEmail)
	msgMascota := &gmail.Message{
		Raw: rawMessageMascota,
	}

	// 5. Enviar el correo a la mascota
	_, err = srv.Users.Messages.Send("me", msgMascota).Do()
	if err != nil {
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

	// 1. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// 2. Codificar y crear el mensaje para el dueño
	rawMessageDueño := encodeWeb64String(bodyDueño.String(), "Acceso denegado al historial de la mascota", to)
	msgDueño := &gmail.Message{
		Raw: rawMessageDueño,
	}

	// 3. Enviar el correo al dueño
	_, err = srv.Users.Messages.Send("me", msgDueño).Do()
	if err != nil {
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

	// 4. Codificar y crear el mensaje para la mascota
	rawMessageMascota := encodeWeb64String(bodyMascota.String(), "Acceso denegado al historial de tu mascota", mascotaEmail)
	msgMascota := &gmail.Message{
		Raw: rawMessageMascota,
	}

	// 5. Enviar el correo a la mascota
	_, err = srv.Users.Messages.Send("me", msgMascota).Do()
	if err != nil {
		log.Printf("Error al enviar el correo a la mascota: %v", err)
		return err
	}

	return nil
}

func EnviarCodigoReset(to string) error {
	var usuario models.Usuario
	// Buscar el usuario por email
	if err := setup.DB.Where("Email = ?", to).First(&usuario).Error; err != nil {
		log.Println("Error al buscar el email del usuario:", err)
		return err
	}

	// Generar el enlace único para la activación de la cuenta
	token, expiration, err := utils.GenerarToken128()
	if err != nil {
		log.Println("Error al generar el token:", err)
		return err
	}

	var id = utils.GenerarContraseña(6)

	// Almacenar el token en la base de datos
	newToken := models.Token{
		ID:        id,
		Email:     to,
		Token:     token,
		ExpiresAt: expiration,
		Used:      false,
	}

	if err := setup.DB.Create(&newToken).Error; err != nil {
		log.Println("Error al crear el token:", err)
		return err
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

	// 1. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// 2. Codificar y crear el mensaje
	rawMessage := encodeWeb64String(body.String(), "Solicitud de cambio de contraseña", to)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 3. Enviar el correo
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo de cambio de contraseña enviado exitosamente.")
	return nil
}

func EnviarCorreoConfirmacionPassword(to string) error {
	var usuario models.Usuario
	var veterinario models.Veterinarios
	var veterinaria models.Veterinarias

	// Buscar en la tabla mo.Usuario
	if err := setup.DB.Where("Email = ?", to).First(&usuario).Error; err == nil {
		// Si se encuentra el usuario en mo.Usuario
		return enviarCorreo(usuario.Nombre, to)
	}

	// Si no se encuentra en mo.Usuario, buscar en mo.Veterinarios
	if err := setup.DB.Where("Email = ?", to).First(&veterinario).Error; err == nil {
		// Si se encuentra el veterinario en mo.Veterinarios
		return enviarCorreo(veterinario.Nombre, to)
	}

	// Si no se encuentra en mo.Veterinarios, buscar en mo.Veterinarias
	if err := setup.DB.Where("Email = ?", to).First(&veterinaria).Error; err == nil {
		// Si se encuentra en mo.Veterinarias
		return enviarCorreo(veterinaria.Nombre, to)
	}

	// Si no se encuentra en ninguna tabla
	log.Println("Usuario no encontrado en ninguna de las tablas")
	return fmt.Errorf("usuario no encontrado en ninguna de las tablas")
}

// Función auxiliar para enviar el correo
func enviarCorreo(nombre, to string) error {
	// 1. Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/confirmacion-password.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// 2. Crear los datos para la plantilla
	data := struct {
		Nombre string
	}{
		Nombre: nombre,
	}

	// 3. Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// 4. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// 5. Codificar el mensaje en Base64
	subject := "Confirmación de cambio de contraseña"
	rawMessage := encodeWeb64String(body.String(), subject, to)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 6. Enviar el correo usando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo: %v", err)
		return err
	}

	log.Println("Correo enviado exitosamente.")
	return nil
}

func EnviarCorreoPromocion(veterinaria models.Veterinarias, nombre string, to string, imageUrls []string) error {
	log.Printf("Iniciando el envío de correo a: %s", to)

	// 1. Cargar la plantilla HTML para el correo
	tmpl, err := template.ParseFiles("templates/promotion-message.html") // Ajusta la ruta del archivo de plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla HTML: %v", err)
		return err
	}
	log.Printf("Plantilla HTML cargada exitosamente")

	// 2. Crear los datos para la plantilla
	data := struct {
		Nombre      string
		Veterinaria models.Veterinarias
		ImageUrls   []string
	}{
		Nombre:      nombre,
		Veterinaria: veterinaria,
		ImageUrls:   imageUrls, // Pasa las URLs de las imágenes
	}
	log.Printf("Datos de la plantilla preparados: Nombre=%s, Veterinaria=%s", nombre, veterinaria.Nombre)

	// 3. Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}
	log.Printf("Plantilla renderizada correctamente")

	// 4. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// 5. Codificar el mensaje en Base64
	subject := "Promoción Nueva"
	rawMessage := encodeWeb64String(body.String(), subject, to)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 6. Enviar el correo usando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo a %s: %v", to, err)
		return err
	}

	log.Printf("Correo enviado exitosamente a: %s", to)
	return nil
}

func EnviarCorreoReprogramacion(c *gin.Context) {
	var Cita models.Citas
	// Vincula los datos del JSON en la solicitud
	if err := c.ShouldBindJSON(&Cita); err != nil {
		log.Printf("Error al vincular los datos del JSON: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos", "details": err.Error()})
		return
	}

	// Buscar la veterinaria por email del cliente
	var veterinaria models.Veterinarias
	if err := setup.DB.Where("UIDVets = ?", Cita.UIDVets).First(&veterinaria).Error; err != nil {
		log.Println("Veterinaria no encontrada:", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "Veterinaria no encontrada"})
		return
	}

	log.Printf("Iniciando el envío de correo a: %s", veterinaria.Email)

	// Procesar la fecha y hora para el correo
	// Convertir la fecha y hora a formato "dd/mm/yyyy" y "hh:mm"
	// Supongo que `Cita.Fecha` es de tipo time.Time
	fechaFormateada := Cita.Fecha.Format("02/01/2006") // dd/mm/yyyy
	horaFormateada := Cita.Fecha.Format("15:04")       // hh:mm

	log.Printf("Fecha procesada: %s, Hora procesada: %s", fechaFormateada, horaFormateada)

	// Cargar la plantilla HTML para el correo
	tmpl, err := template.ParseFiles("templates/Rescheduling-request.html") // Ajusta la ruta del archivo de plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla HTML: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al cargar la plantilla HTML"})
		return
	}
	log.Printf("Plantilla HTML cargada exitosamente")

	// Crear los datos para la plantilla
	data := struct {
		Cita            models.Citas
		FechaFormateada string
		HoraFormateada  string
	}{
		Cita:            Cita,
		FechaFormateada: fechaFormateada,
		HoraFormateada:  horaFormateada,
	}

	// Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al procesar la plantilla"})
		return
	}
	log.Printf("Plantilla renderizada correctamente")

	// 4. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear servicio de Gmail"})
		return
	}

	// 5. Codificar el mensaje en Base64
	subject := "Solicitud de Reprogramación de Cita"
	rawMessage := encodeWeb64String(body.String(), subject, veterinaria.Email)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 6. Enviar el correo usando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo a %s: %v", veterinaria.Email, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al enviar el correo"})
		return
	}

	log.Printf("Correo enviado exitosamente a: %s", veterinaria.Email)
	c.JSON(http.StatusOK, gin.H{"message": "Correo enviado exitosamente a la veterinaria"})
}

func EnviarCorreoRecordatorio(Cita models.Citas) {
	// Buscar la veterinaria por UIDVets de la cita
	var veterinaria models.Veterinarias
	if err := setup.DB.Where("UIDVets = ?", Cita.UIDVets).First(&veterinaria).Error; err != nil {
		log.Println("Veterinaria no encontrada:", err)
		return
	}

	log.Printf("Iniciando el envío de correo a: %s", Cita.EmailCliente)

	// Procesar la fecha y hora para el correo
	// Convertir la fecha y hora a formato "dd/mm/yyyy" y "hh:mm"
	fechaFormateada := Cita.Fecha.Format("02/01/2006") // dd/mm/yyyy
	horaFormateada := Cita.Fecha.Format("15:04")       // hh:mm

	log.Printf("Fecha procesada: %s, Hora procesada: %s", fechaFormateada, horaFormateada)

	// Cargar la plantilla HTML para el correo
	tmpl, err := template.ParseFiles("templates/appointment-reminder.html") // Ajusta la ruta del archivo de plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla HTML: %v", err)
		return
	}
	log.Printf("Plantilla HTML cargada exitosamente")

	// Crear los datos para la plantilla
	data := struct {
		Veterinaria     models.Veterinarias
		Cita            models.Citas
		FechaFormateada string
		HoraFormateada  string
	}{
		Veterinaria:     veterinaria,
		Cita:            Cita,
		FechaFormateada: fechaFormateada,
		HoraFormateada:  horaFormateada,
	}

	// Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return
	}
	log.Printf("Plantilla renderizada correctamente")

	// 4. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return
	}

	// 5. Codificar el mensaje en Base64
	subject := "Recordatorio de Cita"
	rawMessage := encodeWeb64String(body.String(), subject, Cita.EmailCliente)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 6. Enviar el correo usando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo a %s: %v", Cita.EmailCliente, err)
		return
	}

	log.Printf("Correo enviado exitosamente a: %s", Cita.EmailCliente)
}

func EnviarCorreoProgramacion(Cita models.Citas) {
	// Buscar la veterinaria por UIDVets de la cita
	var veterinaria models.Veterinarias
	if err := setup.DB.Where("UIDVets = ?", Cita.UIDVets).First(&veterinaria).Error; err != nil {
		log.Println("Veterinaria no encontrada:", err)
		return
	}

	log.Printf("Iniciando el envío de correo a: %s", Cita.EmailCliente)

	// Procesar la fecha y hora para el correo
	// Convertir la fecha y hora a formato "dd/mm/yyyy" y "hh:mm"
	fechaFormateada := Cita.Fecha.Format("02/01/2006") // dd/mm/yyyy
	horaFormateada := Cita.Fecha.Format("15:04")       // hh:mm

	log.Printf("Fecha procesada: %s, Hora procesada: %s", fechaFormateada, horaFormateada)

	// Cargar la plantilla HTML para el correo
	tmpl, err := template.ParseFiles("templates/appointment-scheduled.html") // Ajusta la ruta del archivo de plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla HTML: %v", err)
		return
	}
	log.Printf("Plantilla HTML cargada exitosamente")

	// Crear los datos para la plantilla
	data := struct {
		Veterinaria     models.Veterinarias
		Cita            models.Citas
		FechaFormateada string
		HoraFormateada  string
	}{
		Veterinaria:     veterinaria,
		Cita:            Cita,
		FechaFormateada: fechaFormateada,
		HoraFormateada:  horaFormateada,
	}

	// Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return
	}
	log.Printf("Plantilla renderizada correctamente")

	// 4. Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return
	}

	// 5. Codificar el mensaje en Base64
	subject := "Cita Programada"
	rawMessage := encodeWeb64String(body.String(), subject, Cita.EmailCliente)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// 6. Enviar el correo usando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo a %s: %v", Cita.EmailCliente, err)
		return
	}

	log.Printf("Correo enviado exitosamente a: %s", Cita.EmailCliente)
}

func EnviarCodigoVenta(to, codigo, nombre string) error {
	// Cargar la plantilla HTML
	tmpl, err := template.ParseFiles("templates/codigo-Compra.html") // Ajusta el nombre de la plantilla
	if err != nil {
		log.Printf("Error al cargar la plantilla: %v", err)
		return err
	}

	// Crear los datos para la plantilla
	data := struct {
		Codigo string
		Nombre string
	}{
		Codigo: codigo,
		Nombre: nombre,
	}

	// Renderizar la plantilla con los datos proporcionados
	var body bytes.Buffer
	err = tmpl.Execute(&body, data)
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		return err
	}

	// Autenticarse usando cuenta de servicio + impersonar noreply@piimtag.com
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		return err
	}

	// Codificar el mensaje en Base64
	subject := "Gracias por tu compra"
	rawMessage := encodeWeb64String(body.String(), subject, to)
	msg := &gmail.Message{
		Raw: rawMessage,
	}

	// Enviar el correo utilizando "me" como el usuario impersonado
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo a %s: %v", to, err)
		return err
	}

	log.Println("Correo de compra de placa enviado exitosamente.")
	return nil
}

func EnviarQRHandler(c *gin.Context) {
	var req struct {
		Email   string `json:"email"`
		QRImage string `json:"qrImage"`
		Nombre  string `json:"nombre"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error al leer el cuerpo"})
		return
	}

	// Decodificar imagen base64
	base64Data := strings.Split(req.QRImage, ",")[1]
	imageData, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al decodificar la imagen"})
		return
	}

	// Crear archivo temporal de la imagen
	tempFileName := fmt.Sprintf("qr_temp_%s.png", req.Nombre)
	if err := os.WriteFile(tempFileName, imageData, 0644); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar la imagen temporal"})
		return
	}
	defer os.Remove(tempFileName)

	// Leer la plantilla HTML
	tmpl, err := template.ParseFiles("templates/qr-email.html")
	if err != nil {
		log.Printf("Error al cargar la plantilla HTML: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al procesar plantilla"})
		return
	}

	// Renderizar la plantilla
	var body bytes.Buffer
	err = tmpl.Execute(&body, struct {
		Nombre string
	}{
		Nombre: req.Nombre,
	})
	if err != nil {
		log.Printf("Error al ejecutar la plantilla: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al renderizar plantilla"})
		return
	}

	// Leer el archivo temporal de imagen para adjuntarlo
	imageBytes, err := os.ReadFile(tempFileName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al leer imagen temporal"})
		return
	}

	// Crear mensaje MIME con imagen embebida
	var email bytes.Buffer
	writer := multipart.NewWriter(&email)

	// Encabezados MIME
	boundary := writer.Boundary()
	headers := make(map[string]string)
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = fmt.Sprintf(`multipart/related; boundary="%s"`, boundary)
	headers["To"] = req.Email
	headers["From"] = "noreply@piimtag.com"
	subject := "Código QR de tu mascota"
	encodedSubject := mime.QEncoding.Encode("utf-8", subject)
	encodedSubject = fmt.Sprintf("=?utf-8?Q?%s?=", encodedSubject)
	headers["Subject"] = encodedSubject

	for k, v := range headers {
		fmt.Fprintf(&email, "%s: %s\r\n", k, v)
	}
	email.WriteString("\r\n")

	// Parte HTML
	htmlPart, _ := writer.CreatePart(textproto.MIMEHeader{
		"Content-Type": {"text/html; charset=UTF-8"},
	})
	htmlContent := strings.ReplaceAll(body.String(), "{{QRImageCID}}", "cid:qrImage")
	htmlPart.Write([]byte(htmlContent))

	// Parte imagen embebida
	imagePart, _ := writer.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {"image/png"},
		"Content-Transfer-Encoding": {"base64"},
		"Content-ID":                {"<qrImage>"},
		"Content-Disposition":       {"inline; filename=\"qr.png\""},
	})
	encoded := make([]byte, base64.StdEncoding.EncodedLen(len(imageBytes)))
	base64.StdEncoding.Encode(encoded, imageBytes)
	imagePart.Write(encoded)

	writer.Close()

	// Autenticarse con la API de Gmail
	srv, err := getServiceWithImpersonation("noreply@piimtag.com")
	if err != nil {
		log.Printf("Error al crear servicio de Gmail: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al autenticar"})
		return
	}

	// Enviar correo
	msg := &gmail.Message{
		Raw: base64.URLEncoding.EncodeToString(email.Bytes()),
	}
	_, err = srv.Users.Messages.Send("me", msg).Do()
	if err != nil {
		log.Printf("Error al enviar el correo a %s: %v", req.Email, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al enviar el correo"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Correo enviado exitosamente"})
}
