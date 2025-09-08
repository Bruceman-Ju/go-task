package logic

import (
	"blogManagement/constants"
	"blogManagement/models"
	"blogManagement/repository"
	"blogManagement/utils"
	"errors"
	"log"

	"golang.org/x/crypto/bcrypt"
)

type UserLogic struct {
	repository *repository.UserRepository
}

func NewUserLogic(repository *repository.UserRepository) *UserLogic {
	return &UserLogic{repository: repository}
}

func (logic *UserLogic) Register(user *models.User) error {

	// 检查用户名是否已存在
	if _, err := logic.repository.GetUserByUsername(user.Username); err == nil {
		log.Println(constants.UserNameExisted.Message)
		return errors.New(constants.UserNameExisted.Message)
	}

	// 检查邮箱是否已存在
	if _, err := logic.repository.GetUserByEmail(user.Email); err == nil {
		log.Println(constants.EmailExisted.Message)
		return errors.New(constants.EmailExisted.Message)
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Println(constants.BcryptError.Message)
		return errors.New(constants.BcryptError.Message)
	}

	user.Password = string(hashedPassword)
	err = logic.repository.CreateUser(user)
	if err != nil {
		log.Println(constants.DbERROR.Message)
		return errors.New(constants.DbERROR.Message)
	}
	return nil
}

func (logic *UserLogic) Login(user *models.User) (token string, err error) {

	// 查找用户
	var userDB *models.User
	if userDB, err = logic.repository.GetUserByUsername(user.Username); userDB == nil {
		err = errors.New(constants.UserNotFound.Message)
		return
	}

	// 验证密码
	err = bcrypt.CompareHashAndPassword([]byte(userDB.Password), []byte(user.Password))
	if err != nil {
		log.Println(constants.BcryptError.Message)
		return "", errors.New(constants.BcryptError.Message)
	}

	cfg := utils.LoadConfig()
	// 生成 JWT token
	token, err = utils.GenerateToken(*userDB, cfg.JWTSecret)
	if err != nil {
		log.Println(constants.TokenError.Message)
		return "", errors.New(constants.TokenError.Message)
	}
	return token, nil
}
