package utils

import (
	"fmt"
)

// Función para generar el enlace de Google Maps a partir de latitud y longitud
func GenerarLinkGoogleMaps(latitud, longitud float64) string {
	// Formatear el enlace con las coordenadas
	return fmt.Sprintf("https://www.google.com/maps?q=%f,%f", latitud, longitud)
}
