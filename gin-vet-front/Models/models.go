package models

type LoginRequest struct {
	Email    string `form:"email" binding:"required"`
	Password string `form:"password" binding:"required"`
}

type Pet struct {
	UID               string  `json:"uid"`
	NombreM           string  `json:"nombre_m"`
	Nombre            string  `json:"nombre"`
	Username          string  `json:"username"`
	Especie           string  `json:"especie"`
	Raza              string  `json:"raza"`
	Sexo              string  `json:"sexo"`
	Talla             string  `json:"talla"`
	Pedigree          string  `json:"pedigree"`
	RasgosEspecificos string  `json:"rasgosespecificos"`
	FechaNacimiento   string  `json:"fechanacimiento"`
	Vacunacion        int     `json:"vacunacion"`
	UltimaVezVisto    string  `json:"ultimavezvisto"`
	Ubicacion         string  `json:"ubicaion"`
	Latitud           float64 `json:"latitud"`
	Longitud          float64 `json:"longitud"`
	Caracteristicas   string  `json:"caracteristicas"`
	Recomendaciones   string  `json:"recomendaciones"`
	CondicionMedica   string  `json:"condicionmedica"`
	Extraviado        bool    `json:"extraviado"`
	RutaImagen        string  `json:"ruta_imagen"`
}

type PageData struct {
	Pets          []Pet  `json:"pets"`
	NombreUsuario string `json:"nombre_usuario"`
}
