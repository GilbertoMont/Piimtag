package mascotas

import (
	"fmt"
	"net/http"

	mo "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	bd "Vet-Unificado/gin-vet-front/BaseDeDatos"

	"github.com/gin-gonic/gin"
)

type UserMascotaResponse struct {
	Usuario mo.Usuario  `json:"usuario"`
	Mascota mo.Mascotas `json:"mascota"`
}

func ShowPetView(c *gin.Context) {
	uid := c.Query("uid")

	shortUid := uid[:6]

	fmt.Println("Short UID:", shortUid)
	var userPetResponse bd.UserMascotaResponse

	// Llamar a fetchUserAndPetInfo para obtener la información del usuario y la mascota
	userPetResponse, err := bd.FetchUserAndPetInfo(shortUid)
	if err != nil {
		// Si hay un error, simplemente renderizas la página sin mensaje de error
		c.HTML(http.StatusInternalServerError, "404-pet-view.html", gin.H{})
		return
	}

	// Acceder a la información de la mascota desde la respuesta
	pet := userPetResponse.Mascota
	user := userPetResponse.Usuario

	// Verificar el estado de email, teléfono y dirección
	emailValido := user.StatusEmail
	telefonoValido := user.StatusTelefono
	direccionValida := user.StatusDireccion

	fmt.Println(pet.Pedigree)

	// Crear variables para email, teléfono y dirección si son válidos
	var email, telefono, direccion string
	if emailValido {
		email = user.Email // Asegúrate de que `Email` no sea nil antes de dereferenciar
	}
	if telefonoValido {
		telefono = user.Telefono // Asegúrate de que `Telefono` no sea nil
	}
	if direccionValida {
		direccion = user.Direccion // Asegúrate de que `Direccion` no sea nil
	}

	var acceso mo.Accesos
	err = setup.DB.Where("Cliente = ?", user.Email).
		First(&acceso).Error

	var veterinaria mo.Veterinarias

	err = setup.DB.Where("UIDVets = ?", acceso.UIDVets).
		First(&veterinaria).Error

	// Si ocurre un error al obtener la veterinaria, se puede manejar de alguna manera
	if err != nil {
		// Si no se puede encontrar la veterinaria, podrías asignar un valor vacío o predeterminado
		veterinaria = mo.Veterinarias{}
	}

	// Renderizar la página con la información de la mascota obtenida del servidor
	c.HTML(http.StatusOK, "petView2.html", gin.H{
		"nombre_usuario":     user.Nombre,
		"nombre_mascota":     pet.NombreM,
		"especie_mascota":    pet.Especie,
		"raza_mascota":       pet.Raza,
		"ultima_vez_visto":   pet.UltimaVezVisto,
		"sexo":               pet.Sexo,
		"talla":              pet.Talla,
		"pedigree":           pet.Pedigree,
		"rasgos_especificos": pet.RasgosEspecificos,
		"caracteristicas":    pet.Caracteristicas,
		"recomendaciones":    pet.Recomendaciones,
		"condicion_medica":   pet.CondicionMedica,
		"fecha_nacimiento":   pet.FechaNacimiento,
		"vacunacion":         pet.Vacunacion,
		"extraviado":         pet.Extraviado,
		"fecha_extraviado":   pet.FechaExtraviado,
		"rutaImagen":         pet.RutaImagen,
		"email":              email,     // Solo se incluye si es válido
		"telefono":           telefono,  // Solo se incluye si es válido
		"direccion":          direccion, // Solo se incluye si es válido
		"uid":                pet.UID,

		// Información de la veterinaria
		"nombre_veterinaria":    veterinaria.Nombre,
		"telefono_veterinaria":  veterinaria.Telefono,
		"direccion_veterinaria": veterinaria.Direccion,
		"municipio_veterinaria": veterinaria.Municipio,
		"estado_veterinaria":    veterinaria.Estado,
		"email_veterinaria":     veterinaria.Email,
		"encargado_veterinaria": veterinaria.Encargado,
		"foto_veterinaria":      veterinaria.FotoPerfil,
	})
}
