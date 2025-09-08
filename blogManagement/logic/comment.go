package logic

import (
	"blogManagement/constants"
	"blogManagement/models"
	"blogManagement/repository"
	"errors"
)

type CommentLogic struct {
	repository *repository.CommentRepository
	postRepo   *repository.PostRepository
}

func NewCommentLogic(repository *repository.CommentRepository, postRepo *repository.PostRepository) *CommentLogic {
	return &CommentLogic{repository: repository, postRepo: postRepo}
}

// CreateComment 已认证的用户可以对文章发表评论。
func (logic *CommentLogic) CreateComment(comment *models.Comment) error {
	if comment.UserID == 0 {
		return errors.New(constants.UserNotLogin.Message)
	}
	if comment.PostID == 0 {
		return errors.New(constants.ParameterError.Message)
	}
	if _, err := logic.postRepo.GetPost(comment.PostID); err != nil {
		return errors.New(constants.PostNotExist.Message)
	}
	return logic.repository.CreateComment(comment)
}

// GetPostComments 获取某篇文章的所有评论列表。
func (logic *CommentLogic) GetPostComments(postId uint) ([]*models.Comment, error) {
	if postId == 0 {
		return nil, errors.New(constants.ParameterError.Message)
	}
	return logic.repository.GetPostComments(postId)
}
