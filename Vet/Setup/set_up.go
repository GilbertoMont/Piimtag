package setup

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/stripe/stripe-go/v79"
	"google.golang.org/api/gmail/v1"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	DB             *gorm.DB // Base de datos global
	StripePrivate  string   // API key de Mailersend (si lo usas)
	StripeEndpoint string
	GmailSrv       *gmail.Service // Servicio de Gmail para enviar correos
	CredsFile      string         // Ruta del archivo JSON de credenciales de la cuenta de servicio de Google
)

// Setup inicializa las variables globales y carga las variables de entorno
func Setup() error {
	// Cargar variables de entorno desde el archivo .env
	if err := godotenv.Load(); err != nil {
		log.Println("Error cargando el archivo .env:", err)
		return err
	}

	// Obtener la API key de Stripe
	StripePrivate = os.Getenv("STRIPE_PRIVATE_KEY")
	if StripePrivate == "" {
		log.Fatal("No se ha encontrado la clave privada de Stripe")
	}
	StripeEndpoint = os.Getenv("ENDPOINT_SECRET")
	if StripeEndpoint == "" {
		log.Fatal("No se ha encontrado la clave privada de Stripe")
	}
	log.Println("Endpoint de Stripe cargada correctamente")
	log.Println("API key de Stripe cargada correctamente")

	// Configurar Stripe con la clave secreta
	stripe.Key = StripePrivate

	return nil
}

// ConectarBD conecta a la base de datos MySQL y migra la estructura del modelo Producto
func ConectarBD() {
	// Define el DSN (nombre de fuente de datos) para la conexión a la base de datos
	dsn := "root:ww!mRNFd4d9%*DM@tcp(127.0.0.1:3306)/piimtag?charset=utf8mb4&parseTime=True&loc=Local"
	var err error

	// Intentar abrir la conexión con la base de datos
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Error al conectar a la base de datos: ", err)
	} else {
		log.Println("Conexión a la base de datos MySQL exitosa.")
	}
}
