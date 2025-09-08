package main

import (
	"blogManagement/start"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {

	gin.SetMode(gin.ReleaseMode)

	// 初始化数据库，获得数据操作对象
	dao, err := start.InitDB()
	if err != nil {
		log.Println(err)
		return
	}

	// 初始化系统
	start.InitContext(dao)
}
