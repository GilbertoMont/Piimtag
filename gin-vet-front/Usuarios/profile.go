package usuarios

import (
	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type Usuario struct {
	Email           string `json:"email"`
	Nombre          string `json:"nombre"`
	Direccion       string `json:"direccion"`
	Municipio       string `json:"municipio"`
	Estado          string `json:"estado"`
	Telefono        string `json:"telefono"`
	UserType        string `json:"usertype"`
	StatusEmail     bool   `json:"status_email"`
	StatusTelefono  bool   `json:"status_telefono"`
	StatusDireccion bool   `json:"status_direccion"`
	StatusProm      bool   `json:"status_prom"`
	FotoPerfil      string `json:"fotoperfil"`
}

type Pet struct {
	Nombre          string `json:"nombre"`
	UID             string `json:"uid"`
	Especie         string `json:"especie"`
	Raza            string `json:"raza"`
	FechaNacimiento string `json:"fecha_nacimiento"`
	Extraviado      bool   `json:"extraviado"`
	RutaImagen      string `json:"ruta_imagen"`
}

type ViewData struct {
	NombreUsuario string
	Pets          []Pet
}

// ShowUserAndPetList muestra la información del usuario y su lista de mascotas
func ShowUserAndPetList(c *gin.Context) {
	fmt.Println("ShowUserAndPetList called")

	// Obtener sesión
	session := sessions.Default(c)
	userEmail := session.Get("email")
	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())

	// Verificar si el usuario está autenticado
	if userEmail == nil {
		c.HTML(http.StatusUnauthorized, "user-home.html", gin.H{
			"error": "Usuario no autenticado, por favor inicia sesión.",
		})
		return
	}

	// Convertir a string
	username, ok := userEmail.(string)
	if !ok {
		c.HTML(http.StatusInternalServerError, "user-home.html", gin.H{
			"error": "Error al procesar el usuario en la sesión.",
		})
		return
	}

	// Obtener información del usuario
	userInfo, err := FetchUserInfo(username)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "user-home.html", gin.H{
			"error": "Error al obtener la información del usuario.",
		})
		return
	}

	session.Set("municipio", userInfo.Municipio)
	session.Set("estado", userInfo.Estado)
	session.Save()

	// Debug después de guardar
	fmt.Printf("SET SESSION -> Municipio: %v | Estado: %v\n", session.Get("municipio"), session.Get("estado"))

	// Obtener la lista de mascotas
	pets, err := FetchPetList(username)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "user-home.html", gin.H{
			"error": "Error al obtener la lista de mascotas.",
		})
		return
	}

	// Filtrar las mascotas que existen en la tabla tags
	var filteredPets []Pet
	for _, pet := range pets {
		var tag models.Tag
		err := setup.DB.Where("uid = ?", pet.UID).First(&tag).Error
		if err != nil {
			// Si no se encuentra en la tabla tags, omitir este pet
			fmt.Printf("Mascota con UID %s no encontrada en la tabla tags, eliminando de la lista.\n", pet.UID)
			continue
		}

		// Si se encuentra, agregarlo al array filtrado
		filteredPets = append(filteredPets, pet)
	}

	// Log para verificar que las mascotas han sido filtradas
	fmt.Println("Mascotas filtradas:", filteredPets)

	// Renderizar la plantilla HTML con los datos del usuario y de las mascotas filtradas
	c.HTML(http.StatusOK, "home.html", gin.H{
		"usuario": userInfo,
		"pets":    filteredPets, // Usamos las mascotas filtradas
	})
}

