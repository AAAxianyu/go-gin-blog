package router

import (
	"gin-test/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	user *handler.UserHandler,
	article *handler.ArticleHandler,
	comment *handler.CommentHandler,
	admin *handler.AdminHandler,
) *gin.Engine {
	r := gin.Default()

	u := r.Group("/user")
	{
		u.POST("/register", user.Register)
		u.POST("/login", user.Login)
		// u.GET("/info", user.Info)
		// u.PUT("/update", user.Update)
	}

	a := r.Group("/article")
	{
		a.POST("/create", article.Create)
		a.GET("/posts/:id", article.GetByID)
		// a.PUT("/posts/:id", article.Update)
		// a.DELETE("/posts/:id", article.Delete)

		cg := a.Group("/posts/:id/comments")
		{
			cg.POST("/create", comment.Create)
			cg.GET("/list", comment.ListByArticle)
			// cg.DELETE("/:comment_id", comment.Delete)
		}
	}

	ad := r.Group("/admin")
	{
		ad.POST("/login", admin.Login)
		// ad.GET("/dashboard", admin.Dashboard)
	}

	return r
}
