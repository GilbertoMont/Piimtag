package models

import (
	"mime/multipart"
	"time"

	"gorm.io/gorm"
)

type UidRequest struct {
	Uid string `json:"uid" binding:"required"`
}

type Username struct {
	Username string `gorm:"column:username`
}

type BuscarMascotasRequest struct {
	Email string `json:"email" binding:"required"`
}

type MascotaResponse struct {
	Nombre          string `json:"nombre"`
	UID             string `json:"uid"`
	Especie         string `json:"especie,omitempty"`
	Raza            string `json:"raza,omitempty"`
	FechaNacimiento string `json:"fecha_nacimiento,omitempty"`
	Extraviado      bool   `json:"extraviado"`
	RutaImagen      string `json:"ruta_imagen"`
}

type RequestPayload struct {
	OwnerName string  `json:"owner_name" validate:"required"`
	Email     string  `json:"email" validate:"required,email"`
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
}

// Usuario representa la estructura de la tabla en la base de datos
type Usuario struct {
	Email           *string        `gorm:"type:varchar(255);primaryKey;index;column:Email" json:"email,omitempty"`
	Password        string         `gorm:"type:varchar(128);not null;column:Password" json:"password"`
	Nombre          string         `gorm:"type:varchar(64);not null;column:Nombre" json:"nombre"`
	Direccion       *string        `gorm:"type:varchar(128);column:Direccion" json:"direccion,omitempty"`
	Telefono        *string        `gorm:"type:varchar(16);column:Telefono" json:"telefono,omitempty"`
	UserType        string         `gorm:"type:varchar(16);not null;default:'Cliente';column:Usertype" json:"usertype"`
	Status          bool           `gorm:"default:1;column:Status" json:"status"`
	StatusEmail     bool           `gorm:"default:0;column:StatusEmail" json:"status_email"`
	StatusDireccion bool           `gorm:"default:0;column:StatusDireccion" json:"status_direccion"`
	StatusTelefono  bool           `gorm:"default:0;column:StatusTelefono" json:"status_telefono"`
	CreatedAt       time.Time      `gorm:"column:CreatedAt;autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"column:UpdatedAt;autoUpdateTime" json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"column:DeletedAt;index" json:"deleted_at,omitempty"`
}

// Mascota representa la estructura de la tabla en la base de datos
type Mascotas struct {
	UID               string         `gorm:"type:varchar(128);not null;column:Uid" json:"uid"`
	NombreM           string         `gorm:"type:varchar(16);not null;column:NombreM" json:"nombre_m"`
	Nombre            string         `gorm:"type:varchar(64);not null;column:Nombre" json:"nombre"`
	Email             string         `gorm:"type:varchar(16);not null" json:"email"` // Clave foránea que referencia a Usuario
	Especie           string         `gorm:"type:varchar(32);column:Especie" json:"especie,omitempty"`
	Raza              string         `gorm:"type:varchar(32);column:Raza" json:"raza,omitempty"`
	Sexo              string         `gorm:"type:varchar(16);column:Sexo" json:"sexo,omitempty"`
	Talla             string         `gorm:"type:varchar(32);column:Talla" json:"talla,omitempty"`
	RasgosEspecificos string         `gorm:"type:varchar(128);column:RasgosEspecificos" json:"rasgosespecificos,omitempty"`
	FechaNacimiento   string         `gorm:"type:date;column:FechaNacimiento" json:"fechanacimiento"` // Formato YYYY-MM-DD
	Vacunacion        int            `gorm:"type:year;column:Vacunacion" json:"vacunacion"`           // Asumido como un año
	UltimaVezVisto    *time.Time     `gorm:"type:date;column:UltimaVezVisto" json:"ultimavezvisto,omitempty"`
	Ubicaion          string         `gorm:"type:varchar(64);column:Ubicacion" json:"ubicaion,omitempty"`
	Caracteristicas   string         `gorm:"type:varchar(256);column:Caracteristicas" json:"caracteristicas,omitempty"`
	Recomendaciones   string         `gorm:"type:varchar(256);column:Recomendaciones" json:"recomendaciones,omitempty"`
	CondicionMedica   string         `gorm:"type:varchar(256);column:CondicionMedica" json:"condicionmedica,omitempty"`
	Extraviado        bool           `gorm:"column:Extraviado" json:"extraviado"`
	RutaImagen        string         `gorm:"type:varchar(256);column:RutaImagen" json:"ruta_imagen,omitempty"` // Nueva ruta para la imagen
	CreatedAt         time.Time      `gorm:"column:CreatedAt;autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time      `gorm:"column:UpdatedAt;autoUpdateTime" json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"column:DeletedAt;index" json:"deleted_at,omitempty"` // Soporte para soft delete (opcional)
}

type MascotaRequest struct {
	UID               string                  `json:"uid" binding:"required"`
	NombreM           string                  `json:"nombre_m" binding:"required"`
	Nombre            string                  `json:"nombre" binding:"required"`
	Email             string                  `json:"email" binding:"required,email"`
	Especie           string                  `json:"especie,omitempty"`
	Raza              string                  `json:"raza,omitempty"`
	Sexo              string                  `json:"sexo,omitempty"`
	Talla             string                  `json:"talla,omitempty"`
	RasgosEspecificos string                  `json:"rasgosespecificos,omitempty"`
	FechaNacimiento   string                  `json:"fechanacimiento" binding:"required"`
	Vacunacion        string                  `json:"vacunacion,omitempty"`
	UltimaVezVisto    string                  `json:"ultimavezvisto,omitempty"`
	Caracteristicas   string                  `json:"caracteristicas,omitempty"`
	Recomendaciones   string                  `json:"recomendaciones,omitempty"`
	CondicionMedica   string                  `json:"condicionmedica,omitempty"`
	Extraviado        bool                    `json:"extraviado,omitempty"`
	Files             []*multipart.FileHeader `form:"files" binding:"required"`
}

type UsuarioAddRequest struct {
	Email       *string `json:"email" binding:"required,email"`
	Password    string  `json:"password" binding:"required"`
	Nombre      string  `json:"nombre" binding:"required"`
	Direccion   *string `json:"direccion,omitempty"`
	Telefono    *string `json:"telefono,omitempty"`
	TipoUsuario string  `json:"tipoUsuario,omitempty"`
}

type UsuarioUpdateRequest struct {
	Email     *string `json:"email"`
	Password  string  `json:"password,omitempty"` // La contraseña es opcional para la actualización
	Nombre    string  `json:"nombre"`
	Direccion *string `json:"direccion"`
	Telefono  *string `json:"telefono"`
}

type Tag struct {
	UID             string     `gorm:"primaryKey;type:varchar(8);collate:utf8mb4_general_ci"`
	URL             string     `gorm:"uniqueIndex;type:varchar(256);collate:utf8mb4_general_ci"`
	Asignado        bool       `gorm:"default:0"`
	FechaAsignacion *time.Time `gorm:"column:FechaAsignacion;type:datetime;default:null"`
	FechaCreacion   *time.Time `gorm:"column:FechaCreacion;type:datetime;default:CURRENT_TIMESTAMP"`
}
