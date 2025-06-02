package models

import (
	"mime/multipart"
	"time"

	"gorm.io/gorm"
)

type UidRequest struct {
	Uid string `json:"uid" binding:"required"`
}

type NameResponse struct {
	Nombre string `json:"nombre"`
	Email  string `json:"email"`
}

type Username struct {
	Username string `gorm:"column:username"`
}

type BuscarMascotasRequest struct {
	Email string `json:"email" binding:"required"`
}

type BuscarMascotaNameRequest struct {
	Email   string `json:"email" binding:"required"`
	NombreM string `json:"nombre_m" binding:"required"`
}

type UsuarioResponse struct {
	Nombre string `json:"nombre"`
}

type RequestParams struct {
	UIDVets string `json:"UIDVets"`
	Limit   int    `json:"Limit" validate:"omitempty"` // Permite valores vacíos o 0
}

type RequestClienteParams struct {
	Email string `json:"email" binding:"required"`
	Limit int    `json:"Limit" validate:"omitempty"` // Permite valores vacíos o 0
}

type MascotaHistorialRequest struct {
	UID    string                  `form:"uid" json:"uid" binding:"required"` // UID de la mascota
	Nombre string                  `form:"nombre" json:"nombre" binding:"required"`
	Files  []*multipart.FileHeader `form:"files" json:"files" binding:"required"` // Archivos a cargar (deben ser archivos multipart)
}

type UpdateCitaRequest struct {
	Fecha  string `json:"fecha"` // Fecha en formato "YYYY-MM-DD"
	Hora   string `json:"hora"`  // Hora en formato "HH:mm"
	Status string `json:"status"`
	// Otros campos si es necesario, como Cliente, EmailCliente, etc.
}

type ImagenRequest struct {
	UID   string                  `form:"uid" binding:"required"`
	Email string                  `form:"email" binding:"required"`
	Files []*multipart.FileHeader `form:"files" binding:"required"`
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
	Email           string         `gorm:"type:varchar(255);primaryKey;index;column:Email" json:"email,omitempty"`
	Password        string         `gorm:"type:varchar(128);not null;column:Password" json:"password"`
	Nombre          string         `gorm:"type:varchar(64);not null;column:Nombre" json:"nombre"`
	Direccion       string         `gorm:"type:varchar(128);column:Direccion" json:"direccion,omitempty"`
	Municipio       *string        `gorm:"type:varchar(64);column:Municipio" json:"municipio,omitempty"`
	Estado          *string        `gorm:"type:varchar(64);column:Estado" json:"estado,omitempty"`
	Telefono        string         `gorm:"type:varchar(16);column:Telefono" json:"telefono,omitempty"`
	UserType        string         `gorm:"type:varchar(16);not null;default:'Cliente';column:Usertype" json:"usertype"`
	Status          int            `gorm:"default:0;column:Status" json:"status"`
	StatusEmail     bool           `gorm:"default:0;column:StatusEmail" json:"status_email"`
	StatusDireccion bool           `gorm:"default:0;column:StatusDireccion" json:"status_direccion"`
	StatusTelefono  bool           `gorm:"default:0;column:StatusTelefono" json:"status_telefono"`
	StatusProm      bool           `gorm:"default:0;column:StatusProm" json:"status_prom"`
	FotoPerfil      string         `gorm:"type:varchar(256);column:FotoPerfil" json:"fotoperfil, omitempty"`
	CreatedAt       time.Time      `gorm:"column:CreatedAt" json:"created_at"`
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
	Pedigree          string         `gorm:"type:varchar(32);default:NULL;column:Pedigree" json:"pedigree,omitempty"`
	RasgosEspecificos string         `gorm:"type:varchar(128);column:RasgosEspecificos" json:"rasgosespecificos,omitempty"`
	FechaNacimiento   string         `gorm:"type:date;column:FechaNacimiento" json:"fechanacimiento"` // Formato YYYY-MM-DD
	Vacunacion        int            `gorm:"type:year;column:Vacunacion" json:"vacunacion"`           // Asumido como un año
	UltimaVezVisto    *time.Time     `gorm:"type:date;column:UltimaVezVisto" json:"ultimavezvisto,omitempty"`
	Ubicacion         string         `gorm:"type:varchar(128);column:Ubicacion" json:"ubicaion,omitempty"`
	Latitud           float64        `gorm:"type:float;column:Latitud" json:"latitud,omitempty"`
	Longitud          float64        `gorm:"type:float;column:Longitud" json:"longitud,omitempty"`
	Caracteristicas   string         `gorm:"type:varchar(256);column:Caracteristicas" json:"caracteristicas,omitempty"`
	Recomendaciones   string         `gorm:"type:varchar(256);column:Recomendaciones" json:"recomendaciones,omitempty"`
	CondicionMedica   string         `gorm:"type:varchar(256);column:CondicionMedica" json:"condicionmedica,omitempty"`
	Extraviado        bool           `gorm:"column:Extraviado" json:"extraviado"`
	FechaExtraviado   *string        `gorm:"type:date;default:NULL;column:FechaExtraviado" json:"fecha_extraviado,omitempty"`
	RutaImagen        string         `gorm:"type:varchar(256);column:RutaImagen" json:"ruta_imagen,omitempty"`
	HistorialClinico  string         `gorm:"type:varchar(256);column:HistorialClinico" json:"historial_clinico,omitempty"`
	CreatedAt         time.Time      `gorm:"column:CreatedAt" json:"created_at"`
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
	Pedigree          string                  `json:"pedigree,omitempty"`
	RasgosEspecificos string                  `json:"rasgosespecificos,omitempty"`
	FechaNacimiento   string                  `json:"fechanacimiento" binding:"required"`
	Vacunacion        string                  `json:"vacunacion,omitempty"`
	UltimaVezVisto    string                  `json:"ultimavezvisto,omitempty"`
	Caracteristicas   string                  `json:"caracteristicas,omitempty"`
	Recomendaciones   string                  `json:"recomendaciones,omitempty"`
	CondicionMedica   string                  `json:"condicionmedica,omitempty"`
	Extraviado        bool                    `json:"extraviado,omitempty"`
	Files             []*multipart.FileHeader `form:"files"`
}

