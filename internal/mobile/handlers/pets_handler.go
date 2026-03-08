package handlers

import (
	"net/http"

	mobilemodels "Vet-Unificado/internal/mobile/models"
	"Vet-Unificado/internal/mobile/services"

	"github.com/gin-gonic/gin"
)

type PetsHandler struct {
	service *services.PetsService
}

func NewPetsHandler() *PetsHandler {
	return &PetsHandler{
		service: services.NewPetsService(),
	}
}

func (h *PetsHandler) GetMyPets(c *gin.Context) {
	email := c.GetString("mobile_user_email")

	pets, err := h.service.GetPetsByOwnerEmail(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, mobilemodels.APIResponse{
			Success: false,
			Message: "No se pudieron obtener las mascotas",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, mobilemodels.APIResponse{
		Success: true,
		Message: "Mascotas obtenidas correctamente",
		Data:    pets,
	})
}

func (h *PetsHandler) GetPetDetail(c *gin.Context) {
	email := c.GetString("mobile_user_email")
	uid := c.Param("uid")

	pet, err := h.service.GetPetByUIDAndOwner(uid, email)
	if err != nil {
		c.JSON(http.StatusNotFound, mobilemodels.APIResponse{
			Success: false,
			Message: "Mascota no encontrada",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, mobilemodels.APIResponse{
		Success: true,
		Message: "Mascota obtenida correctamente",
		Data:    pet,
	})
}

func (h *PetsHandler) CreatePet(c *gin.Context) {
	email := c.GetString("mobile_user_email")
	name := c.GetString("mobile_user_name")

	var req mobilemodels.CreatePetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, mobilemodels.APIResponse{
			Success: false,
			Message: "Datos inválidos",
			Error:   err.Error(),
		})
		return
	}

	pet, err := h.service.CreatePet(email, name, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, mobilemodels.APIResponse{
			Success: false,
			Message: "No se pudo crear la mascota",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, mobilemodels.APIResponse{
		Success: true,
		Message: "Mascota creada correctamente",
		Data:    pet,
	})
}

func (h *PetsHandler) UpdatePet(c *gin.Context) {
	email := c.GetString("mobile_user_email")
	uid := c.Param("uid")

	var req mobilemodels.UpdatePetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, mobilemodels.APIResponse{
			Success: false,
			Message: "Datos inválidos",
			Error:   err.Error(),
		})
		return
	}

	pet, err := h.service.UpdatePet(uid, email, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, mobilemodels.APIResponse{
			Success: false,
			Message: "No se pudo actualizar la mascota",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, mobilemodels.APIResponse{
		Success: true,
		Message: "Mascota actualizada correctamente",
		Data:    pet,
	})
}

func (h *PetsHandler) UpdatePetLocation(c *gin.Context) {
	email := c.GetString("mobile_user_email")
	uid := c.Param("uid")

	var req mobilemodels.UpdatePetLocationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, mobilemodels.APIResponse{
			Success: false,
			Message: "Datos inválidos",
			Error:   err.Error(),
		})
		return
	}

	if err := h.service.UpdatePetLocation(uid, email, req); err != nil {
		c.JSON(http.StatusInternalServerError, mobilemodels.APIResponse{
			Success: false,
			Message: "No se pudo actualizar la ubicación",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, mobilemodels.APIResponse{
		Success: true,
		Message: "Ubicación actualizada correctamente",
	})
}

func (h *PetsHandler) UpdateLostStatus(c *gin.Context) {
	email := c.GetString("mobile_user_email")
	uid := c.Param("uid")

	var req mobilemodels.UpdateLostStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, mobilemodels.APIResponse{
			Success: false,
			Message: "Datos inválidos",
			Error:   err.Error(),
		})
		return
	}

	if err := h.service.UpdateLostStatus(uid, email, req.IsLost); err != nil {
		c.JSON(http.StatusInternalServerError, mobilemodels.APIResponse{
			Success: false,
			Message: "No se pudo actualizar el estado de extravío",
			Error:   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, mobilemodels.APIResponse{
		Success: true,
		Message: "Estado de extravío actualizado correctamente",
	})
}
