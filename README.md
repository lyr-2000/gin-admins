# Gin Admin Login Middleware

这是一个 Gin 框架的登录中间件组件，提供完整的登录认证功能。

## 功能特性

- 🔐 登录状态检查中间件
- 🎨 内置美观的登录页面
- 🍪 Cookie 登录态管理
- 🚪 登出功能
- 🔧 简单的用户名密码验证

## 安装

```bash
go get github.com/lyr-2000/gin-admins/pkg/logins
```

## 使用方法

### 基本使用

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/lyr-2000/gin-admins/pkg/logins"
)

func main() {
    r := gin.Default()

    r.GET("/login", logins.LoginHandler(nil))
	r.POST("/login", logins.LoginHandler(func(u, p string) bool {
		return u == "test" && p == "testa"
	}))

	// 登出处理
	r.GET("/logout", logins.LogoutHandler())

    // 登出处理
    r.GET("/logout", logins.LogoutHandler())

    // 受保护的路由
    protected := r.Group("/")
    protected.Use(logins.AuthMiddleware())
    // 或者使用自定义配置
    // protected.Use(logins.AuthMiddleware(logins.DefaultAuthOptions().WithLoginPath("/signin")))
    {
        protected.GET("/dashboard", func(c *gin.Context) {
            c.JSON(200, gin.H{"message": "欢迎访问仪表板"})
        })
    }

    r.Run(":8080")
}
```

### 自定义验证逻辑

```go
// 自定义验证函数（替换默认的简单验证）
func customAuth(username, password string) bool {
    // 实现你的验证逻辑
    return username == "your_user" && password == "your_pass"
}
```

### 自定义中间件配置

```go
// 使用自定义配置
protected.Use(logins.AuthMiddleware(
    logins.DefaultAuthOptions().
        WithLoginPath("/signin").
        WithIsAllow(func(c *gin.Context) bool {
            // 允许特定路径无需认证
            return c.Request.URL.Path == "/api/public"
        }),
))
```

## API 说明

### 中间件

- `AuthMiddleware(opts ...*AuthOptions)`: 检查用户登录状态的中间件
  - `opts`: 可选的配置选项，使用 `DefaultAuthOptions()` 获取默认配置
  - `AuthOptions` 结构体字段：
    - `IsAllow func(*gin.Context) bool`: 允许访问的判断函数
    - `LoginPath string`: 登录页面路径，默认为 "/login"

### 处理函数

- `LoginHandler()`: 处理登录页面显示和登录表单提交
- `LogoutHandler()`: 处理用户登出

## 默认登录信息

- 用户名: `admin`
- 密码: `admin123`

## 工作流程

1. 用户访问受保护的页面时，如果没有登录 cookie，会被重定向到 `/login`
2. 用户在登录页面输入凭据，提交到 `/login` (POST)
3. 验证成功后，设置登录 cookie 并重定向到之前的页面
4. 用户可以访问 `/logout` 来清除登录状态

## 安全注意事项

- 默认的用户名密码验证仅用于演示，请在生产环境中使用安全的验证方式
- Cookie 默认设置为 HttpOnly，但建议根据需要调整安全设置
- 建议使用 HTTPS 来保护登录信息传输

## 示例

查看 `pkg/example/main.go` 获取完整的使用示例。




