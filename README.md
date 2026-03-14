# Go 结构体和方法 Demo

## 简介

演示 Go 语言中的结构体定义、方法绑定和嵌套结构体。

## 基本原理

Go 没有类，使用结构体和方法代替。方法可以绑定到值或指针上。

## 启动和使用

### 环境要求
- Go 1.21+

### 安装和运行

```bash
cd go-structs-demo
go run main.go
```

## 教程

### 定义结构体

```go
type Person struct {
    Name string
    Age  int
}
```

### 定义方法

```go
// 值接收者
func (p Person) SayHello() {
    fmt.Printf("你好，我叫 %s\n", p.Name)
}

// 指针接收者
func (p *Person) SetAge(age int) {
    p.Age = age
}
```

### 嵌套结构体

```go
type Employee struct {
    Person  // 嵌入
    Company string
}
```

### 要点

1. 结构体是值类型
2. 指针接收者可以修改原对象
3. 嵌入可以实现类似继承的效果
4. Go 没有构造函数，通常用函数返回指针
