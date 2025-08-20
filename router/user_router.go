// router/user_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/api/user_api"
	"server/middleware"
	"server/models"
)

func UserRouter(r *gin.RouterGroup) {
	app := api.APP.UserApi
	r.POST("user/send_email", middleware.CaptchaMiddleware, app.SendEmailView)
	r.POST("user/register_email", middleware.EmailVerifyMiddleware, app.RegisterEmailView)
	r.POST("user/qq", app.QQLoginView)
	r.POST("user/login", middleware.CaptchaMiddleware, middleware.BindJsonMiddleware[user_api.PwdLoginRequest], app.PwdLogin)
	r.GET("user", middleware.AuthMiddleware, middleware.BindQueryMiddleware[user_api.UserListRequest], app.UserListView)
	r.DELETE("user", middleware.AdminMiddleware, middleware.BindJsonMiddleware[models.RemoveRequest], app.UserRemoveView)
	r.GET("user/detail", middleware.AuthMiddleware, app.UserDetailView)
	r.GET("user/login_list", middleware.AuthMiddleware, app.UserLoginListView)
	r.GET("user/base/info", app.UserBaseInfoView)
	r.PUT("user/pwd", middleware.AuthMiddleware, app.UpdatePasswordView)
	r.PUT("user/reset_pwd", middleware.EmailVerifyMiddleware, app.ResetEmailView)
	r.PUT("user/bind/email", middleware.EmailVerifyMiddleware, middleware.AuthMiddleware, app.BindEmailView)
	r.PUT("user/user/info", middleware.AuthMiddleware, app.UserInfoUpdateView)
	r.PUT("user/admin", middleware.AdminMiddleware, app.AdminUserInfoUpdateView)
	r.DELETE("user/logout", middleware.AdminMiddleware, app.LogoutView)
	r.POST("user/article/top", middleware.AdminMiddleware, middleware.BindJsonMiddleware[user_api.UserArticleTopRequest], app.UserArticleTopView)
}