type MascotaNoPiimtagRequest struct {
	NombreM           string                  `json:"nombre_m" form:"nombre_m" binding:"required"`
	Nombre            string                  `json:"nombre" form:"nombre" binding:"required"`
	Email             string                  `json:"email" form:"email" binding:"required,email"`
	Especie           string                  `json:"especie" form:"especie" binding:"required"`
	Raza              string                  `json:"raza" form:"raza" binding:"required"`
	Sexo              string                  `json:"sexo" form:"sexo" binding:"required"`
	Talla             string                  `json:"talla" form:"talla" binding:"required"`
	Pedigree          string                  `json:"pedigree" form:"pedigree"`
	RasgosEspecificos string                  `json:"rasgosespecificos" form:"rasgosespecificos"`
	FechaNacimiento   string                  `json:"fechanacimiento" form:"fechanacimiento" binding:"required"`
	Vacunacion        string                  `json:"vacunacion" form:"vacunacion" binding:"required"`
	Caracteristicas   string                  `json:"caracteristicas" form:"caracteristicas"`
	Recomendaciones   string                  `json:"recomendaciones" form:"recomendaciones"`
	CondicionMedica   string                  `json:"condicionmedica" form:"condicionmedica"`
	UltimaVezVisto    string                  `json:"ultimavezvisto" form:"ultimavezvisto"`
	Files             []*multipart.FileHeader `form:"files"`
}

type UsuarioAddRequest struct {
	Email       string                  `json:"email" binding:"required,email"`
	Password    string                  `json:"password" binding:"required"`
	Nombre      string                  `json:"nombre" binding:"required"`
	Direccion   string                  `json:"direccion,omitempty"`
	Municipio   *string                 `json:"municipio,omitempty"`
	Estado      *string                 `json:"estado,omitempty"`
	Telefono    string                  `json:"telefono,omitempty"`
	TipoUsuario string                  `json:"tipoUsuario,omitempty"`
	Files       []*multipart.FileHeader `form:"files,omitempty"`
}

