package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"priceiq-backend/config"
	"priceiq-backend/middleware"
	"priceiq-backend/models"
	"priceiq-backend/services"
	"priceiq-backend/utils"
)

type AuthHandler struct {
	authService *services.AuthService
	validator   *utils.Validator
}

func NewAuthHandler(authService *services.AuthService, validator *utils.Validator) *AuthHandler {
	return &AuthHandler{authService: authService, validator: validator}
}

func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	var req models.SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.ValidationErrorResponse(w, err)
		return
	}

	resp, err := h.authService.Signup(&req)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusBadRequest, err.Error(), config.ErrorAuthentication)
		return
	}

	utils.SuccessResponse(w, http.StatusCreated, resp)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.ValidationErrorResponse(w, err)
		return
	}

	resp, err := h.authService.Login(&req)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusUnauthorized, err.Error(), config.ErrorAuthentication)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, resp)
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req models.RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.ValidationErrorResponse(w, err)
		return
	}

	resp, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusUnauthorized, err.Error(), config.ErrorAuthentication)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, resp)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	h.authService.Logout(token)
	utils.SuccessResponse(w, http.StatusOK, map[string]string{"message": "Logged out"})
}

func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	profile, err := h.authService.GetProfile(userID)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusNotFound, "Profile not found", config.ErrorNotFound)
		return
	}
	utils.SuccessResponse(w, http.StatusOK, profile)
}

func (h *AuthHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req models.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	profile, err := h.authService.UpdateProfile(userID, &req)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}
	utils.SuccessResponse(w, http.StatusOK, profile)
}
