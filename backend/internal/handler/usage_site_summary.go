package handler

import (
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

func (h *UsageHandler) SiteSummary(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok || subject.UserID <= 0 {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	role, _ := middleware.GetUserRoleFromContext(c)
	admin := service.IsAdminRole(role)
	ctx := c.Request.Context()
	switch c.Query("view") {
	case "images":
		days, err := h.usageService.SiteImageDays(ctx, subject.UserID, admin, time.Now())
		if err != nil {
			response.ErrorFrom(c, err)
			return
		}
		response.Success(c, days)
		return
	case "":
	default:
		response.BadRequest(c, "Invalid usage view")
		return
	}
	group, grouped := c.GetQuery("group")
	switch group {
	case "", "auto":
		group = "auto"
		if admin {
			group = "vip"
		}
	case "all", "vip", "default":
		if !admin {
			response.Forbidden(c, "Only administrators can select a group")
			return
		}
	default:
		response.BadRequest(c, "Invalid usage group")
		return
	}
	start, startErr := time.ParseInLocation(time.DateOnly, c.Query("start"), service.SiteUsageLocation)
	end, endErr := time.ParseInLocation(time.DateOnly, c.Query("end"), service.SiteUsageLocation)
	if startErr != nil || endErr != nil || start.Year() < 1 || end.Before(start) || !end.Before(start.AddDate(0, 0, 366)) {
		response.BadRequest(c, "Invalid usage dates: expected 1 to 366 days")
		return
	}
	report, err := h.usageService.SiteUsageSummary(ctx, subject.UserID, admin, group, start, end.AddDate(0, 0, 1))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if !grouped {
		response.Success(c, report.Rows)
		return
	}
	response.Success(c, report)
}
