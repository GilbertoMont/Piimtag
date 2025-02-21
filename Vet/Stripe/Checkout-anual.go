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
		return
	}

	var priceID = "price_1PtCANBe4BJQG7LlhZOJ32WP" // Reemplaza con tu precio real

	// Aquí usas metadata para identificar qué tipo de pago es
	metadata := map[string]string{
		"order_type": "Placa",
		"nombre":     inputData.Nombre,
		"email":      inputData.Email,
	}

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

	// Crear la sesión
	sess, err := session.New(params)
	if err != nil {
		fmt.Printf("Error creating checkout session: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error initiating payment"})
		return
	}

	// Devolver la URL de Stripe Checkout al cliente como JSON
	c.JSON(http.StatusOK, gin.H{
		"checkout_url": sess.URL,
	})
}
