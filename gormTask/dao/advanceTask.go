package dao

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func connectDB() *gorm.DB {
	dsn := USER + ":" + PASSWORD + "@tcp(" + HOST + ":" + PORT + ")/" + DATABASE + "?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if nil != err {
		panic("failed to connect database")
		return nil
	}
	return db
}

func closeConnection(db *gorm.DB) {
	sqlDB, _ := db.DB()
	err := sqlDB.Close()
	if err != nil {
		return
	}
}

type User struct {
	Id      uint   `gorm:"column:id"`
	Name    string `gorm:"column:name"`
	PostNum uint   `gorm:"column:post_num"`
	Posts   []Post `gorm:"foreignKey:UserId"`
}

type Post struct {
	Id       uint      `gorm:"column:id"`
	Title    string    `gorm:"column:title"`
	Content  string    `gorm:"column:content"`
	UserId   uint      `gorm:"column:user_id"`
	State    string    `gorm:"column:state"`
	Comments []Comment `gorm:"foreignKey:PostId"`
}

type Comment struct {
	Id      uint   `gorm:"column:id"`
	Content string `gorm:"column:content"`
	PostId  int    `gorm:"column:post_id"`
}

// AfterCreate 为 Post 模型添加一个钩子函数，在文章创建时自动更新用户的文章数量统计字段。
func (post *Post) AfterCreate(db *gorm.DB) (err error) {
	fmt.Println("新文章创建成功后被调用")
	// 将字段名称 post_num 变成 post_num1，钩子函数执行失败，文章却添加成功，说明钩子函数和触发操作不是一个事务的。
	err = db.Model(&User{}).Where("id = ?", post.UserId).Update("post_num", gorm.Expr("post_num + ?", 1)).Error
	return err
}

// BeforeDelete 为 Comment 模型添加一个钩子函数，在评论删除时检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"。
func (comment *Comment) BeforeDelete(db *gorm.DB) (err error) {
	fmt.Println("评论删除前被调用")
	var post Post
	var commentNum int64
	err = db.Model(&Comment{}).Where("post_id = ?", comment.PostId).Count(&commentNum).Error
	if err != nil {
		log.Println(err)
		return err
	}
	if commentNum == 1 {
		err = db.Model(&post).Where("id = ?", comment.PostId).Update("state", "无评论").Error
		if err != nil {
			log.Println(err)
			return err
		}
	}
	return err
}

func GormDemo() {
	db := connectDB()
	defer closeConnection(db)
	err := db.AutoMigrate(&User{}, &Post{}, &Comment{})
	if err != nil {
		log.Println("数据库表初始化失败", err)
		return
	}
	fmt.Println("数据库表初始化成功")

	// 查询某个用户发布的所有文章及其对应的评论信息。
	var result []User
	// 从下面语句可以看出来，Go 不同于 Java 对于方法的设计，Go 更愿意使用引用传递的方式对变量进行赋值。
	db.Preload("Posts.Comments").Find(&result, "id = ?", 1)
	fmt.Println(result)

	// 查询评论数量最多的文章信息。
	var post Post
	db.Joins("LEFT JOIN comments ON posts.id = comments.post_id").
		Select("posts.*, COUNT(comments.id) as comment_count").
		Group("posts.id").
		Order("comment_count DESC").
		First(&post)
	fmt.Println(post)

	// 为 Post 模型添加一个钩子函数，在文章创建时自动更新用户的文章数量统计字段。
	db.Create(&Post{UserId: 1, Title: "New Post", Content: "This is a new post.", State: "无评论"})
	// 评论删除时检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"。
	toDeleteComment := Comment{Id: 10, PostId: 2}
	// 钩子函数这种方式，弊端太大了，钩子函数的执行会用到调用主体中的值，但是，这个值，严重依赖触发钩子函数执行的函数的值。
	// 例如：本例，我用 Id 方式删除 comment ，我只声明 Id 值，其他值都是默认值，但是，钩子函数中却用到了 post_id。
	// 本质上来说，钩子函数就是用 go 语言实现的数据库触发器，业务不够透明，并且还不是一个事务。
	db.Delete(&toDeleteComment)
}
