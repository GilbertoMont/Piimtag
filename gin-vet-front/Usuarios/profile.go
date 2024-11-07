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

// FetchUserInfo obtiene la información del usuario a partir de su email
func FetchUserInfo(email string) (Usuario, error) {
	url := "https://www.piimtag.com/getUser"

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
	url := "https://www.piimtag.com/MascotaList"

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
