package main

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"theneon.group/umoja/internal/auth"
)

type authHandler struct {
	service *auth.Service
}

func newAuthHandler(service *auth.Service) *authHandler {
	return &authHandler{service: service}
}

type authResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int       `json:"expires_in"`
	Role         auth.Role `json:"role"`
	ResidentID   string    `json:"resident_id,omitempty"`
	AccountID    string    `json:"account_id"`
	Email        string    `json:"email"`
}

type accountResponse struct {
	ID         string    `json:"id"`
	Email      string    `json:"email"`
	Role       auth.Role `json:"role"`
	ResidentID string    `json:"resident_id,omitempty"`
}

func (handler *authHandler) register(context *gin.Context) {
	var request struct {
		Email      string `json:"email"`
		Password   string `json:"password"`
		ResidentID string `json:"resident_id"`
	}
	if err := context.ShouldBindJSON(&request); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if strings.TrimSpace(request.ResidentID) == "" {
		context.JSON(http.StatusBadRequest, gin.H{"error": "resident_id is required"})
		return
	}

	account, err := handler.service.Store.CreateAccount(
		context,
		request.Email,
		request.Password,
		auth.RoleResident,
		strings.TrimSpace(request.ResidentID),
	)
	switch {
	case errors.Is(err, auth.ErrEmailExists):
		context.JSON(http.StatusConflict, gin.H{"error": "email already exists"})
		return
	case errors.Is(err, auth.ErrWeakPassword):
		context.JSON(http.StatusBadRequest, gin.H{"error": "email and a password of at least 8 characters are required"})
		return
	case err != nil:
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	handler.respondWithTokens(context, http.StatusCreated, account)
}

func (handler *authHandler) login(context *gin.Context) {
	var request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := context.ShouldBindJSON(&request); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	account, err := handler.service.Store.Authenticate(context, request.Email, request.Password)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	handler.respondWithTokens(context, http.StatusOK, account)
}

func (handler *authHandler) refresh(context *gin.Context) {
	var request struct {
		RefreshToken string `json:"refres_token"`
	}
	if err := context.ShouldBindJSON(&request); err != nil || request.RefreshToken == "" {
		context.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token is required"})
		return
	}

	subject, err := handler.service.Tokens.ParseRefresh(request.RefreshToken)
	if err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
		return
	}

	account, err := handler.service.Store.GetByID(context, subject)
	if errors.Is(err, auth.ErrNotFound) {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "account no longer exists"})
		return
	}
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	handler.respondWithTokens(context, http.StatusOK, account)
}

func (handler *authHandler) me(context *gin.Context) {
	claims, ok := auth.CurrentClaims(context)
	if !ok {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "not authenticated"})
		return
	}

	account, err := handler.service.Store.GetByID(context, claims.Subject)
	if errors.Is(err, auth.ErrNotFound) {
		context.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
		return
	}
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, toAccountResponse(account))
}

func (handler *authHandler) listAccounts(context *gin.Context) {
	accounts, err := handler.service.Store.ListAccounts(context)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	out := make([]accountResponse, 0, len(accounts))
	for _, account := range accounts {
		out = append(out, toAccountResponse(account))
	}
	context.JSON(http.StatusOK, out)
}

func (handler *authHandler) respondWithTokens(context *gin.Context, status int, account auth.Account) {
	pair, err := handler.service.Tokens.Issue(account)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "failed to issue tokens"})
		return
	}

	context.JSON(status, authResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    pair.ExpiresIn,
		Role:         account.Role,
		ResidentID:   account.ResidentID,
		AccountID:    account.ID,
		Email:        account.Email,
	})
}

func toAccountResponse(account auth.Account) accountResponse {
	return accountResponse{
		ID:         account.ID,
		Email:      account.Email,
		Role:       account.Role,
		ResidentID: account.ResidentID,
	}
}
