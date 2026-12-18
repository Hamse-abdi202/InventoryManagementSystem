package dtos

import "github.com/invon/inventory/models"

type CreateUserDto struct {
	EmailAddress string `json:"emailAddress" binding:"required,email"`
	Password     string `json:"password" binding:"required,min=8,max=128"`
	FullName     string `json:"fullName" binding:"required"`
	Role         string `json:"role" binding:"required,oneof=ADMIN EMPLOYEE"`
}

type LoginUserRequest struct {
	EmailAddress string `json:"emailAddress" binding:"required,email"`
	Password     string `json:"password" binding:"required,min=8,max=128"`
}

type LoginUserResponse struct {
	User         models.User `json:"user"`
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
}

type ChangePasswordDto struct {
	CurrentPassword string `json:"currentPassword" binding:"required,min=8,max=128"`
	NewPassword     string `json:"newPassword" binding:"required,min=8,max=128"`
}

type PasswordResetRequest struct {
	EmailAddress string `json:"emailAddress" binding:"required,email"`
}

type PasswordResetDto struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=8,max=128"`
}
