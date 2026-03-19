package file

import (
	"GopherAI/common/code"
	"GopherAI/controller"
	filesvc "GopherAI/service/file"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UploadFileResponse struct {
	FilePath string `json:"file_path,omitempty"`
	controller.Response
}

type ListKnowledgeBaseFilesResponse struct {
	Files []filesvc.KnowledgeBaseFile `json:"files,omitempty"`
	controller.Response
}

type DeleteKnowledgeBaseFileRequest struct {
	FileName string `json:"fileName" binding:"required"`
}

func UploadRagFile(c *gin.Context) {
	res := new(UploadFileResponse)
	uploadedFile, err := c.FormFile("file")
	if err != nil {
		log.Println("FormFile fail", err)
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}

	username := c.GetString("userName")
	if username == "" {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidToken))
		return
	}

	filePath, err := filesvc.UploadRagFile(username, uploadedFile)
	if err != nil {
		log.Println("UploadRagFile fail", err)
		c.JSON(http.StatusOK, res.CodeOf(code.CodeServerBusy))
		return
	}

	res.Success()
	res.FilePath = filePath
	c.JSON(http.StatusOK, res)
}

func ListKnowledgeBaseFiles(c *gin.Context) {
	res := new(ListKnowledgeBaseFilesResponse)

	username := c.GetString("userName")
	if username == "" {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidToken))
		return
	}

	files, err := filesvc.ListKnowledgeBaseFiles(username)
	if err != nil {
		log.Println("ListKnowledgeBaseFiles fail", err)
		c.JSON(http.StatusOK, res.CodeOf(code.CodeServerBusy))
		return
	}

	res.Success()
	res.Files = files
	c.JSON(http.StatusOK, res)
}

func DeleteKnowledgeBaseFile(c *gin.Context) {
	req := new(DeleteKnowledgeBaseFileRequest)
	res := new(controller.Response)

	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}

	username := c.GetString("userName")
	if username == "" {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidToken))
		return
	}

	if err := filesvc.DeleteKnowledgeBaseFile(username, req.FileName); err != nil {
		log.Println("DeleteKnowledgeBaseFile fail", err)
		c.JSON(http.StatusOK, res.CodeOf(code.CodeServerBusy))
		return
	}

	res.Success()
	c.JSON(http.StatusOK, res)
}
