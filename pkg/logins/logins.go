package logins

import (
	"crypto/md5"
	"embed"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/gin-gonic/gin"
)

//go:embed assets/*
var assetsFS embed.FS

func defaultIsAllow(c *gin.Context) bool {
	return false
}

// AuthOptions 认证中间件配置选项
type AuthOptions struct {
	IsAllow   func(*gin.Context) bool // 允许访问的判断函数
	LoginPath string                  // 登录页面路径
}

// DefaultAuthOptions 返回默认的认证选项
func DefaultAuthOptions() *AuthOptions {
	return &AuthOptions{
		IsAllow:   defaultIsAllow,
		LoginPath: "/login",
	}
}

// WithIsAllow 设置允许访问的判断函数
func (o *AuthOptions) WithIsAllow(isAllow func(*gin.Context) bool) *AuthOptions {
	o.IsAllow = isAllow
	return o
}

// WithLoginPath 设置登录页面路径
func (o *AuthOptions) WithLoginPath(loginPath string) *AuthOptions {
	o.LoginPath = loginPath
	return o
}

// AuthMiddleware 检查用户登录状态的中间件
func AuthMiddleware(opts ...*AuthOptions) gin.HandlerFunc {
	// 获取选项，如果没有提供则使用默认选项
	options := DefaultAuthOptions()
	if len(opts) > 0 && opts[0] != nil {
		options = opts[0]
	}
	return func(c *gin.Context) {
		// 检查是否允许访问
		if options.IsAllow != nil && options.IsAllow(c) {
			c.Next()
			return
		}

		// 检查是否有登录cookie
		token, err := c.Cookie(AuthCookieName(c))
		if err != nil || token == "" {
			// 没有登录，跳转到登录页面
			if c.Request.Method == "GET" && c.Request.URL.Path != options.LoginPath {
				c.Redirect(http.StatusFound, options.LoginPath)
				c.Abort()
				return
			}
		}
		_, ok := sessionVerifyed.Load(token)
		if ok {
			c.Next()
			return
		}

		if token == "" || !verifySignedToken(token, SignedSecret) {
			c.String(http.StatusUnauthorized, "bad request token")
			c.Abort()
			return
		}
		setVerifyed(token)

		// 如果有token，继续处理请求
		c.Next()
	}
}

// LoginPage 登录页面处理
func LoginPage() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 读取嵌入的HTML模板
		htmlBytes, err := assetsFS.ReadFile("assets/login.html")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取模板文件失败"})
			return
		}

		// 读取CSS文件
		cssBytes, err := assetsFS.ReadFile("assets/login.css")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "读取CSS文件失败"})
			return
		}

		// 解析模板
		tmpl, err := template.New("login").Parse(string(htmlBytes))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "模板解析错误"})
			return
		}

		// 获取错误信息（如果有）
		errorMsg := c.Query("error")
		w := *(*string)(unsafe.Pointer(&cssBytes))

		data := map[string]any{
			"CSS": template.CSS(w),
		}
		if errorMsg != "" {
			data["Error"] = template.HTML(errorMsg)
		}

		c.Header("Content-Type", "text/html; charset=utf-8")
		err = tmpl.Execute(c.Writer, data)
		if err != nil {
			log.Printf("login fail %v", err)
		}

	}
}

// LoginHandler 处理登录请求
func LoginHandler(usernameValidator func(string, string) bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "GET" {
			LoginPage()(c)
			return
		}

		// 处理POST登录请求
		username := c.PostForm("username")
		password := c.PostForm("password")

		// 自定义的用户名密码验证
		if usernameValidator(username, password) {
			// 登录成功，生成token并设置cookie
			token := generateSignedToken(username, SignedSecret)

			// 设置cookie，有效期24小时
			c.SetCookie(AuthCookieName(c), token, 86400, "/", "", false, true)

			// 登录成功，跳转到首页或之前的页面
			redirectURL := c.DefaultQuery("redirect", "/")
			c.Redirect(http.StatusFound, redirectURL)
		} else {
			// 登录失败，重新显示登录页面并显示错误信息
			c.Redirect(http.StatusFound, "/login?error=用户名或密码错误")
		}
	}
}

func getHostPart(c *gin.Context) string {
	h := c.Request.Host
	var buf strings.Builder
	if strings.Contains(h,".") {
		parts := strings.Split(h, ".")
		if len(parts) > 0 {
			// return parts[0]
			buf.WriteString(parts[0])
		}
		if len(parts) >=2 {
			buf.WriteString(parts[1])

		}
	}else {
		buf.WriteString("X")
	}
	return buf.String()
}

// LogoutHandler 处理登出请求
func LogoutHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 清除登录cookie
		c.SetCookie(AuthCookieName(c), "", -1, "/", "", false, true)
		// 跳转到登录页面
		c.Redirect(http.StatusFound, "/login")
	}
}

var (
	AuthCookieNamePrefix = "AuthToken"
	SignedSecret   = "xxx"
)

func AuthCookieName(c *gin.Context) string {
	return AuthCookieNamePrefix + getHostPart(c)
}

func init() {
	hostname, err := os.Hostname()
	if err != nil {
		log.Printf("get hostname fail %v", err)
		return
	}

	SignedSecret = SignedSecret + hostname
}

// generateSignedToken 生成带签名的token
func generateSignedToken(username string, secret string) string {
	// 使用用户名和时间戳生成MD5哈希作为token
	data := fmt.Sprintf("%s-%d", username, time.Now().Unix())
	hash := md5.Sum([]byte(data + secret))
	return fmt.Sprintf("%s::%x", data, hash)
}

// verifySignedToken  验证token是否合法
func verifySignedToken(token string, secret string) bool {
	parts := strings.Split(token, "::")
	if len(parts) != 2 {
		return false
	}
	data, hashStr := parts[0], parts[1]
	hash := md5.Sum([]byte(data + secret))
	return fmt.Sprintf("%x", hash) == hashStr
}

var (
	sessionVerifyed sync.Map
	SessionTimeout  = time.Hour * 24 * 7
)

func setVerifyed(token string) {
	sessionVerifyed.Store(token, time.Now().Add(SessionTimeout).Unix())
	lazyExpired()
}

func lazyExpired() {
	sessionVerifyed.Range(func(key, value any) bool {
		if value.(int64) < time.Now().Unix() {
			sessionVerifyed.Delete(key)
		}
		return true
	})
}
