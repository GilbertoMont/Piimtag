package stripe

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/checkout/session"
)

func HandleCheckoutPrueba(c *gin.Context) {
	var inputData struct {
		Nombre string `json:"nombre"`
		Email  string `json:"email"`
	}

	// Parsear el cuerpo JSON de la solicitud
	if err := c.ShouldBindJSON(&inputData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON input"})
		fmt.Printf("Error parsing JSON: %v\n", err) // Debugging: Muestra el error de parsing
		return
	}

	// Imprimir los datos recibidos
	fmt.Printf("Received data: Nombre=%s, Email=%s\n", inputData.Nombre, inputData.Email)

	var priceID = "price_1PtCANBe4BJQG7LlhZOJ32WP" // Reemplaza con tu precio real
	fmt.Printf("Using priceID: %s\n", priceID)     // Debugging: Imprime el priceID

	// Aquí usas metadata para identificar qué tipo de pago es
	metadata := map[string]string{
		"order_type": "Placa",
		"nombre":     inputData.Nombre,
		"email":      inputData.Email,
	}
	fmt.Printf("Metadata: %+v\n", metadata) // Debugging: Muestra el mapa de metadata

	// Crear la sesión de Stripe Checkout
	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL: stripe.String("https://piimtag.com/success"),
		CancelURL:  stripe.String("https://piimtag.com/cancel"),
		Metadata:   metadata, // Metadata que indica el tipo de pago
	}

	// Imprimir los parámetros de la sesión antes de crearla
	fmt.Printf("Session parameters: %+v\n", params) // Debugging: Muestra los parámetros de la sesión

	// Crear la sesión
	sess, err := session.New(params)
	if err != nil {
		fmt.Printf("Error creating checkout session: %v\n", err) // Debugging: Muestra el error al crear la sesión
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error initiating payment"})
		return
	}

	// Imprimir la URL de la sesión de Stripe
	fmt.Printf("Checkout session created successfully. Session URL: %s\n", sess.URL) // Debugging: Muestra la URL de la sesión

	// Devolver la URL de Stripe Checkout al cliente como JSON
	c.JSON(http.StatusOK, gin.H{
		"checkout_url": sess.URL,
	})
}

func HandleCheckoutReposicion(c *gin.Context) {
	var inputData struct {
		Nombre string `json:"nombre"`
		Email  string `json:"email"`
	}

	// Parsear el cuerpo JSON de la solicitud
	if err := c.ShouldBindJSON(&inputData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON input"})
		fmt.Printf("Error parsing JSON: %v\n", err) // Debugging: Muestra el error de parsing
		return
	}

	// Imprimir los datos recibidos
	fmt.Printf("Received data: Nombre=%s, Email=%s\n", inputData.Nombre, inputData.Email)

	var priceID = "price_1PtCANBe4BJQG7LlhZOJ32WP" // Reemplaza con tu precio real
	fmt.Printf("Using priceID: %s\n", priceID)     // Debugging: Imprime el priceID

	// Aquí usas metadata para identificar qué tipo de pago es
	metadata := map[string]string{
		"order_type": "Placa",
		"nombre":     inputData.Nombre,
		"email":      inputData.Email,
	}
	fmt.Printf("Metadata: %+v\n", metadata) // Debugging: Muestra el mapa de metadata

	// Crear la sesión de Stripe Checkout
	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL: stripe.String("https://piimtag.com/success"),
		CancelURL:  stripe.String("https://piimtag.com/cancel"),
		Metadata:   metadata, // Metadata que indica el tipo de pago
	}

	// Imprimir los parámetros de la sesión antes de crearla
	fmt.Printf("Session parameters: %+v\n", params) // Debugging: Muestra los parámetros de la sesión

	// Crear la sesión
	sess, err := session.New(params)
	if err != nil {
		fmt.Printf("Error creating checkout session: %v\n", err) // Debugging: Muestra el error al crear la sesión
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error initiating payment"})
		return
	}

	// Imprimir la URL de la sesión de Stripe
	fmt.Printf("Checkout session created successfully. Session URL: %s\n", sess.URL) // Debugging: Muestra la URL de la sesión

	// Devolver la URL de Stripe Checkout al cliente como JSON
	c.JSON(http.StatusOK, gin.H{
		"checkout_url": sess.URL,
	})
}
