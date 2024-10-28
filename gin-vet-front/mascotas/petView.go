package mascotas

import (
	"fmt"
	"net/http"

	mo "Vet-Unificado/Vet/Models"
	bd "Vet-Unificado/gin-vet-front/BaseDeDatos"

	"github.com/gin-gonic/gin"
)

type UserMascotaResponse struct {
	Usuario mo.Usuario  `json:"usuario"`
	Mascota mo.Mascotas `json:"mascota"`
}

func ShowPetView(c *gin.Context) {
	uid := c.Query("uid")

	// Imprimir el valor del token en la consola
	fmt.Println("Token:", uid)

	var userPetResponse bd.UserMascotaResponse

	// Llamar a fetchUserAndPetInfo para obtener la información del usuario y la mascota
	userPetResponse, err := bd.FetchUserAndPetInfo(uid)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "error.html", gin.H{
			"error": "Error al obtener la información de la mascota",
		})
		return
	}

	// Acceder a la información de la mascota desde la respuesta
	pet := userPetResponse.Mascota
	user := userPetResponse.Usuario

	// Verificar el estado de email, teléfono y dirección
	emailValido := user.StatusEmail
	telefonoValido := user.StatusTelefono
	direccionValida := user.StatusDireccion

	// Crear variables para email, teléfono y dirección si son válidos
	var email, telefono, direccion string
	if emailValido {
		email = *user.Email // Asegúrate de que `Email` no sea nil antes de dereferenciar
	}
	if telefonoValido {
		telefono = *user.Telefono // Asegúrate de que `Telefono` no sea nil
	}
	if direccionValida {
		direccion = *user.Direccion // Asegúrate de que `Direccion` no sea nil
	}

	// Renderizar la página con la información de la mascota obtenida del servidor
	c.HTML(http.StatusOK, "pet-view.html", gin.H{
		"nombre_usuario":     user.Nombre,
		"nombre_mascota":     pet.NombreM,
		"especie_mascota":    pet.Especie,
		"raza_mascota":       pet.Raza,
		"ultima_vez_visto":   pet.UltimaVezVisto,
		"sexo":               pet.Sexo,
		"talla":              pet.Talla,
		"rasgos_especificos": pet.RasgosEspecificos,
		"caracteristicas":    pet.Caracteristicas,
		"recomendaciones":    pet.Recomendaciones,
		"condicion_medica":   pet.CondicionMedica,
		"fecha_nacimiento":   pet.FechaNacimiento,
		"vacunacion":         pet.Vacunacion,
		"extraviado":         pet.Extraviado,
		"rutaImagen":         pet.RutaImagen,
		"email":              email,     // Solo se incluye si es válido
		"telefono":           telefono,  // Solo se incluye si es válido
		"direccion":          direccion, // Solo se incluye si es válido
		"uid":                pet.UID,
	})
}
