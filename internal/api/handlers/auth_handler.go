package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"go-otp-auth/internal/auth"
)

type AuthHandler struct {
	service *auth.Service
}

func NewAuthHandler(service *auth.Service) *AuthHandler {
	return &AuthHandler{service: service}
}

type requestOTPBody struct {
	Phone string `json:"phone"`
}

func (h *AuthHandler) RequestOTP(w http.ResponseWriter, r *http.Request) {
	var body requestOTPBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	if body.Phone == "" {
		writeError(w, http.StatusBadRequest, "Phone number is required")
		return
	}

	err := h.service.RequestOTP(r.Context(), body.Phone)
	if err != nil {
		// --- ADDED ERROR CHECK ---
		// Check if the error is our specific rate limit error.
		if errors.Is(err, auth.ErrTooManyRequests) {
			writeError(w, http.StatusTooManyRequests, "You have made too many requests. Please try again later.")
			return
		}
		// --- END OF ADDED CHECK ---
		writeError(w, http.StatusInternalServerError, "Failed to request OTP")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "OTP sent successfully"})
}

type verifyOTPBody struct {
	Phone string `json:"phone"`
	OTP   string `json:"otp"`
}

func (h *AuthHandler) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	var body verifyOTPBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	user, token, err := h.service.VerifyOTP(r.Context(), body.Phone, body.OTP)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidOTP) {
			writeError(w, http.StatusUnauthorized, "Invalid OTP")
		} else {
			writeError(w, http.StatusInternalServerError, "Failed to verify OTP")
		}
		return
	}

	response := map[string]interface{}{
		"token": token,
		"user":  user,
	}
	writeJSON(w, http.StatusOK, response)
}
