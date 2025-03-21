package stripe

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/checkout/session"
)

func generateRandomCode(length int) (string, error) {
	// Generar un slice de bytes aleatorios
	bytes := make([]byte, length)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	// Convertir los bytes aleatorios a una cadena hexadecimal
	return hex.EncodeToString(bytes), nil
}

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

	var priceID = "price_1QsV8MBe4BJQG7LlRrlC38xq" // Reemplaza con tu precio real
	fmt.Printf("Using priceID: %s\n", priceID)     // Debugging: Imprime el priceID

	randomCode, err := generateRandomCode(32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error generating random code"})
		return
	}

	// Aquí usas metadata para identificar qué tipo de pago es
	metadata := map[string]string{
		"order_type": "Placa",
		"nombre":     inputData.Nombre,
		"email":      inputData.Email,
	}
	fmt.Printf("Metadata: %+v\n", metadata) // Debugging: Muestra el mapa de metadata

	successURL := fmt.Sprintf("https://piimtag.com/success/Placa/%s/%s", randomCode, inputData.Email)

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
		SuccessURL: stripe.String(successURL),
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

func HandleCheckoutSuscripcion3(c *gin.Context) {
	var inputData struct {
		Nombre   string `json:"nombre"`
		Email    string `json:"email"`
		Telefono string `json:"telefono"`
	}

	// Parsear el cuerpo JSON de la solicitud
	if err := c.ShouldBindJSON(&inputData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON input"})
		fmt.Printf("Error parsing JSON: %v\n", err) // Debugging: Muestra el error de parsing
		return
	}

	// Imprimir los datos recibidos
	fmt.Printf("Received data: Nombre=%s, Email=%s\n", inputData.Nombre, inputData.Email)

	var priceID = "price_1R2KuqBe4BJQG7Ll4sdyC2Ol" // Reemplaza con tu precio real
	fmt.Printf("Using priceID: %s\n", priceID)     // Debugging: Imprime el priceID

	// Generar un código aleatorio de 32 caracteres
	randomCode, err := generateRandomCode(32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error generating random code"})
		return
	}

	// Aquí usas metadata para identificar qué tipo de pago es
	metadata := map[string]string{
		"order_type": "Suscripcion3",
		"nombre":     inputData.Nombre,
		"email":      inputData.Email,
		"telefono":   inputData.Telefono,
	}
	fmt.Printf("Metadata: %+v\n", metadata) // Debugging: Muestra el mapa de metadata

	successURL := fmt.Sprintf("https://piimtag.com/success/Suscripcion/%s/%s", randomCode, inputData.Email)

	// Crear la sesión de Stripe Checkout
	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		SuccessURL: stripe.String(successURL), // SuccessURL con el código aleatorio y el email
		CancelURL:  stripe.String("https://piimtag.com/cancel"),
		Metadata:   metadata, // Metadata que indica el tipo de pago
	}

	// Crear la sesión
	sess, err := session.New(params)
	if err != nil {
		fmt.Printf("Error creating checkout session: %v\n", err) // Debugging: Muestra el error al crear la sesión
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error initiating payment"})
		return
	}

	// Devolver la URL de Stripe Checkout al cliente como JSON
	c.JSON(http.StatusOK, gin.H{
		"checkout_url": sess.URL,
	})
}

func HandleCheckoutSuscripcion6(c *gin.Context) {
	var inputData struct {
		Nombre   string `json:"nombre"`
		Email    string `json:"email"`
		Telefono string `json:"telefono"`
	}

	// Parsear el cuerpo JSON de la solicitud
	if err := c.ShouldBindJSON(&inputData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON input"})
		fmt.Printf("Error parsing JSON: %v\n", err) // Debugging: Muestra el error de parsing
		return
	}

	// Imprimir los datos recibidos
	fmt.Printf("Received data: Nombre=%s, Email=%s\n", inputData.Nombre, inputData.Email)

	var priceID = "price_1R2KuqBe4BJQG7LlqDp6t9eU" // Reemplaza con tu precio real
	fmt.Printf("Using priceID: %s\n", priceID)     // Debugging: Imprime el priceID

	// Generar un código aleatorio de 32 caracteres
	randomCode, err := generateRandomCode(32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error generating random code"})
		return
	}

	// Aquí usas metadata para identificar qué tipo de pago es
	metadata := map[string]string{
		"order_type": "Suscripcion6",
		"nombre":     inputData.Nombre,
		"email":      inputData.Email,
		"telefono":   inputData.Telefono,
	}
	fmt.Printf("Metadata: %+v\n", metadata) // Debugging: Muestra el mapa de metadata

	successURL := fmt.Sprintf("https://piimtag.com/success/Suscripcion/%s/%s", randomCode, inputData.Email)

	// Crear la sesión de Stripe Checkout
	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		SuccessURL: stripe.String(successURL), // SuccessURL con el código aleatorio y el email
		CancelURL:  stripe.String("https://piimtag.com/cancel"),
		Metadata:   metadata, // Metadata que indica el tipo de pago
	}

	// Crear la sesión
	sess, err := session.New(params)
	if err != nil {
		fmt.Printf("Error creating checkout session: %v\n", err) // Debugging: Muestra el error al crear la sesión
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error initiating payment"})
		return
	}

	// Devolver la URL de Stripe Checkout al cliente como JSON
	c.JSON(http.StatusOK, gin.H{
		"checkout_url": sess.URL,
	})
}

func HandleCheckoutSuscripcion1(c *gin.Context) {
	var inputData struct {
		Nombre   string `json:"nombre"`
		Email    string `json:"email"`
		Telefono string `json:"telefono"`
	}

	// Parsear el cuerpo JSON de la solicitud
	if err := c.ShouldBindJSON(&inputData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON input"})
		fmt.Printf("Error parsing JSON: %v\n", err) // Debugging: Muestra el error de parsing
		return
	}

	// Imprimir los datos recibidos
	fmt.Printf("Received data: Nombre=%s, Email=%s\n", inputData.Nombre, inputData.Email)

	var priceID = "price_1R2KuqBe4BJQG7LlyTSPWv35" // Reemplaza con tu precio real
	fmt.Printf("Using priceID: %s\n", priceID)     // Debugging: Imprime el priceID

	// Generar un código aleatorio de 32 caracteres
	randomCode, err := generateRandomCode(32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error generating random code"})
		return
	}

	// Aquí usas metadata para identificar qué tipo de pago es
	metadata := map[string]string{
		"order_type": "Suscripcion1",
		"nombre":     inputData.Nombre,
		"email":      inputData.Email,
		"telefono":   inputData.Telefono,
	}
	fmt.Printf("Metadata: %+v\n", metadata) // Debugging: Muestra el mapa de metadata

	successURL := fmt.Sprintf("https://piimtag.com/success/Suscripcion/%s/%s", randomCode, inputData.Email)

	// Crear la sesión de Stripe Checkout
	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		SuccessURL: stripe.String(successURL), // SuccessURL con el código aleatorio y el email
		CancelURL:  stripe.String("https://piimtag.com/cancel"),
		Metadata:   metadata, // Metadata que indica el tipo de pago
	}

	// Crear la sesión
	sess, err := session.New(params)
	if err != nil {
		fmt.Printf("Error creating checkout session: %v\n", err) // Debugging: Muestra el error al crear la sesión
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error initiating payment"})
		return
	}

	// Devolver la URL de Stripe Checkout al cliente como JSON
	c.JSON(http.StatusOK, gin.H{
		"checkout_url": sess.URL,
	})
}