type Veterinarios struct {
	Email      string         `json:"email" gorm:"primaryKey;type:varchar(128);not null"`
	Password   string         `json:"password" gorm:"type:varchar(256);not null"`
	Nombre     string         `json:"nombre" gorm:"type:varchar(64);not null"`
	Direccion  string         `json:"direccion" gorm:"type:varchar(128);not null"`
	Municipio  string         `gorm:"type:varchar(64);column:Municipio" json:"municipio"`
	Estado     string         `gorm:"type:varchar(64);column:Estado" json:"estado"`
	Telefono   string         `json:"telefono" gorm:"type:varchar(16);not null"`
	UIDVets    string         `json:"uidVets" gorm:"type:varchar(6);column:UIDVets;index"` // Este es opcional, por lo que es un puntero
	Status     int            `json:"status" gorm:"type:tinyint(1);default:0"`
	Archivos   string         `json:"archivos" gorm:"type:varchar(256)"`
	FotoPerfil string         `gorm:"type:varchar(256);column:FotoPerfil" json:"fotoperfil, omitempty"`
	DeletedAt  gorm.DeletedAt `json:"deletedAt,omitempty" gorm:"type:datetime;column:DeletedAt"`
}

type VeterinarioAddRequest struct {
	Email     string                  `json:"email"`
	Password  string                  `json:"password"`
	Nombre    string                  `json:"nombre"`
	Direccion string                  `json:"direccion"`
	Municipio string                  `json:"municipio"`
	Estado    string                  `json:"estado"`
	Telefono  string                  `json:"telefono"`
	UIDVets   string                  `json:"UIDVets,omitempty"` // Este campo puede ser opcional
	Files     []*multipart.FileHeader `json:"files,omitempty"`   // Archivos subidos
}

type UsuarioUpdateRequest struct {
	Email     string `json:"email" binding:"required"`
	Nombre    string `json:"nombre"`
	Telefono  string `json:"telefono"`
	Direccion string `json:"direccion"`
	Municipio string `json:"municipio"`
	Estado    string `json:"estado"`
	Password  string `json:"password,omitempty"` // La contraseña es opcional
}

type VeterinarioUpdateRequest struct {
	Email     string `json:"email" binding:"required"`
	Nombre    string `json:"nombre"`
	Telefono  string `json:"telefono"`
	Direccion string `json:"direccion"`
	Municipio string `json:"municipio"`
	Estado    string `json:"estado"`
	UIDVets   string `json:"uid_vets,omitempty"` // La contraseña es opcional
}

type VeterinariaUpdateRequest struct {
	Email     string `json:"email" binding:"required"`
	Nombre    string `json:"nombre"`
	Telefono  string `json:"telefono"`
	Direccion string `json:"direccion"`
	Municipio string `json:"municipio"`
	Estado    string `json:"estado"`
	Encargado string `json:"encargado"`
	UIDVets   string `json:"uid_vets,omitempty"` // La contraseña es opcional
}

type Tag struct {
	UID             string     `gorm:"primaryKey;type:varchar(8);collate:utf8mb4_general_ci"`
	URL             string     `gorm:"uniqueIndex;type:varchar(256);collate:utf8mb4_general_ci"`
	Asignado        bool       `gorm:"default:0"`
	FechaAsignacion *time.Time `gorm:"column:FechaAsignacion;type:date;default:null"`
	FechaCreacion   *time.Time `gorm:"column:FechaCreacion;type:datetime;default:CURRENT_TIMESTAMP"`
}

type Citas struct {
	ID           string    `gorm:"column:ID;primaryKey"`
	Cliente      string    `gorm:"column:Cliente;not null"`
	EmailCliente string    `gorm:"column:EmailCliente;not null"`
	Mascota      string    `gorm:"column:Mascota;not null"`
	Fecha        time.Time `gorm:"column:Fecha;not null;type:date"` // La fecha de la cita
	Hora         time.Time `gorm:"column:Hora;not null;type:time"`  // La hora de la cita
	Veterinaria  string    `gorm:"column:Veterinaria;not null"`
	Veterinario  string    `gorm:"column:Veterinario;not null"`
	Descripcion  string    `gorm:"column:Descripcion"`
	UIDVets      string    `gorm:"column:UIDVets;not null"` // Identificador del veterinario
	Status       string    `gorm:"column:Status;default:'Programada'"`
	Asistencia   bool      `gorm:"column:Asistencia;default:false"`
}

