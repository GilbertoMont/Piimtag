package dto

type PetListItemResponse struct {
	UID             string `json:"uid"`
	NombreMascota   string `json:"nombre_mascota"`
	NombreDueno     string `json:"nombre_dueno"`
	Especie         string `json:"especie,omitempty"`
	Raza            string `json:"raza,omitempty"`
	Sexo            string `json:"sexo,omitempty"`
	Talla           string `json:"talla,omitempty"`
	FechaNacimiento string `json:"fecha_nacimiento,omitempty"`
	Extraviado      bool   `json:"extraviado"`
	RutaImagen      string `json:"ruta_imagen,omitempty"`
}

type PetDetailResponse struct {
	UID               string  `json:"uid"`
	NombreMascota     string  `json:"nombre_mascota"`
	NombreDueno       string  `json:"nombre_dueno"`
	Email             string  `json:"email"`
	Especie           string  `json:"especie,omitempty"`
	Raza              string  `json:"raza,omitempty"`
	Sexo              string  `json:"sexo,omitempty"`
	Talla             string  `json:"talla,omitempty"`
	Pedigree          string  `json:"pedigree,omitempty"`
	RasgosEspecificos string  `json:"rasgos_especificos,omitempty"`
	FechaNacimiento   string  `json:"fecha_nacimiento,omitempty"`
	Vacunacion        int     `json:"vacunacion,omitempty"`
	UltimaVezVisto    *string `json:"ultima_vez_visto,omitempty"`
	Ubicacion         string  `json:"ubicacion,omitempty"`
	Latitud           float64 `json:"latitud,omitempty"`
	Longitud          float64 `json:"longitud,omitempty"`
	Caracteristicas   string  `json:"caracteristicas,omitempty"`
	Recomendaciones   string  `json:"recomendaciones,omitempty"`
	CondicionMedica   string  `json:"condicion_medica,omitempty"`
	Extraviado        bool    `json:"extraviado"`
	FechaExtraviado   *string `json:"fecha_extraviado,omitempty"`
	RutaImagen        string  `json:"ruta_imagen,omitempty"`
	HistorialClinico  string  `json:"historial_clinico,omitempty"`
}
