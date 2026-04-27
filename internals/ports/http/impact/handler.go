package impact

import (
	"fmt"
	"github.com/Pr3c10us/impact/internals/services/impact"
	commands2 "github.com/Pr3c10us/impact/internals/services/impact/commands"
	"github.com/Pr3c10us/impact/packages/appError"
	"github.com/Pr3c10us/impact/packages/configs"
	"github.com/Pr3c10us/impact/packages/response"
	"github.com/Pr3c10us/impact/packages/validator"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"mime/multipart"
	"path/filepath"
	"strings"
)

type Handler struct {
	services             impact.Services
	environmentVariables *configs.EnvironmentVariables
}

func NewImpactHandler(service impact.Services, environmentVariables *configs.EnvironmentVariables) Handler {
	return Handler{
		services:             service,
		environmentVariables: environmentVariables,
	}
}

func (handler *Handler) AddImpact(context *gin.Context) {
	var req struct {
		Video *multipart.FileHeader `form:"video"    binding:"required"`
	}
	if err := context.ShouldBind(&req); err != nil {
		_ = context.Error(validator.ValidateRequest(err))
		return
	}

	if err := validateUploadedFile(req.Video); err != nil {
		_ = context.Error(err)
		return
	}

	rootPath := configs.GetRootPath()
	dest := filepath.Join(rootPath, "uploads", generateFileName(req.Video.Filename))

	if err := context.SaveUploadedFile(req.Video, dest); err != nil {
		_ = context.Error(err)
		return
	}

	filePath, err := handler.services.Commands.AddImpact.Handle(commands2.Parameter{
		File: dest,
	})
	if err != nil {
		fmt.Println(err)
		_ = context.Error(err)
		return
	}

	response.NewSuccessResponse("added to queue", gin.H{"filepath": filePath}, nil).Send(context)
}

var allowedExtensions = map[string]struct{}{
	".mp4": {},
	".mkv": {},
}

const maxFileSize = 5000 << 20

func allowedExtensionsList() string {
	exts := make([]string, 0, len(allowedExtensions))
	for k := range allowedExtensions {
		exts = append(exts, k)
	}
	return strings.Join(exts, ", ")
}

func validateUploadedFile(file *multipart.FileHeader) error {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if _, ok := allowedExtensions[ext]; !ok {
		return appError.BadRequest(fmt.Errorf(
			"unsupported file type '%s'; allowed: %s",
			ext, allowedExtensionsList(),
		))
	}
	if file.Size > maxFileSize {
		return appError.BadRequest(fmt.Errorf(
			"file size %d bytes exceeds the %d byte limit",
			file.Size, maxFileSize,
		))
	}
	return nil
}

func generateFileName(original string) string {
	ext := filepath.Ext(original)
	if ext == "" {
		ext = ".bin"
	}
	return uuid.NewString() + ext
}
