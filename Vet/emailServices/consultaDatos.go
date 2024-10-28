package emailservices

import (
	"bytes"
	"context"
	"fmt"
	"time"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	utils "Vet-Unificado/Vet/Utils"
	"Vet-Unificado/Vet/helpers"

	"github.com/go-playground/validator/v10"
	"github.com/mailersend/mailersend-go"
)

func SendNotificationEmail(ctx context.Context, payload models.RequestPayload) error {
	// Validar el payload
	validate := validator.New()
	err := validate.Struct(payload)
	if err != nil {
		return err
	}

	// Generar el enlace de Google Maps
	mapLink := utils.GenerarLinkGoogleMaps(payload.Latitude, payload.Longitude)

	// Crear datos del email
	data := make(map[string]string)
	data["type"] = "notification"
	data["subject"] = "Notificación de Consulta de Datos de Mascota"
	data["email"] = payload.Email
	data["name"] = payload.OwnerName
	data["mapLink"] = mapLink

	// Contenido del email
	data["notificationSubject"] = "Consulta de Datos de Mascota"
	data["notificationMsg"] = fmt.Sprintf("Hola <b>%s</b>,<br><br> Se ha consultado la información de tu mascota. Puedes ver la ubicación en el siguiente enlace:", payload.OwnerName)
	data["mapLinkText"] = "Ver en Google Maps"

	t, err := helpers.GetTemplate(data)
	if err != nil {
		return err
	}

	// Obtener los datos de la plantilla
	templateData := helpers.GetTemplateData(data)
	var doc bytes.Buffer
	err = t.Execute(&doc, templateData)
	if err != nil {
		return err
	}

	// Definir la estructura del email
	from := "no-reply@support-komenzal.com"
	to := []string{payload.Email}
	subject := data["subject"]
	htmlBody := doc.String()
	textBody := "Consulta de Datos de Mascota"

	return sendEmailMailersend(from, to, subject, htmlBody, textBody, ctx)
}

func sendEmailMailersend(from string, to []string, subject string, htmlBody string, textBody string, ctx context.Context) error {
	ms := mailersend.NewMailersend(setup.Apikey)

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	fromStruct := mailersend.From{
		Name:  "Komenzal",
		Email: from,
	}

	recipients := []mailersend.Recipient{
		{
			Email: to[0],
		},
	}

	message := ms.Email.NewMessage()
	message.SetFrom(fromStruct)
	message.SetRecipients(recipients)
	message.SetSubject(subject)
	message.SetHTML(htmlBody)
	message.SetText(textBody)

	res, err := ms.Email.Send(ctx, message)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	fmt.Printf("Email sent successfully, message ID: %s\n", res.Header.Get("x-message-id"))
	return nil
}
