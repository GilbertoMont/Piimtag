package basededatos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	mo "Vet-Unificado/Vet/Models"
	models "Vet-Unificado/gin-vet-front/Models"
)

type UserMascotaResponse struct {
	Usuario mo.Usuario  `json:"usuario"`
	Mascota mo.Mascotas `json:"mascota"`
}

// FetchPetInfo retrieves pet information from the backend based on the given UID.
func FetchPetInfo(uid string) (pet models.Pet, url string, emaild string, err error) {
	apiURL := "http://127.0.0.1:8080/getMascota"

	// Armar el body JSON de la petición
	requestBody, err := json.Marshal(map[string]string{"uid": uid})
	if err != nil {
		err = fmt.Errorf("error creando el cuerpo de la solicitud: %v", err)
		return
	}

	// Crear la solicitud HTTP
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(requestBody))
	if err != nil {
		err = fmt.Errorf("error creando la solicitud: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	// Enviar la solicitud
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		err = fmt.Errorf("error enviando la solicitud: %v", err)
		return
	}
	defer resp.Body.Close()

	// Verificar código de respuesta
	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("error: código de estado recibido %d", resp.StatusCode)
		return
	}

	// Leer y deserializar la respuesta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		err = fmt.Errorf("error leyendo la respuesta: %v", err)
		return
	}

	// Estructura temporal para parsear la respuesta
	var petResponse struct {
		Mascota models.Pet `json:"mascota"`
		URL     string     `json:"url"`
		Email   string     `json:"emaild"`
	}

	if err = json.Unmarshal(body, &petResponse); err != nil {
		err = fmt.Errorf("error al deserializar la respuesta: %v", err)
		return
	}

	// Parsear fechas si vienen con formato RFC3339
	if petResponse.Mascota.FechaNacimiento != "" {
		if fechaNacimiento, parseErr := time.Parse(time.RFC3339, petResponse.Mascota.FechaNacimiento); parseErr == nil {
			petResponse.Mascota.FechaNacimiento = fechaNacimiento.Format("2006-01-02")
		}
	}
	if petResponse.Mascota.UltimaVezVisto != "" {
		if ultimaVez, parseErr := time.Parse(time.RFC3339, petResponse.Mascota.UltimaVezVisto); parseErr == nil {
			petResponse.Mascota.UltimaVezVisto = ultimaVez.Format("2006-01-02")
		}
	}

	fmt.Println(petResponse.URL)
	// Retornar resultados
	return petResponse.Mascota, petResponse.URL, petResponse.Email, nil
}

// FetchUserAndPetInfo retrieves user and pet information from the backend based on the given UID.
func FetchUserAndPetInfo(uid string) (UserMascotaResponse, error) {
	url := "http://127.0.0.1:8080/petView"

	// Create the request body as JSON
	requestBody, err := json.Marshal(map[string]string{"uid": uid})
	if err != nil {
		return UserMascotaResponse{}, fmt.Errorf("error creating request body: %v", err)
	}

	// Create the request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return UserMascotaResponse{}, fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return UserMascotaResponse{}, fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	// Check the response status code
	if resp.StatusCode != http.StatusOK {
		return UserMascotaResponse{}, fmt.Errorf("error: received status code %d", resp.StatusCode)
	}

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return UserMascotaResponse{}, fmt.Errorf("error reading response: %v", err)
	}

	// Deserialize the response into the UserMascotaResponse model
	var userPetResponse UserMascotaResponse
	if err := json.Unmarshal(body, &userPetResponse); err != nil {
		return UserMascotaResponse{}, fmt.Errorf("error unmarshalling response: %v", err)
	}

	// Convert string dates to the desired format
	if userPetResponse.Mascota.FechaNacimiento != "" {
		fechaNacimiento, err := time.Parse(time.RFC3339, userPetResponse.Mascota.FechaNacimiento)
		if err == nil {
			userPetResponse.Mascota.FechaNacimiento = fechaNacimiento.Format("02-01-2006")
		}
	}
	// Verificar si FechaExtraviado no es nil y si tiene valor (no está vacío)
	if userPetResponse.Mascota.FechaExtraviado != nil && *userPetResponse.Mascota.FechaExtraviado != "" {
		// Intentamos parsear la fecha con el formato RFC3339
		fechaExtraviado, err := time.Parse(time.RFC3339, *userPetResponse.Mascota.FechaExtraviado)
		if err == nil {
			// Si la fecha es válida, la formateamos en el formato "DD-MM-YYYY"
			formattedDate := fechaExtraviado.Format("02-01-2006")
			// Asignamos la fecha formateada al campo FechaExtraviado
			userPetResponse.Mascota.FechaExtraviado = &formattedDate
		} else {
			// Si el parseo falla, puedes manejar el error aquí
			log.Println("Error al parsear la fecha:", err)
		}
	}
	if userPetResponse.Mascota.UltimaVezVisto != nil {
		// Formatear la fecha a la representación deseada (en este caso "2006-01-02")
		formattedDate := userPetResponse.Mascota.UltimaVezVisto.Format("02-01-2006")

		parsedDate, err := time.Parse("02-01-2006", formattedDate)
		if err == nil {
			userPetResponse.Mascota.UltimaVezVisto = &parsedDate // Asignar puntero a parsedDate
		}
	}

	// Return the user and pet information
	return userPetResponse, nil
}
