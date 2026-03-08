package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"Vet-Unificado/internal/mobile/dto"
	"Vet-Unificado/internal/mobile/utils"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
)

type MeHandler struct{}

func NewMeHandler() *MeHandler {
	return &MeHandler{}
}

func (h *MeHandler) Me(c *gin.Context) {

	userEmailValue, exists := c.Get("user_email")
	if !exists {
		utils.Fail(c, http.StatusUnauthorized, "No autorizado", "MISSING_USER_EMAIL", "")
		return
	}

	email := userEmailValue.(string)

	var usuario models.Usuario

	if err := setup.DB.
		Where("Email = ?", email).
		Where("Usertype = ?", "Cliente").
		First(&usuario).Error; err != nil {

		utils.Fail(c, http.StatusUnauthorized, "Usuario no autorizado", "INVALID_USER", "")
		return
	}

	utils.Success(c, http.StatusOK, "Perfil obtenido", dto.MeResponse{
		Email:  usuario.Email,
		Name:   usuario.Nombre,
		Role:   usuario.UserType,
		Status: usuario.Status,
	})
}