func ShowUserProfile(c *gin.Context) {
	fmt.Println("ShowUserAndPetList called")

	// Obtener sesión
	session := sessions.Default(c)
	userEmail := session.Get("email")
	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	// Verificar si el usuario está autenticado
	if userEmail == nil {
		c.HTML(http.StatusUnauthorized, "user-profile.html", gin.H{
			"error": "Usuario no autenticado, por favor inicia sesión.",
		})
		return
	}

	// Convertir a string
	username, ok := userEmail.(string)
	if !ok {
		c.HTML(http.StatusInternalServerError, "user-profile.html", gin.H{
			"error": "Error al procesar el usuario en la sesión.",
		})
		return
	}

	// Obtener información del usuario
	userInfo, err := FetchUserInfo(username)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "user-profile.html", gin.H{
			"error": "Error al obtener la información del usuario.",
		})
		return
	}

	fmt.Printf("Usuario: %+v\n", userInfo) // Esto imprimirá la información del usuario en la consola

	// Renderizar la plantilla HTML con los datos del usuario y de las mascotas
	c.HTML(http.StatusOK, "settings.html", gin.H{
		"usuario": userInfo,
	})
}

func ShowSuperuserProfile(c *gin.Context) {
	fmt.Println("ShowUserAndPetList called")

	// Obtener sesión
	session := sessions.Default(c)
	userEmail := session.Get("email")
	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	// Verificar si el usuario está autenticado
	if userEmail == nil {
		c.HTML(http.StatusUnauthorized, "superuserSettings.html", gin.H{
			"error": "Usuario no autenticado, por favor inicia sesión.",
		})
		return
	}

	// Convertir a string
	username, ok := userEmail.(string)
	if !ok {
		c.HTML(http.StatusInternalServerError, "superuserSettings.html", gin.H{
			"error": "Error al procesar el usuario en la sesión.",
		})
		return
	}

	// Obtener información del usuario
	userInfo, err := FetchUserInfo(username)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "superuserSettings.html", gin.H{
			"error": "Error al obtener la información del usuario.",
		})
		return
	}

	fmt.Printf("Usuario: %+v\n", userInfo) // Esto imprimirá la información del usuario en la consola

	// Renderizar la plantilla HTML con los datos del usuario y de las mascotas
	c.HTML(http.StatusOK, "superuserSettings.html", gin.H{
		"usuario": userInfo,
	})
}

func ShowClientDetails(c *gin.Context) {
	fmt.Println("ShowClientDetails called") // Log para confirmar que la función fue llamada

	// Obtener el email desde los parámetros de la URL
	userEmail := c.DefaultQuery("email", "") // `email` es el parámetro en la URL

	if userEmail == "" {
		// Log si el email está vacío
		fmt.Println("El email está vacío")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "El email es obligatorio.",
		})
		return
	}

	// Obtener la información del usuario usando el email
	userInfo, err := FetchUserInfo(userEmail)
	if err != nil {
		// Log en caso de error al obtener la información del usuario
		fmt.Println("Error al obtener la información del usuario:", err)

		// Intentar obtener la información del usuario desde la tabla UsuariosNoPiimtag
		var userNoPiimtag models.UsuariosNoPiimtag
		err := setup.DB.Where("email = ?", userEmail).First(&userNoPiimtag).Error
		if err != nil {
			// Si no se encuentra el usuario en ninguna de las dos tablas
			fmt.Println("Usuario no encontrado en ninguna de las tablas.")
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Usuario no encontrado.",
			})
			return
		}

		// Si encontramos el usuario en UsuariosNoPiimtag, se lo asignamos a userInfo
		userInfo = mapToUserInfo(userNoPiimtag)

		// Log para confirmar que el usuario fue encontrado en UsuariosNoPiimtag
		fmt.Println("Usuario encontrado en UsuariosNoPiimtag:", userInfo)
	}

	// Log para verificar que la información del usuario ha sido obtenida correctamente
	fmt.Println("Información del usuario obtenida:", userInfo)

	// Obtener la lista de mascotas asociadas al usuario
	pets, err := FetchPetList(userEmail)
	if err != nil {
		// Log en caso de error al obtener la lista de mascotas
		fmt.Println("Error al obtener la lista de mascotas:", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Error al obtener la lista de mascotas.",
		})
		return
	}

	// Log para verificar que la lista de mascotas ha sido obtenida correctamente
	fmt.Println("Lista de mascotas obtenida:", pets)

	// Imprimir la información del usuario para depuración
	fmt.Printf("Usuario completo: %+v\n", userInfo)

	// Verificar si hay mascotas antes de proceder con la plantilla
	if len(pets) == 0 {
		fmt.Println("El usuario no tiene mascotas asociadas.")
	}

	session := sessions.Default(c)

	// Guardar los valores en la sesión
	session.Set("clientEmail", userInfo.Email)
	session.Set("clientName", userInfo.Nombre)

	// Asegúrate de guardar la sesión después de haber configurado los valores
	session.Save()

	// Recuperar los valores correctamente
	clientEmail := session.Get("clientEmail") // Usamos "clientEmail" y "clientName"
	clientName := session.Get("clientName")

	// Verificar si los valores están almacenados correctamente
	fmt.Println("Client Email:", clientEmail)
	fmt.Println("Client Name:", clientName)
	username := session.Get("nombre")
	email := session.Get("email")

	UIDVets := session.Get("UIDVets")
	UserType := session.Get("user_type")
	municipio := session.Get("municipio")
	estado := session.Get("estado")

	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	// Renderizar la plantilla HTML con los datos obtenidos del usuario y las mascotas
	c.HTML(http.StatusOK, "clientDetails.html", gin.H{
		"usuario":        userInfo,
		"pets":           pets,
		"nombre_usuario": username, // Pasar el tipo de usuario a la vista
		"email":          email,
		"UIDVets":        UIDVets,
		"user_type":      UserType,
		"municipio":      municipio,
		"estado":         estado,
	})
}

