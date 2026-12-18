package service

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/invon/inventory/constants"
	"github.com/invon/inventory/dtos"
	"github.com/invon/inventory/helpers"
	"github.com/invon/inventory/infra"
	"github.com/invon/inventory/models"
	"github.com/invon/inventory/repository"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	repo *repository.UserRepo
}

func RegisterUserService(repo *repository.UserRepo) *UserService {
	return &UserService{repo: repo}
}

func (svc *UserService) CreateUser(data *dtos.CreateUserDto) (int, error) {
	email := strings.ToLower(data.EmailAddress)
	if _, err := svc.repo.GetUserByEmail(email); err == nil {
		return http.StatusConflict, errors.New("User with that email already exists")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(data.Password), bcrypt.DefaultCost)
	if err != nil {
		return http.StatusInternalServerError, errors.New(constants.DefaultErrorMsg)
	}
	roleName := data.Role
	var role models.Role
	if err := infra.DB.Where("name = ?", roleName).First(&role).Error; err != nil {
		return http.StatusBadRequest, errors.New("Invalid role")
	}
	user := models.User{FullName: data.FullName, EmailAddress: email, Password: string(hash), Active: true}
	if err := svc.repo.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		return tx.Create(&models.UserRole{UserID: user.ID, RoleID: role.ID}).Error
	}); err != nil {
		return http.StatusInternalServerError, errors.New(constants.FailedToCreateUser)
	}
	return http.StatusCreated, nil
}

func (svc *UserService) LoginUser(data dtos.LoginUserRequest) (*dtos.LoginUserResponse, int, error) {
	email := strings.ToLower(data.EmailAddress)
	user, err := svc.repo.GetUserByEmail(email)
	if err != nil || !user.Active {
		return nil, http.StatusUnauthorized, errors.New(constants.InvalidCredentials)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(data.Password)); err != nil {
		return nil, http.StatusUnauthorized, errors.New(constants.InvalidCredentials)
	}
	roleName := "EMPLOYEE"
	if len(user.Roles) > 0 {
		roleName = user.Roles[0].Name
	}
	accessTTL := time.Now().Add(time.Duration(infra.Configurations.AccessTokenTTLMinutes) * time.Minute)
	refreshTTL := time.Now().Add(time.Duration(infra.Configurations.RefreshTokenTTLHours) * time.Hour)
	accessToken, err := helpers.GenerateJWT(user.ID, roleName, user.EmailAddress, accessTTL, false)
	if err != nil {
		return nil, http.StatusInternalServerError, errors.New(constants.DefaultErrorMsg)
	}
	refreshToken, err := helpers.GenerateJWT(user.ID, roleName, user.EmailAddress, refreshTTL, true)
	if err != nil {
		return nil, http.StatusInternalServerError, errors.New(constants.DefaultErrorMsg)
	}
	rawRefresh, err := helpers.RandomToken()
	if err != nil {
		return nil, http.StatusInternalServerError, errors.New(constants.DefaultErrorMsg)
	}
	stored := models.RefreshToken{UserID: user.ID, TokenHash: helpers.TokenHash(rawRefresh), ExpiresAt: refreshTTL}
	if err := svc.repo.SaveRefreshToken(stored); err != nil {
		return nil, http.StatusInternalServerError, errors.New(constants.DefaultErrorMsg)
	}
	_ = svc.repo.UpdateLastLoginAt(user.ID)
	return &dtos.LoginUserResponse{User: user, AccessToken: accessToken, RefreshToken: refreshToken}, http.StatusOK, nil
}

func (svc *UserService) WhoAmI(email string) (*models.User, error) {
	user, err := svc.repo.GetUserByEmail(email)
	if err != nil {
		return nil, errors.New(constants.NotFoundError)
	}
	return &user, nil
}

func (svc *UserService) RefreshToken(email string) (*dtos.LoginUserResponse, int, error) {
	user, err := svc.repo.GetUserByEmail(email)
	if err != nil || !user.Active {
		return nil, http.StatusUnauthorized, errors.New(constants.UnauthorizedError)
	}
	roleName := "EMPLOYEE"
	if len(user.Roles) > 0 {
		roleName = user.Roles[0].Name
	}
	accessTTL := time.Now().Add(time.Duration(infra.Configurations.AccessTokenTTLMinutes) * time.Minute)
	refreshTTL := time.Now().Add(time.Duration(infra.Configurations.RefreshTokenTTLHours) * time.Hour)
	accessToken, _ := helpers.GenerateJWT(user.ID, roleName, user.EmailAddress, accessTTL, false)
	refreshToken, _ := helpers.GenerateJWT(user.ID, roleName, user.EmailAddress, refreshTTL, true)
	return &dtos.LoginUserResponse{User: user, AccessToken: accessToken, RefreshToken: refreshToken}, http.StatusOK, nil
}

func (svc *UserService) ChangePassword(userID uint, data dtos.ChangePasswordDto) (int, error) {
	user, err := svc.repo.GetUserByID(userID)
	if err != nil {
		return http.StatusNotFound, errors.New(constants.NotFoundError)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(data.CurrentPassword)); err != nil {
		return http.StatusBadRequest, errors.New("Current password is incorrect")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(data.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return http.StatusInternalServerError, errors.New(constants.DefaultErrorMsg)
	}
	if err := svc.repo.UpdateUser(user.ID, map[string]interface{}{"password": string(hash)}); err != nil {
		return http.StatusInternalServerError, errors.New(constants.DefaultErrorMsg)
	}
	return http.StatusOK, nil
}

func (svc *UserService) ListUsers(page, limit int) ([]models.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return svc.repo.ListUsers(page, limit)
}
