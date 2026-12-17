package handler

import (
	"net/http"

	"inventory-campakamulya/backend/internal/service"
	"inventory-campakamulya/backend/pkg/response"
)

type DashboardHandler struct {
	dashboardService *service.DashboardService
}

func NewDashboardHandler(dashboardService *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardService: dashboardService}
}

func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.dashboardService.GetSummary(r.Context())
	if err != nil {
		handleError(w, err)
		return
	}
	response.Success(w, "Ringkasan dashboard berhasil diambil.", summary)
}
