package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/invon/inventory/dtos"
	"github.com/invon/inventory/helpers"
	"github.com/invon/inventory/infra"
	"github.com/invon/inventory/repository"
	"github.com/invon/inventory/service"
)

type UserHandler struct {
	userService *service.UserService
}

func RegisterUserHandler() *UserHandler {
	repo := repository.RegisterUserRepo(infra.DB)
	return &UserHandler{userService: service.RegisterUserService(repo)}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var request dtos.CreateUserDto
	if err := c.ShouldBindJSON(&request); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	status, err := h.userService.CreateUser(&request)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "User created successfully", nil)
}

func (h *UserHandler) LoginUser(c *gin.Context) {
	var request dtos.LoginUserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	response, status, err := h.userService.LoginUser(request)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "User logged in successfully", response)
}

func (h *UserHandler) WhoAmI(c *gin.Context) {
	email, _ := c.Get("email")
	user, err := h.userService.WhoAmI(email.(string))
	if err != nil {
		helpers.Error(c, http.StatusNotFound, err.Error())
		return
	}
	helpers.Success(c, http.StatusOK, "success", user)
}

func (h *UserHandler) RefreshToken(c *gin.Context) {
	email, _ := c.Get("email")
	response, status, err := h.userService.RefreshToken(email.(string))
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Token refreshed successfully", response)
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	var request dtos.ChangePasswordDto
	if err := c.ShouldBindJSON(&request); err != nil {
		helpers.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}
	userIDValue, _ := c.Get("userId")
	userID, _ := userIDValue.(float64)
	status, err := h.userService.ChangePassword(uint(userID), request)
	if err != nil {
		helpers.Error(c, status, err.Error())
		return
	}
	helpers.Success(c, status, "Password changed successfully", nil)
}

func (h *UserHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	users, total, err := h.userService.ListUsers(page, limit)
	if err != nil {
		helpers.Error(c, http.StatusInternalServerError, "Failed to list users")
		return
	}
	helpers.Success(c, http.StatusOK, "success", gin.H{"items": users, "total": total, "page": page, "limit": limit})
}
