# ReadMe

## 一、说明

后台技术栈：Gin + Gorm

数据库：MySql 8.0.28

## 二、环境

go version go1.24.5 darwin/arm64

## 三、依赖安装

```bash
go get -u github.com/gin-gonic/gin
go get -u gorm.io/gorm
go get -u gorm.io/driver/mysql
go get -u github.com/dgrijalva/jwt-go
go get -u golang.org/x/crypto/bcrypt
go get -u github.com/joho/godotenv
```

## 四、配置文件

blogManagement 文件夹根目录下面的文件 .env 文件是配置文件。

## 五、数据库脚本

项目启动会从 Gorm 框架中初始化数据库表，需要先创建数据库。

```sql
create schema blog_sys default character set utf8mb4;
```

## 六、启动方式

进入 blogManagement 文件夹，运行 main.go 文件

```bash
go run main.go
```

## 七、测试

倒入 blogManagement 根文件夹文件：blog_sys of Gin and Gorm.postman.json 到 postman 可以进行接口测试。