package stripe

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/checkout/session"
)

func HandleCheckoutPrueba(c *gin.Context) {
	var productID = "price_1PtCANBe4BJQG7LlRuz1dXgP"

	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{
			"card",
		}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(productID),
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		SuccessURL: stripe.String("http://localhost:8080/success?session_id={CHECKOUT_SESSION_ID}"),
		CancelURL:  stripe.String("http://localhost:8080/cancel"),
	}

	sess, err := session.New(params)
	if err != nil {
		fmt.Printf("Error creating checkout session: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error initiating payment"})
		return
	}

	fmt.Println("Generated Success URL:", sess.SuccessURL)

	// Redirect the client to the Stripe checkout page
	c.Redirect(http.StatusFound, sess.URL)
}
