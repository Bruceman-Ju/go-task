package task

import "fmt"

// 题目 1

type Shape interface {
	Perimeter()
	Area()
}

type Rectangle struct {
}

func (rectangle *Rectangle) Perimeter() {
	fmt.Println("rectangle Perimeter calculation...")
}

func (rectangle *Rectangle) Area() {
	fmt.Println("rectangle area calculation...")
}

type Circle struct {
}

func (circle *Circle) Perimeter() {
	fmt.Println("circle rectangle calculation...")
}

func (circle *Circle) Area() {
	fmt.Println("circle area calculation...")
}

func Implement() {
	// 定义一个 Shape 接口，包含 Area() 和 Perimeter() 两个方法。然后创建 Rectangle 和 Circle 结构体，实现 Shape 接口。
	// 在主函数中，创建这两个结构体的实例，并调用它们的 Area() 和 Perimeter() 方法。
	var rectangle = new(Rectangle)
	rectangle.Perimeter()
	rectangle.Area()

	circle := new(Circle)
	circle.Perimeter()
	circle.Area()

	// 使用组合的方式创建一个 Person 结构体，包含 Name 和 Age 字段，再创建一个 Employee 结构体，
	// 组合 Person 结构体并添加 EmployeeID 字段。为 Employee 结构体实现一个 PrintInfo() 方法，输出员工的信息。
	employee := Employee{EmployeeId: "1011", Person: Person{Age: 18, Name: "Jay"}}
	employee.PrintInfo()
}

// 题目2

type Person struct {
	Name string
	Age  uint
}

type Employee struct {
	Person     Person
	EmployeeId string
}

func (employee *Employee) PrintInfo() {
	fmt.Println("Name:", employee.Person.Name, "Age:", employee.Person.Age, "EmployeeId:", employee.EmployeeId)
}
