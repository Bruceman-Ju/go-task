package logic

import (
	"blogManagement/constants"
	"blogManagement/models"
	"blogManagement/repository"
	"errors"
)

type PostLogic struct {
	repository *repository.PostRepository
}

func NewPostLogic(repository *repository.PostRepository) *PostLogic {
	return &PostLogic{repository: repository}
}

// CreatePostByUser 只有已认证的用户才能创建文章，创建文章时需要提供文章的标题和内容。
func (logic *PostLogic) CreatePostByUser(post *models.Post) error {
	if post.UserID == 0 {
		return errors.New(constants.UserNotLogin.Message)
	}
	err := logic.repository.CreatePost(post)
	if err != nil {
		return err
	}
	return nil
}

// GetPosts 支持获取所有文章列表
func (logic *PostLogic) GetPosts() ([]*models.Post, error) {
	return logic.repository.GetAllPosts()
}

// GetPost 单个文章的详细信息。
func (logic *PostLogic) GetPost(id uint) (*models.Post, error) {
	return logic.repository.GetPost(id)
}

func (logic *PostLogic) UpdatePost(post *models.Post) error {

	if post.UserID == 0 {
		return errors.New(constants.UserNotLogin.Message)
	}
	if postDB, _ := logic.repository.GetPostByUser(post.ID, post.UserID); postDB.ID == 0 {
		return errors.New(constants.UserCantUpdatePost.Message)
	}

	if postDB, _ := logic.repository.GetPost(post.ID); postDB == nil {
		return errors.New(constants.PostNotExist.Message)
	} else {
		postDB.Content = post.Content
		postDB.Title = post.Title
		err := logic.repository.UpdatePost(postDB)
		if err != nil {
			return err
		}
	}
	return nil
}

func (logic *PostLogic) DeletePost(UserId uint, id uint) error {

	if _, err := logic.repository.GetPost(id); err != nil {
		return errors.New(constants.PostNotExist.Message)
	}

	if _, err := logic.repository.GetPostByUser(id, UserId); err != nil {
		return errors.New(constants.UserCantDeletePost.Message)
	}

	err := logic.repository.DeletePost(id)
	if err != nil {
		return err
	}
	return nil
}