type CreateCitaRequest struct {
	Cliente      string `json:"cliente" binding:"required"`
	EmailCliente string `json:"emailCliente" binding:"required,email"`
	Mascota      string `json:"mascota" binding:"required"`
	Fecha        string `json:"fecha" binding:"required"` // Cambiado a string
	Hora         string `json:"hora" binding:"required"`  // Cambiado a string
	Veterinario  string `json:"veterinario" binding:"required"`
	Descripcion  string `json:"descripcion"`
	UIDVets      string `json:"uidvets" binding:"required"`
}

type Veterinarias struct {
	UIDVets     string `json:"uidvets" gorm:"column:UIDVets;primaryKey"`
	Nombre      string `gorm:"column:Nombre" json:"nombre"`
	Direccion   string `gorm:"column:Direccion" json:"direccion"`
	Municipio   string `gorm:"type:varchar(64);column:Municipio" json:"municipio"`
	Estado      string `gorm:"type:varchar(64);column:Estado" json:"estado"`
	Telefono    string `gorm:"column:Telefono" json:"telefono"`
	Encargado   string `gorm:"column:Encargado" json:"encargado"`
	Email       string `gorm:"column:Email" json:"email"`
	Password    string `gorm:"column:Password" json:"password"`
	Status      int    `json:"status" gorm:"type:tinyint(1);default:0"`
	Promociones string `gorm:"type:varchar(256);column:Promociones" json:"promociones,omitempty"`
	FotoPerfil  string `gorm:"type:varchar(256);column:FotoPerfil" json:"fotoperfil, omitempty"`
}

type Accesos struct {
	ID           string    `gorm:"primary_key;size:6;column:ID"`      // ID de 6 dígitos
	Cliente      string    `gorm:"size:128"`                          // Cliente (varchar(128))
	UIDVets      string    `gorm:"size:6;column:UIDVets"`             // UID del veterinario (varchar(6))
	Fecha        time.Time `gorm:"default:CURRENT_TIMESTAMP"`         // Fecha de inserción
	Autorizacion bool      `gorm:"default:false;column:Autorización"` // Estado de autorización (booleano)
}

type EmailData struct {
	NombreDueño      string  `json:"nombre_dueño"`
	NombreMascota    string  `json:"nombre_mascota"`
	EspecieMascota   string  `json:"especie_mascota"`
	RazaMascota      string  `json:"raza_mascota"`
	CodigoPlaca      string  `json:"codigo_placa"`
	FotoMascotaURL   string  `json:"foto_mascota_url"`
	UbicacionEscaneo string  `json:"ubicacion_escaneo,omitempty"`
	FechaHoraEscaneo string  `json:"fecha_hora_escaneo,omitempty"`
	Latitud          float64 `json:"latitud,omitempty"`
	Longitud         float64 `json:"longitud,omitempty"`
}

type Token struct {
	ID        string    `gorm:"primarykey" json:"id" gorm:"primaryKey"`
	Email     string    `gorm:"type:varchar(255);index;column:Email" json:"email"`
	Token     string    `gorm:"type:varchar(255)" json:"token"`
	ExpiresAt time.Time `gorm:"column:ExpiresAt" json:"expires_at"`
	Used      bool      `gorm:"column:Used" json:"used"`
}

func (Token) TableName() string {
	return "Token" // Aquí indicamos el nombre correcto de la tabla
}

type PeticionHistorialRequest struct {
	To     string `json:"to" binding:"required"`
	Nombre string `json:"nombre" binding:"required"`
	UID    string `json:"uid" binding:"required"`
}

type Placas struct {
	StripeID     string    `gorm:"column:StripeID;primaryKey;size:128"`
	Email        string    `gorm:"column:Email;size:128"`
	Nombre       string    `gorm:"column:Nombre;size:128"`
	FechaCompra  time.Time `gorm:"column:FechaCompra;type:date"`
	Codigo       string    `gorm:"column:Codigo;size:6"`
	Veterinaria  string    `gorm:"column:Veterinaria;size:128;null"`
	FechaEntrega time.Time `gorm:"column:FechaEntrega;type:date;default:null"`
	UIDTag       string    `gorm:"column:UIDTag;size:6;null"`
	Status       bool      `gorm:"column:Status;default:false"`
}

