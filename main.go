package main

import "fmt"

// 演示 Go 语言的结构体和方法

// 定义结构体（类似其他语言中的类）
type Person struct {
	Name string
	Age  int
}

// 定义结构体的方法（值接收者）
func (p Person) SayHello() {
	fmt.Printf("你好，我叫 %s，今年 %d 岁\n", p.Name, p.Age)
}

// 定义结构体的方法（指针接收者）
func (p *Person) SetAge(age int) {
	p.Age = age
}

// 嵌套结构体
type Address struct {
	City    string
	Country string
}

type Employee struct {
	Person  // 嵌入 Person（类似继承）
	Address       // 嵌入 Address
	Company string
}

// 定义构造函数（Go 没有构造函数，通常用函数返回结构体指针）
func NewPerson(name string, age int) *Person {
	return &Person{Name: name, Age: age}
}

// 匿名字段
type User struct {
	string // 匿名字段
	int    // 匿名字段
}

func main() {
	// 创建结构体实例
	// 方式1：使用字面量
	p1 := Person{Name: "张三", Age: 25}
	fmt.Printf("p1: %+v\n", p1)

	// 方式2：指定部分字段
	p2 := Person{Name: "李四"}
	fmt.Printf("p2: %+v\n", p2)

	// 方式3：使用 new（返回指针）
	p3 := new(Person)
	p3.Name = "王五"
	p3.Age = 30
	fmt.Printf("p3: %+v\n", p3)

	// 方式4：使用构造函数
	p4 := NewPerson("赵六", 28)
	fmt.Printf("p4: %+v\n", p4)

	// 调用方法
	p1.SayHello()
	p1.SetAge(26) // 指针接收者方法
	p1.SayHello()

	// 使用指针调用方法
	p1Pointer := &p1
	p1Pointer.SetAge(27)
	p1Pointer.SayHello()

	// 嵌套结构体
	e := Employee{
		Person: Person{Name: "孙七", Age: 35},
		Address: Address{City: "北京", Country: "中国"},
		Company: "Google",
	}
	// 访问嵌入字段（可以直接访问）
	fmt.Printf("员工姓名: %s, 公司: %s, 城市: %s\n", e.Name, e.Company, e.City)
	e.Person.SayHello()

	// 匿名字段
	u := User{string: "hello", int: 123}
	// 访问匿名字段
	fmt.Printf("string字段: %s, int字段: %d\n", u.string, u.int)

	// 结构体比较（相同类型可以比较）
	p5 := Person{Name: "测试", Age: 20}
	p6 := Person{Name: "测试", Age: 20}
	if p5 == p6 {
		fmt.Println("p5 和 p6 相等")
	}
}
