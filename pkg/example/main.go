package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lyr-2000/gin-admins/pkg/logins"
)

func main() {
	r := gin.Default()

	// 登录页面和登录处理（不需要中间件保护）
	r.GET("/login", logins.LoginHandler(nil))
	r.POST("/login", logins.LoginHandler(func(u, p string) bool {
		return u == "test" && p == "testa"
	}))

	// 登出处理
	r.GET("/logout", logins.LogoutHandler())

	// 使用登录中间件保护的路由组
	protected := r.Group("/")
	protected.Use(logins.AuthMiddleware())
	{
		// 受保护的首页
		protected.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "欢迎访问受保护的首页",
				"status":  "已登录",
			})
		})

		// 其他受保护的API
		protected.GET("/api/users", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "用户列表",
				"users":   []string{"user1", "user2", "user3"},
			})
		})

		protected.GET("/api/dashboard", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "仪表板数据",
				"data": gin.H{
					"total_users":     100,
					"active_sessions": 25,
				},
			})
		})
	}

	// 启动服务器
	r.Run(":8080")
}
