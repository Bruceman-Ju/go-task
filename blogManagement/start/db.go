package start

import (
	"blogManagement/models"
	"blogManagement/utils"
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// InitDB 初始化数据库连接
func InitDB() (dao *gorm.DB, error error) {

	cfg := utils.LoadConfig()

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	dao, error = gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if error != nil {
		log.Fatalln("数据库连接失败", error)
		return nil, error
	}

	// 初始化表结构
	error = dao.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{})
	if error != nil {
		log.Println("数据库表初始化失败", error)
		return nil, error
	}

	log.Println("数据库连接成功，表初始化成功")
	return dao, nil
}
