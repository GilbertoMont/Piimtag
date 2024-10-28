package utils

import (
	"math/rand"
	"time"
)

func GenerarNumeroAleatorio8Digitos() int {
	// Semilla basada en el tiempo actual para obtener diferentes números en cada ejecución
	rand.Seed(time.Now().UnixNano())

	// Generar un número aleatorio de 8 dígitos (10000000 a 99999999)
	return rand.Intn(90000000) + 10000000
}
