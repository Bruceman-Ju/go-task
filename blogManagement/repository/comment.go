package repository

import (
	"blogManagement/models"
	"time"

	"gorm.io/gorm"
)

type CommentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

func (r *CommentRepository) CreateComment(comment *models.Comment) error {
	comment.CreatedAt = time.Now()
	comment.UpdatedAt = time.Now()
	return r.db.Create(comment).Error
}

func (r *CommentRepository) GetPostComments(postID uint) ([]*models.Comment, error) {
	var comments []*models.Comment
	err := r.db.Where("post_id = ?", postID).Find(&comments).Error
	return comments, err
}

func (r *CommentRepository) GetCommentByID(commentID uint) (*models.Comment, error) {
	var comment models.Comment
	err := r.db.First(&comment, commentID).Error
	return &comment, err
}

func (r *CommentRepository) UpdateComment(comment *models.Comment) error {
	return r.db.Save(comment).Error
}

func (r *CommentRepository) DeleteComment(commentID uint) error {
	return r.db.Delete(&models.Comment{}, commentID).Error
}
