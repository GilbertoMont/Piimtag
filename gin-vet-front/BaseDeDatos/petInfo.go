package basededatos

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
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
func FetchPetInfo(uid string) (models.Pet, error) {
	url := "https://www.piimtag.com/getMascota"

	// Create the request body as JSON
	requestBody, err := json.Marshal(map[string]string{"uid": uid})
	if err != nil {
		return models.Pet{}, fmt.Errorf("error creating request body: %v", err)
	}

	// Create the request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return models.Pet{}, fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return models.Pet{}, fmt.Errorf("error sending request: %v", err)
	}
	defer resp.Body.Close()

	// Check the response status code
	if resp.StatusCode != http.StatusOK {
		return models.Pet{}, fmt.Errorf("error: received status code %d", resp.StatusCode)
	}

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return models.Pet{}, fmt.Errorf("error reading response: %v", err)
	}

	// Deserialize the response into the PetResponse model
	var petResponse struct {
		Mascota models.Pet `json:"mascota"`
	}
	if err := json.Unmarshal(body, &petResponse); err != nil {
		return models.Pet{}, fmt.Errorf("error unmarshalling response: %v", err)
	}

	// Convert string dates to the desired format
	if petResponse.Mascota.FechaNacimiento != "" {
		fechaNacimiento, err := time.Parse(time.RFC3339, petResponse.Mascota.FechaNacimiento)
		if err == nil {
			petResponse.Mascota.FechaNacimiento = fechaNacimiento.Format("2006-01-02")
		}
	}
	if petResponse.Mascota.UltimaVezVisto != "" {
		ultimaVezVisto, err := time.Parse(time.RFC3339, petResponse.Mascota.UltimaVezVisto)
		if err == nil {
			petResponse.Mascota.UltimaVezVisto = ultimaVezVisto.Format("2006-01-02")
		}
	}

	// Return the pet information
	return petResponse.Mascota, nil
}

// FetchUserAndPetInfo retrieves user and pet information from the backend based on the given UID.
func FetchUserAndPetInfo(uid string) (UserMascotaResponse, error) {
	url := "https://www.piimtag.com/petView"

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
	if userPetResponse.Mascota.FechaExtraviado != "" {
		fechaExtraviado, err := time.Parse(time.RFC3339, userPetResponse.Mascota.FechaExtraviado)
		if err == nil {
			userPetResponse.Mascota.FechaExtraviado = fechaExtraviado.Format("02-01-2006")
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