type CompraRequest struct {
	UIDVets string `json:"UIDVets"`
	Email   string `json:"Email"`
	Nombre  string `json:"Nombre"`
	UIDTag  string `json:"UIDTag"`
}

type EntregaRequest struct {
	UIDVets string `json:"UIDVets"`
	Codigo  string `json:"codigo"`
	UIDTag  string `json:"UIDTag"`
}

type Inventario struct {
	UIDVets  string `gorm:"column:UIDVets;type:varchar(6);primaryKey;not null"`
	Sucursal string `gorm:"column:Sucursal;type:varchar(64);not null"`
	Stock    int    `gorm:"column:Stock;type:int;default:0"`
	Ventas   int    `gorm:"column:Ventas;type:int;default:0"`
	Entregas int    `gorm:"column:Entregas;type:int;default:0"`
}

func (Inventario) TableName() string {
	return "Inventario" // Especifica el nombre exacto de la tabla
}

type RegistroInventario struct {
	UIDRegistro string `gorm:"primaryKey;size:6;column:UIDRegistro" json:"UIDRegistro"` // UID único del registro
	UIDVets     string `gorm:"size:6;column:UIDVets" json:"UIDVets"`                    // UID del producto o Vets
	Sucursal    string `gorm:"size:64;column:Sucursal" json:"Sucursal"`                 // Sucursal donde se realizó el movimiento
	Tipo        string `gorm:"size:32;column:Tipo" json:"Tipo"`                         // Tipo de movimiento: Entrada o Salida
	Cantidad    int    `gorm:"type:int;column:Cantidad" json:"Cantidad"`                // Cantidad del movimiento
	Fecha       string `gorm:"size:10;column:Fecha" json:"Fecha"`                       // Fecha del movimiento (formato: yyyy-mm-dd)
	Hora        string `gorm:"size:8;column:Hora" json:"Hora"`                          // Hora del movimiento (formato: hh:mm:ss)
}

func (RegistroInventario) TableName() string {
	return "RegistroInventario" // Especifica el nombre exacto de la tabla
}

type Suscripciones struct {
	SuscripcionID    string    `gorm:"type:varchar(128);column:SuscripcionID"`            // ID de la sesión Stripe
	Nombre           string    `gorm:"type:varchar(64);column:Nombre;not null"`           // Nombre del usuario
	Email            string    `gorm:"type:varchar(128)column:Email;not null;primaryKey"` // Correo electrónico del usuario
	Telefono         string    `gorm:"type:varchar(10);column:Telefono;not null"`         // Teléfono del usuario
	FechaSuscripcion time.Time `gorm:"column:FechaSuscripcion;not null"`                  // Fecha de la suscripción
	FechaVencimiento time.Time `gorm:"column:FechaVencimiento;not null"`                  // Fecha de vencimiento (3 meses después)
	Tipo             string    `gorm:"column:Tipo;type:varchar(16);not null"`             // Tipo de suscripción (Ej. trimestral)
}

type UsuariosNoPiimtag struct {
	Email     string `gorm:"type:varchar(128);unique;not null;column:Email" json:"email"`
	Nombre    string `gorm:"type:varchar(128);not null;column:Nombre" json:"nombre"`
	Direccion string `gorm:"type:varchar(128);not null;column:Direccion" json:"direccion"`
	Telefono  string `gorm:"type:varchar(10);not null;column:Telefono" json:"telefono"`
}

func (UsuariosNoPiimtag) TableName() string {
	return "UsuariosNoPiimtag" // Especifica el nombre exacto de la tabla
}

type Distribuidores struct {
	UID           string `gorm:"primaryKey;size:6" json:"uid"`
	Nombre        string `gorm:"size:64;not null" json:"nombre"`
	Representante string `gorm:"size:128;not null" json:"representante"`
	Email         string `gorm:"size:128;not null" json:"email"`
	Teléfono      string `gorm:"size:10;not null" json:"telefono"`
	Domicilio     string `gorm:"size:128;not null" json:"domicilio"`
	Municipio     string `gorm:"size:64;not null" json:"municipio"`
	Estado        string `gorm:"size:64;not null" json:"estado"`
	Status        bool   `gorm:"not null;default:false" json:"status"`
}
