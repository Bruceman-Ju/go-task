package controller

import (
	"blogManagement/constants"
	"blogManagement/logic"
	"blogManagement/models"
	"blogManagement/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type PostController struct {
	logic *logic.PostLogic
}

func NewPostController(logic *logic.PostLogic) *PostController {
	return &PostController{
		logic: logic,
	}
}

type CreatePostRequest struct {
	Content string `json:"content" binding:"required"`
	Title   string `json:"title" binding:"required"`
}

func (pc *PostController) CreatePost(c *gin.Context) {
	var request CreatePostRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	post := &models.Post{
		UserID:  utils.GetUserIDFromContext(c),
		Title:   request.Title,
		Content: request.Content,
	}

	if err := pc.logic.CreatePostByUser(post); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessWithData(c, post)
}

func (pc *PostController) GetPosts(c *gin.Context) {
	if posts, err := pc.logic.GetPosts(); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	} else {
		utils.SuccessWithData(c, posts)
	}
}

func (pc *PostController) GetPost(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, constants.ParameterError.Code, constants.ParameterError.Message)
	}
	if posts, err := pc.logic.GetPost(uint(id)); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	} else {
		utils.SuccessWithData(c, posts)
	}
}

type UpdatePostRequest struct {
	Id      uint   `json:"id"`
	Content string `json:"content" binding:"required"`
	Title   string `json:"title" binding:"required"`
}

func (pc *PostController) UpdatePost(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, constants.ParameterError.Code, constants.ParameterError.Message)
	}
	var request UpdatePostRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	target := models.Post{
		Model:   gorm.Model{ID: uint(id)},
		Title:   request.Title,
		Content: request.Content,
		UserID:  utils.GetUserIDFromContext(c),
	}

	if err := pc.logic.UpdatePost(&target); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	} else {
		utils.SuccessWithData(c, nil)
	}
}

func (pc *PostController) DeletePost(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, constants.ParameterError.Code, constants.ParameterError.Message)
	}

	if err := pc.logic.DeletePost(utils.GetUserIDFromContext(c), uint(id)); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	} else {
		utils.SuccessWithData(c, nil)
	}
}
