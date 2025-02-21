package stripe

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"time"

	mo "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	utils "Vet-Unificado/Vet/Utils"
	em "Vet-Unificado/Vet/emailServices"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/webhook"
)

// HandleStripeWebhook maneja los eventos recibidos por el webhook de Stripe
func HandleStripeWebhook(c *gin.Context) {
	// Leer el cuerpo de la solicitud
	body, err := ioutil.ReadAll(c.Request.Body)
	if err != nil {
		// Registra el error y responde
		fmt.Printf("Error al leer el cuerpo del webhook: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error al leer el cuerpo"})
		return
	}

	// Imprimir el cuerpo para depuración
	fmt.Printf("Cuerpo del webhook recibido: %s\n", string(body))

	// Obtener el secret del webhook desde las variables de entorno
	webhookSecret := os.Getenv("WEBHOOK_SECRET")
	if webhookSecret == "" {
		fmt.Println("Error: WEBHOOK_SECRET no configurado")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "WEBHOOK_SECRET no configurado"})
		return
	}
	fmt.Printf("Webhook secret obtenido correctamente\n")

	// Verificar la firma del webhook
	event, err := webhook.ConstructEventWithOptions(
		body,
		c.GetHeader("Stripe-Signature"),
		webhookSecret,
		webhook.ConstructEventOptions{
			IgnoreAPIVersionMismatch: true,
		},
	)
	if err != nil {
		// Registra el error en la verificación de firma
		fmt.Printf("Error al verificar la firma del webhook: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Error al verificar la firma del webhook"})
		return
	}
	fmt.Println("Firma del webhook verificada correctamente")

	// Procesar el evento según el tipo
	switch event.Type {
	case "checkout.session.completed":
		// El pago de la sesión de Checkout fue exitoso
		var session stripe.CheckoutSession
		err := json.Unmarshal(event.Data.Raw, &session)
		if err != nil {
			// Registra el error en el unmarshalling del evento
			fmt.Printf("Error al decodificar el evento: %v\n", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Error al decodificar el evento"})
			return
		}

		// Registra los detalles de la sesión para depuración
		fmt.Printf("Evento checkout.session.completed recibido\n")
		fmt.Printf("Session ID: %s\n", session.ID)
		fmt.Printf("PaymentStatus: %s\n", session.PaymentStatus)
		fmt.Printf("Metadata: %v\n", session.Metadata)

		// Verificar si es un pago exitoso y el tipo de orden
		if session.PaymentStatus == "paid" {
			// Usamos la metadata para identificar qué tipo de pago es
			orderType := session.Metadata["order_type"]
			fmt.Printf("Tipo de orden: %s\n", orderType)

			// Ejecutar acciones según el tipo de pago
			switch orderType {
			case "Placa":
				// Lógica para procesar pagos de productos
				err := handleProductPayment(session)
				if err != nil {
					// Registra el error al procesar el pago del producto
					fmt.Printf("Error al procesar el pago del producto: %v\n", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al procesar el pago del producto"})
					return
				}
				fmt.Printf("Pago exitoso para producto: %v\n", session.ID)
			case "donation":
				// Lógica para procesar pagos de donaciones
				err := handleDonationPayment(session)
				if err != nil {
					// Registra el error al procesar la donación
					fmt.Printf("Error al procesar la donación: %v\n", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al procesar la donación"})
					return
				}
				fmt.Printf("Pago exitoso para donación: %v\n", session.ID)
			default:
				// Si el tipo de pago no requiere acciones adicionales, puedes solo registrar el evento
				fmt.Printf("Pago exitoso para una sesión desconocida: %v\n", session.ID)
			}
		}
	default:
		// Evento desconocido
		fmt.Printf("Evento desconocido recibido: %v\n", event.Type)
	}

	// Responde con un código 200 OK para que Stripe sepa que el webhook fue recibido correctamente
	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

// Función para manejar el pago exitoso de un producto
func handleProductPayment(session stripe.CheckoutSession) error {
	sessionID := session.ID
	email := session.Metadata["email"]
	nombre := session.Metadata["nombre"]

	// Llamamos a agregarCompra y manejamos el error que pueda retornar
	err := agregarCompra(sessionID, nombre, email)
	if err != nil {
		return fmt.Errorf("error guardando la compra: %v", err)
	}

	return nil
}

// Función para agregar la compra a la base de datos y manejar posibles errores
func agregarCompra(sesion string, nombre string, email string) error {
	// Generar un código de 6 caracteres para la compra
	var codigo = utils.GenerarContraseña(6)

	// Crear una instancia del objeto Placas con los datos
	placas := mo.Placas{
		StripeID:    sesion,
		Email:       email,
		Nombre:      nombre,
		FechaCompra: time.Now(),
		Codigo:      codigo,
		Status:      false,
	}

	// Intentamos insertar un nuevo registro en la base de datos
	if err := setup.DB.Create(&placas).Error; err != nil {
		// Si ocurre un error, lo devolvemos
		return fmt.Errorf("error al agregar la compra a la base de datos: %v", err)
	}

	em.EnviarCodigoVenta(email, codigo, nombre)

	// Si la inserción es exitosa, podemos registrar un mensaje
	log.Println("Compra registrada exitosamente.")
	return nil
}

func AgregarCompraVet(c *gin.Context) {
	var compra mo.CompraRequest

	// Decodificar el cuerpo JSON de la solicitud
	if err := c.ShouldBindJSON(&compra); err != nil {
		c.JSON(400, gin.H{
			"error": fmt.Sprintf("Error al leer los datos: %v", err),
		})
		return
	}

	// Generar un código de 6 caracteres para la compra
	var codigo = utils.GenerarContraseña(6)

	var Veterinaria mo.Veterinarias
	// Busca al usuario por su correo electrónico
	if err := setup.DB.Where("UIDVets = ? ", compra.UIDVets).First(&Veterinaria).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mascota no encontrada"})
		return
	}

	var StripeID = compra.UIDVets + codigo

	// Crear una instancia del objeto Placas con los datos recibidos
	placas := mo.Placas{
		StripeID:     StripeID,
		Email:        compra.Email,
		Nombre:       compra.Nombre,
		Veterinaria:  Veterinaria.Nombre,
		FechaCompra:  time.Now(),
		FechaEntrega: time.Now(),
		Codigo:       codigo,
		Status:       true,          // Asumimos que la compra está completada (entregada)
		UIDTag:       compra.UIDTag, // Usamos UIDTag del JSON
	}

	// Intentamos insertar un nuevo registro en la base de datos
	if err := setup.DB.Create(&placas).Error; err != nil {
		// Si ocurre un error, lo devolvemos
		c.JSON(500, gin.H{
			"error": fmt.Sprintf("Error al agregar la compra a la base de datos: %v", err),
		})
		return
	}

	// Registrar mensaje de éxito
	log.Println("Compra registrada exitosamente.")

	// Devolver una respuesta exitosa
	c.JSON(201, gin.H{
		"message": "Compra registrada exitosamente",
	})
}

// Función para manejar el pago exitoso de una donación
func handleDonationPayment(session stripe.CheckoutSession) error {
	// Lógica para procesar el pago de una donación (ej. enviar recibo, registrar la donación)
	fmt.Println("Procesando donación para la sesión:", session.ID)

	// Aquí también puedes hacer lo necesario para procesar una donación, como registrar en una base de datos
	// Ejemplo:
	// err := database.RecordDonation(session.ID, session.AmountTotal)
	// if err != nil {
	//     return fmt.Errorf("error registrando la donación: %v", err)
	// }

	return nil
}
