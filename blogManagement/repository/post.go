package repository

import (
	"blogManagement/models"
	"time"

	"gorm.io/gorm"
)

type PostRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) CreatePost(post *models.Post) error {
	return r.db.Create(post).Error
}

func (r *PostRepository) GetAllPosts() ([]*models.Post, error) {
	var posts []*models.Post
	err := r.db.Find(&posts).Error
	return posts, err
}

func (r *PostRepository) GetPost(id uint) (*models.Post, error) {
	var post models.Post
	err := r.db.Model(&post).First(&post, id).Error
	return &post, err
}

func (r *PostRepository) GetPostByUser(id uint, userId uint) (*models.Post, error) {
	var post models.Post
	err := r.db.Model(&post).Where("id = ? and user_id = ?", id, userId).Find(&post).Error
	return &post, err
}

func (r *PostRepository) UpdatePost(post *models.Post) error {
	post.UpdatedAt = time.Now()
	return r.db.Save(post).Error
}

func (r *PostRepository) DeletePost(id uint) error {
	return r.db.Delete(&models.Post{}, id).Error
}
