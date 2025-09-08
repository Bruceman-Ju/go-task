package dao

import (
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

type Employee struct {
	Id         int     `start:"id"`
	Name       string  `start:"name"`
	Department string  `start:"department"`
	Salary     float64 `start:"salary"`
}

func SqlxDemo() {
	// 题目1
	queryByDepartment("技术部")
	queryByTopSalary()

	// 题目2
	queryBooksByPrice()
}
func connect() *sqlx.DB {
	dsn := USER + ":" + PASSWORD + "@tcp(" + HOST + ":" + PORT + ")/" + DATABASE + "?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
		return nil
	}
	return db
}

func closeDB(db *sqlx.DB) {
	err := db.Close()
	if err != nil {
		log.Println("数据库关闭失败")
		return
	}
}

// 使用Sqlx查询 employees 表中所有部门为 "技术部" 的员工信息，并将结果映射到一个自定义的 Employee 结构体切片中。
func queryByDepartment(name string) {
	var employeeArray []Employee

	db := connect()
	defer closeDB(db)
	err := db.Select(&employeeArray, "select id, name, department, salary from employees where department = ?", name)
	if err != nil {
		log.Println(err)
		return
	}
	fmt.Println(employeeArray)
}

func queryByTopSalary() {
	var employee Employee
	db := connect()
	defer closeDB(db)
	err := db.Get(&employee, "select id, name, department, salary from employees order by salary desc limit 1")
	if err != nil {
		log.Println(err)
		return
	}
	fmt.Println(employee)
}

type Book struct {
	Id     int     `start:"id"`
	Title  string  `start:"title"`
	Author string  `start:"author"`
	Price  float64 `start:"price"`
}

func queryBooksByPrice() {
	var books []Book
	db := connect()
	defer closeDB(db)
	err := db.Select(&books, "select * from books where price > ?", 50)
	if err != nil {
		log.Println(err)
		return
	}
	fmt.Println(books)
}
