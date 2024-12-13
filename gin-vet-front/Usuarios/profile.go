package usuarios

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

type Usuario struct {
	Email           string `json:"email"`
	Nombre          string `json:"nombre"`
	Direccion       string `json:"direccion"`
	Telefono        string `json:"telefono"`
	UserType        string `json:"usertype"`
	StatusEmail     bool   `json:"status_email"`
	StatusTelefono  bool   `json:"status_telefono"`
	StatusDireccion bool   `json:"status_direccion"`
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

	// Obtener la lista de mascotas
	pets, err := FetchPetList(username)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "user-profile.html", gin.H{
			"error": "Error al obtener la lista de mascotas.",
		})
		return
	}

	fmt.Printf("Usuario: %+v\n", userInfo) // Esto imprimirá la información del usuario en la consola

	// Renderizar la plantilla HTML con los datos del usuario y de las mascotas
	c.HTML(http.StatusOK, "user-profile.html", gin.H{
		"usuario": userInfo,
		"pets":    pets,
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
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Error al obtener la información del usuario.",
		})
		return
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
	username := session.Get("nombre")
	email := session.Get("email")
	UIDVets := session.Get("UIDVets")
	UserType := session.Get("user_type")

	// Renderizar la plantilla HTML con los datos obtenidos del usuario y las mascotas
	c.HTML(http.StatusOK, "vet-client-details.html", gin.H{
		"usuario":        userInfo,
		"pets":           pets,
		"nombre_usuario": username, // Pasar el tipo de usuario a la vista
		"email":          email,
		"UIDVets":        UIDVets,
		"user_type":      UserType,
	})
}

// FetchUserInfo obtiene la información del usuario a partir de su email
func FetchUserInfo(email string) (Usuario, error) {
	url := "http://127.0.0.1:8080/getUser"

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
	url := "http://127.0.0.1:8080/MascotaList"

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
