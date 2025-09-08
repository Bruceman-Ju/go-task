package controller

import (
	"blogManagement/constants"
	"blogManagement/logic"
	"blogManagement/models"
	"blogManagement/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	logic *logic.UserLogic
}

func NewUserController(logic *logic.UserLogic) *UserController {
	return &UserController{logic: logic}
}

func (uc *UserController) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	user := models.User{
		Email:    req.Email,
		Password: req.Password,
		Username: req.Username,
	}

	err := uc.logic.Register(&user)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	// todo 先放在 web context 中。
	c.Set("user_id", user.ID)
	utils.SuccessResponse(c, http.StatusOK, constants.Success.Message, nil)
}

func (uc *UserController) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	token, err := uc.logic.Login(&models.User{Username: req.Username, Password: req.Password})
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessWithData(c, LoginResponse{Token: token})
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Email    string `json:"email" binding:"required,email"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
}
