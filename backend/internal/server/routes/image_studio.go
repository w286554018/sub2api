package routes

import (
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func RegisterImageStudioRoutes(studio *gin.RouterGroup, h *handler.Handlers, auth middleware.APIKeyAuthMiddleware, keys *service.APIKeyService, settings *service.SettingService, ops *service.OpsService, cfg *config.Config) {
	studio.Use(middleware.RequestBodyLimit(cfg.Gateway.MaxBodySize), middleware.ClientRequestID(), handler.OpsErrorLoggerMiddleware(ops), h.OpenAIGateway.StudioImages, handler.InboundEndpointMiddleware(), gin.HandlerFunc(auth))
	studio.Use(middleware.ExcelBPSImageAdmission(), middleware.GroupModelAllowlist(), middleware.RejectConflictingRequestFields(), middleware.APIKeyModelPolicy())
	studio.Use(middleware.GroupCodexCLIOnly(settings), middleware.GroupBlockSubagents(), middleware.GroupAntiDistillation(keys.CheckGroupAntiDistillation), middleware.GroupStreamOnly(), middleware.APIKeyLongContextPolicy(h.Gateway.CheckAPIKeyLongContext))
	studio.POST("/generations", h.OpenAIGateway.ForwardStudioImages)
	studio.POST("/edits", h.OpenAIGateway.ForwardStudioImages)
}
