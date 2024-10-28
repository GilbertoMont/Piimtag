package utils

import (
	"time"

	"golang.org/x/exp/rand"
)

func GenerarContraseña(longitud int) string {
	const caracteres = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	rand.Seed(uint64(time.Now().UnixNano())) // Convertir int64 a uint64
	b := make([]byte, longitud)
	for i := range b {
		b[i] = caracteres[rand.Intn(len(caracteres))]
	}
	return string(b)
}
