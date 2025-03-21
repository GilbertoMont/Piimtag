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

		// Verificar si es un pago exitoso y el tipo de orden
		if session.PaymentStatus == "paid" {
			// Usamos la metadata para identificar qué tipo de pago es
			orderType := session.Metadata["order_type"]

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
			case "Suscripcion1":
				// Lógica para procesar pagos de suscripción anual
				err := handleSubscriptionPayment(session, "Anual")
				if err != nil {
					// Registra el error al procesar la suscripción
					fmt.Printf("Error al procesar la suscripción: %v\n", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al procesar la suscripción"})
					return
				}
				fmt.Printf("Pago exitoso para suscripción anual: %v\n", session.ID)
			case "Suscripcion3":
				// Lógica para procesar pagos de suscripción trimestral
				err := handleSubscriptionPayment(session, "Trimestral")
				if err != nil {
					// Registra el error al procesar la suscripción
					fmt.Printf("Error al procesar la suscripción: %v\n", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al procesar la suscripción"})
					return
				}
				fmt.Printf("Pago exitoso para suscripción trimestral: %v\n", session.ID)
			case "Suscripcion6":
				// Lógica para procesar pagos de suscripción semestral
				err := handleSubscriptionPayment(session, "Semestral")
				if err != nil {
					// Registra el error al procesar la suscripción
					fmt.Printf("Error al procesar la suscripción: %v\n", err)
					c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al procesar la suscripción"})
					return
				}
				fmt.Printf("Pago exitoso para suscripción semestral: %v\n", session.ID)
			default:
				// Si el tipo de pago no requiere acciones adicionales, puedes solo registrar el evento
				fmt.Printf("Pago exitoso para una sesión desconocida: %v\n", session.ID)
			}
		}
	case "invoice.payment_succeeded":
		var invoice stripe.Invoice
		err := json.Unmarshal(event.Data.Raw, &invoice)
		if err != nil {
			fmt.Printf("Error al decodificar el evento: %v\n", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Error al decodificar el evento"})
			return
		}

		// Obtener el ID de la suscripción y el periodo final (period_end)
		suscripcionID := invoice.Subscription.ID
		tipo := invoice.AmountDue
		fmt.Println(tipo)

		// Llamar a la función de actualización
		err = actualizarSuscripcion(suscripcionID, tipo) // Aquí se puede pasar el tipo de suscripción según sea necesario
		if err != nil {
			fmt.Printf("Error al actualizar la suscripción: %v\n", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al actualizar la suscripción"})
			return
		}
		fmt.Println("Suscripción actualizada exitosamente.")

	default:
		// Evento desconocido
		fmt.Printf("Evento desconocido recibido: %v\n", event.Type)
	}

	// Responde con un código 200 OK para que Stripe sepa que el webhook fue recibido correctamente
	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func HandleRedirectToSuccessPage(c *gin.Context) {
	// Obtener el orderType y la session ID desde la URL
	orderType := c.Param("orderType") // "orderType" es el nombre del parámetro en la URL
	randomCode := c.Param("randomCode")
	email := c.Param("email") // "sessionID" es el ID de la sesión de Stripe en la URL

	// Usamos la estructura de plantillas de Gin para renderizar páginas HTML
	var templateName string

	// Definir la plantilla que se va a renderizar basada en el tipo de orden
	switch orderType {
	case "Placa":
		// Usar la plantilla para el tipo "Placa"
		templateName = "success.html"
	case "Suscripcion":
		var suscripcion mo.Suscripciones // Supongamos que esta es la estructura que representa la tabla Suscripciones
		err := setup.DB.Where("Email = ?", email).First(&suscripcion).Error

		if err != nil {
			// Si no se encuentra la suscripción con el sessionID, redirigir a una página de error
			fmt.Printf("Error: No se encontró la suscripción para la sessionID %s\n", email)
			c.JSON(http.StatusNotFound, gin.H{"error": "Suscripción no encontrada"})
			return
		}
		// Usar la plantilla para el tipo "Suscripcion3"
		templateName = "register-Veterinaria.html"
	default:
		// Usar la plantilla genérica
		templateName = "success.html"
	}

	// Imprimir para depuración
	fmt.Printf("Renderizando la página de éxito: %s\n", templateName)

	// Renderizar la plantilla HTML
	c.HTML(http.StatusOK, templateName, gin.H{
		"orderType":  orderType, // Puedes pasar variables a la plantilla si lo necesitas
		"randomCode": randomCode,
		"email":      email, // Pasar el sessionID a la plantilla si es necesario
	})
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

func handleSubscriptionPayment(session stripe.CheckoutSession, tipo string) error {
	subscriptionID := session.Subscription.ID
	email := session.Metadata["email"]
	nombre := session.Metadata["nombre"]
	telefono := session.Metadata["telefono"]

	// Calcular la fecha de suscripción (actual)
	fechaSuscripcion := time.Now()

	// Inicializar la variable fechaVencimiento
	var fechaVencimiento time.Time

	// Establecer la fecha de vencimiento según el tipo de suscripción
	switch tipo {
	case "Trimestral":
		fechaVencimiento = fechaSuscripcion.AddDate(0, 3, 0) // 3 meses
	case "Semestral":
		fechaVencimiento = fechaSuscripcion.AddDate(0, 6, 0) // 6 meses
	case "Anual":
		fechaVencimiento = fechaSuscripcion.AddDate(1, 0, 0) // 12 meses
	default:
		return fmt.Errorf("tipo de suscripción no válido: %s", tipo)
	}

	// Llamamos a agregarSuscripcion y manejamos el error que pueda retornar
	err := agregarSuscripcion(subscriptionID, nombre, email, telefono, fechaSuscripcion, fechaVencimiento, tipo)
	if err != nil {
		return fmt.Errorf("error guardando la suscripción: %v", err)
	}

	return nil
}

func agregarSuscripcion(subscriptionID string, nombre string, email string, telefono string, fechaSuscripcion time.Time, fechaVencimiento time.Time, tipo string) error {
	// Crear una instancia del objeto Suscripciones con los datos
	suscripcion := mo.Suscripciones{
		SuscripcionID:    subscriptionID,
		Nombre:           nombre,
		Email:            email,
		Telefono:         telefono,
		FechaSuscripcion: fechaSuscripcion,
		FechaVencimiento: fechaVencimiento,
		Tipo:             tipo,
	}

	// Intentamos insertar un nuevo registro en la base de datos
	if err := setup.DB.Create(&suscripcion).Error; err != nil {
		// Si ocurre un error, lo devolvemos
		return fmt.Errorf("error al agregar la suscripción a la base de datos: %v", err)
	}

	// Si la inserción es exitosa, podemos registrar un mensaje
	log.Println("Suscripción registrada exitosamente.")
	return nil
}

func actualizarSuscripcion(suscripcionID string, tipo int64) error {
	var fechaVencimiento time.Time
	var tipoStr string

	// Buscar la suscripción en la base de datos usando el SuscripcionID
	var suscripcion mo.Suscripciones
	if err := setup.DB.Where("SuscripcionID = ?", suscripcionID).First(&suscripcion).Error; err != nil {
		// Si no se encuentra la suscripción, devolver un error
		return fmt.Errorf("suscripción no encontrada: %v", err)
	}

	switch tipo {
	case 199900:
		fechaVencimiento = suscripcion.FechaVencimiento.AddDate(0, 3, 0) // 3 meses
		tipoStr = "Trimestral"
	case 379900:
		fechaVencimiento = suscripcion.FechaVencimiento.AddDate(0, 6, 0) // 6 meses
		tipoStr = "Semestral"
	case 699900:
		fechaVencimiento = suscripcion.FechaVencimiento.AddDate(1, 0, 0) // 12 meses
		tipoStr = "Anual"
	default:
		return fmt.Errorf("tipo de suscripción no válido: %s", tipo)
	}

	// Actualizar la fecha de vencimiento y el tipo de suscripción
	suscripcion.FechaVencimiento = fechaVencimiento
	suscripcion.Tipo = tipoStr

	// Actualizar la suscripción en la base de datos
	if err := setup.DB.Save(&suscripcion).Error; err != nil {
		// Si ocurre un error al guardar, devolverlo
		return fmt.Errorf("error al actualizar la suscripción: %v", err)
	}

	// Si todo sale bien, registrar el éxito
	log.Println("Suscripción actualizada exitosamente.")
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

	// Buscar el inventario de la veterinaria para esa placa
	var inventario mo.Inventario
	if err := setup.DB.Where("UIDVets = ? AND Sucursal = ?", compra.UIDVets, Veterinaria.Nombre).First(&inventario).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Inventario no encontrado"})
		return
	}

	// Verificar si hay suficiente stock disponible
	if inventario.Stock > 0 {
		// Restar 1 de Stock y sumar 1 a Entregadas
		inventario.Stock -= 1
		inventario.Ventas += 1

		// Intentar guardar los cambios en el inventario
		if err := setup.DB.Save(&inventario).Error; err != nil {
			c.JSON(500, gin.H{
				"error": fmt.Sprintf("Error al actualizar el inventario: %v", err),
			})
			return
		}
	} else {
		// Si no hay suficiente stock, devolver un error
		c.JSON(http.StatusBadRequest, gin.H{"error": "No hay suficiente stock disponible"})
		return
	}

	// Registrar mensaje de éxito
	log.Println("Compra registrada exitosamente.")

	// Devolver una respuesta exitosa
	c.JSON(201, gin.H{
		"message": "Compra registrada exitosamente",
	})
}
