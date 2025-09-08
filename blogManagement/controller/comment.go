package controller

import (
	"blogManagement/constants"
	"blogManagement/logic"
	"blogManagement/models"
	"blogManagement/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CommentController struct {
	logic *logic.CommentLogic
}

func NewCommentController(logic *logic.CommentLogic) *CommentController {
	return &CommentController{
		logic: logic,
	}
}

type CreateCommentRequest struct {
	Content string `json:"content" binding:"required"`
	PostID  uint   `json:"post_id" binding:"required"`
}

func (cc *CommentController) CreateComment(c *gin.Context) {
	var request CreateCommentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	target := models.Comment{
		Content: request.Content,
		PostID:  request.PostID,
		UserID:  utils.GetUserIDFromContext(c),
	}
	if err := cc.logic.CreateComment(&target); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.SuccessWithData(c, target)
}

func (cc *CommentController) GetPostComments(c *gin.Context) {
	postId, _ := strconv.Atoi(c.Param("id"))
	comments, err := cc.logic.GetPostComments(uint(postId))
	if err != nil {
		utils.ErrorResponse(c, constants.DbERROR.Code, constants.DbERROR.Message)
		return
	}
	utils.SuccessWithData(c, comments)
}