// mapToUserInfo mapea la estructura UsuariosNoPiimtag a la estructura Usuario
func mapToUserInfo(u models.UsuariosNoPiimtag) Usuario {
	// Mapeo directo de los campos de UsuariosNoPiimtag a Usuario
	return Usuario{
		Email:     u.Email,
		Nombre:    u.Nombre,
		Direccion: u.Direccion,
		Telefono:  u.Telefono,
		// Asignar valores vacíos o predeterminados para los campos que no están en UsuariosNoPiimtag
		Municipio:       "",    // Puedes llenarlo con un valor predeterminado si lo tienes
		Estado:          "",    // Lo mismo para este campo
		UserType:        "",    // Lo mismo para este campo
		StatusEmail:     false, // Asignar un valor predeterminado (si no tienes esta información)
		StatusTelefono:  false, // Lo mismo para este campo
		StatusDireccion: false, // Lo mismo para este campo
		FotoPerfil:      "",    // Lo mismo para este campo
	}
}

// FetchUserInfo obtiene la información del usuario a partir de su email
func FetchUserInfo(email string) (Usuario, error) {
	url := "https://piimtag.com/getUser"

	requestBody, err := json.Marshal(map[string]string{"email": email})
	if err != nil {
		return Usuario{}, fmt.Errorf("error creating request body: %v", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		return Usuario{}, fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Usuario{}, fmt.Errorf("error: received status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Usuario{}, fmt.Errorf("error reading response: %v", err)
	}

	// Deserializar la respuesta JSON
	var response struct {
		Usuario Usuario `json:"Usuario"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return Usuario{}, fmt.Errorf("error unmarshalling response: %v", err)
	}

	return response.Usuario, nil
}

// FetchPetsByEmail obtiene la lista de mascotas asociadas a un email
func FetchPetList(email string) ([]Pet, error) {
	url := "https://piimtag.com/MascotaList"

	// Crear el cuerpo de la solicitud en JSON
	requestBody, err := json.Marshal(map[string]string{"email": email})
	if err != nil {
		return nil, fmt.Errorf("error creating request body: %v", err)
	}

	// Realizar la solicitud POST
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	// Verificar el código de estado de la respuesta
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("error: received status code %d", resp.StatusCode)
	}

	// Leer el cuerpo de la respuesta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %v", err)
	}

	// Deserializar la respuesta JSON
	var pets []Pet
	if err := json.Unmarshal(body, &pets); err != nil {
		return nil, fmt.Errorf("error unmarshalling response: %v", err)
	}

	// Retornar la lista de mascotas
	return pets, nil
}

func ShowVetProfile(c *gin.Context) {
	fmt.Println("ShowVetProfile called")

	// Obtener sesión
	session := sessions.Default(c)

	// Obtener email y tipo de usuario desde la sesión
	userEmail := session.Get("email")
	userType := session.Get("user_type")
	lastActivity := session.Get("last_activity")
	if lastActivity != nil {
		if ts, ok := lastActivity.(int64); ok {
			lastTime := time.Unix(ts, 0)
			if time.Since(lastTime) > 4*time.Hour {
				session.Clear()
				session.Save()
				c.Redirect(http.StatusFound, "/login")
				fmt.Println("Sesión expiró por inactividad, redirigiendo a /login")
				return
			}
		} else {
			fmt.Println("Error: last_activity no es un int64 válido")
		}
	}

	// Actualizar la hora de la última actividad
	session.Set("last_activity", time.Now())
	session.Save()

	// Depurar valores de sesión
	fmt.Printf("Sesion obtenida - Email: %v, UserType: %v\n", userEmail, userType)

	// Verificar si el usuario está autenticado y si tiene tipo de usuario
	if userEmail == nil || userType == nil {
		fmt.Println("Error: Usuario no autenticado o tipo de usuario no encontrado.")
		c.HTML(http.StatusUnauthorized, "vetSettings.html", gin.H{
			"error": "Usuario no autenticado o tipo de usuario no encontrado. Por favor inicia sesión.",
		})
		return
	}

	// Convertir el email y el tipo de usuario a strings
	email, okEmail := userEmail.(string)
	userTypeStr, okUserType := userType.(string)

	// Depurar si las conversiones fueron exitosas
	fmt.Printf("Conversion de tipos - Email: %v, UserType: %v\n", okEmail, okUserType)

	if !okEmail || !okUserType {
		fmt.Println("Error: Fallo en la conversión de tipos de usuario o email.")
		c.HTML(http.StatusInternalServerError, "vetSettings.html", gin.H{
			"error": "Error al procesar el usuario o el tipo de usuario en la sesión.",
		})
		return
	}

	// Obtener información del usuario, pasando tanto el email como el tipo de usuario
	fmt.Println("Llamando a FetchVetInfo con Email:", email, "y UserType:", userTypeStr)
	userInfo, err := FetchVetInfo(email, userTypeStr)
	if err != nil {
		fmt.Println("Error al obtener la información del usuario:", err)
		c.HTML(http.StatusInternalServerError, "vetSettings.html", gin.H{
			"error": "Error al obtener la información del usuario.",
		})
		return
	}

	// Depurar la información del usuario obtenida
	fmt.Printf("Información del usuario obtenida: %+v\n", userInfo)

	// Renderizar la plantilla HTML con los datos del usuario y de las mascotas
	fmt.Println("Renderizando la plantilla HTML con los datos del usuario.")
	c.HTML(http.StatusOK, "vetSettings.html", gin.H{
		"usuario":   userInfo,
		"user_type": userTypeStr, // Pasar el tipo de usuario también si es necesario
	})
}

func FetchVetInfo(email string, userType string) (interface{}, error) {
	var usuario interface{}

	// Verificar el tipo de usuario y consultar la tabla correspondiente
	if userType == "Veterinario" {
		var veterinario models.Veterinarios
		// Consultar la base de datos para obtener los detalles del veterinario
		if err := setup.DB.Where("email = ?", email).First(&veterinario).Error; err != nil {
			return nil, fmt.Errorf("error al obtener veterinario: %v", err)
		}
		// Asignar el veterinario encontrado como usuario
		usuario = veterinario
	} else if userType == "Veterinaria" {
		var veterinaria models.Veterinarias
		// Consultar la base de datos para obtener los detalles de la veterinaria
		if err := setup.DB.Where("email = ?", email).First(&veterinaria).Error; err != nil {
			return nil, fmt.Errorf("error al obtener veterinaria: %v", err)
		}
		// Asignar la veterinaria encontrada como usuario
		usuario = veterinaria
	} else {
		return nil, fmt.Errorf("tipo de usuario desconocido: %v", userType)
	}

	// Devolver el usuario con los datos obtenidos
	return usuario, nil
}
