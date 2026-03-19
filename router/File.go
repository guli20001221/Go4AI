package router

import (
	"GopherAI/controller/file"

	"github.com/gin-gonic/gin"
)

func FileRouter(r *gin.RouterGroup) {
	r.GET("/list", file.ListKnowledgeBaseFiles)
	r.POST("/delete", file.DeleteKnowledgeBaseFile)
	r.POST("/upload", file.UploadRagFile)
}
