package handlers

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"Vet-Unificado/internal/mobile/dto"
	"Vet-Unificado/internal/mobile/services"
	"Vet-Unificado/internal/mobile/utils"

	models "Vet-Unificado/Vet/Models"
	setup "Vet-Unificado/Vet/Setup"
	mobilemodels "Vet-Unificado/internal/mobile/models"
)

type AuthHandler struct {
	TokenService *services.TokenService
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		TokenService: services.NewTokenService(
			os.Getenv("MOBILE_ACCESS_SECRET"),
			os.Getenv("MOBILE_REFRESH_SECRET"),
		),
	}
}

func (h *AuthHandler) Login(c *gin.Context) {

	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Datos inválidos", "INVALID_BODY", err.Error())
		return
	}

	email := strings.TrimSpace(strings.ToLower(req.Email))
	password := req.Password

	var usuario models.Usuario

	err := setup.DB.
		Where("Email = ?", email).
		Where("Usertype = ?", "Cliente").
		First(&usuario).Error

	if err != nil {
		utils.Fail(c, http.StatusUnauthorized, "Credenciales inválidas", "INVALID_CREDENTIALS", "Usuario no encontrado")
		return
	}

	if usuario.Status != 1 {
		utils.Fail(c, http.StatusUnauthorized, "Cuenta inactiva", "ACCOUNT_DISABLED", "")
		return
	}

	if !services.CheckPasswordHash(password, usuario.Password) {
		utils.Fail(c, http.StatusUnauthorized, "Credenciales inválidas", "INVALID_CREDENTIALS", "Contraseña incorrecta")
		return
	}

	accessToken, expiresIn, err := h.TokenService.GenerateAccessToken(usuario.Email, "Cliente")
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Error generando token", "TOKEN_ERROR", err.Error())
		return
	}

	refreshToken, err := h.TokenService.GenerateRefreshToken(usuario.Email, "Cliente")
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "Error generando token", "TOKEN_ERROR", err.Error())
		return
	}

	tokenHash := services.Sha256String(refreshToken)

	refreshRecord := mobilemodels.MobileRefreshToken{
		Email:      usuario.Email,
		TokenHash:  tokenHash,
		DeviceName: c.GetHeader("X-Device-Name"),
		Platform:   "flutter",
		IsRevoked:  false,
		ExpiresAt:  time.Now().Add(h.TokenService.RefreshExpiration()),
	}

	if err := setup.DB.Create(&refreshRecord).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "No se pudo guardar refresh token", "REFRESH_STORE_ERROR", err.Error())
		return
	}

	utils.Success(c, http.StatusOK, "Login exitoso", dto.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		User: dto.MobileUser{
			Email:  usuario.Email,
			Name:   usuario.Nombre,
			Role:   usuario.UserType,
			Status: usuario.Status,
		},
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Datos inválidos", "INVALID_BODY", err.Error())
		return
	}

	claims, err := h.TokenService.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		utils.Fail(c, http.StatusUnauthorized, "Refresh token inválido o expirado", "INVALID_REFRESH_TOKEN", err.Error())
		return
	}

	tokenHash := services.Sha256String(req.RefreshToken)

	var savedToken mobilemodels.MobileRefreshToken
	if err := setup.DB.
		Where("Email = ?", claims.Email).
		Where("TokenHash = ?", tokenHash).
		Where("IsRevoked = ?", false).
		First(&savedToken).Error; err != nil {
		utils.Fail(c, http.StatusUnauthorized, "Refresh token no válido", "REFRESH_TOKEN_NOT_FOUND", "")
		return
	}

	if time.Now().After(savedToken.ExpiresAt) {
		utils.Fail(c, http.StatusUnauthorized, "Refresh token expirado", "REFRESH_TOKEN_EXPIRED", "")
		return
	}

	accessToken, expiresIn, err := h.TokenService.GenerateAccessToken(claims.Email, claims.Role)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "No se pudo generar access token", "TOKEN_ERROR", err.Error())
		return
	}

	newRefreshToken, err := h.TokenService.GenerateRefreshToken(claims.Email, claims.Role)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "No se pudo generar refresh token", "TOKEN_ERROR", err.Error())
		return
	}

	// rotación del refresh token
	newHash := services.Sha256String(newRefreshToken)
	savedToken.TokenHash = newHash
	savedToken.ExpiresAt = time.Now().Add(h.TokenService.RefreshExpiration())

	if err := setup.DB.Save(&savedToken).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "No se pudo actualizar refresh token", "REFRESH_ROTATION_ERROR", err.Error())
		return
	}

	utils.Success(c, http.StatusOK, "Token renovado correctamente", dto.RefreshResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "Datos inválidos", "INVALID_BODY", err.Error())
		return
	}

	tokenHash := services.Sha256String(req.RefreshToken)

	if err := setup.DB.Model(&mobilemodels.MobileRefreshToken{}).
		Where("TokenHash = ?", tokenHash).
		Update("IsRevoked", true).Error; err != nil {
		utils.Fail(c, http.StatusInternalServerError, "No se pudo cerrar sesión", "LOGOUT_ERROR", err.Error())
		return
	}

	utils.Success(c, http.StatusOK, "Sesión cerrada correctamente", nil)
}
