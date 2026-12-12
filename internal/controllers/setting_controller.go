package controllers

import (
	"errors"

	"inventory-api/internal/models"
	"inventory-api/internal/services"
	"inventory-api/pkg/response"

	"github.com/gin-gonic/gin"
)

type SettingController struct {
	service services.SettingService
}

func NewSettingController(service services.SettingService) *SettingController {
	return &SettingController{service: service}
}

type UpdateSettingRequest struct {
	CompanyName string `json:"company_name" binding:"required,max=150"`
	Address     string `json:"address" binding:"max=255"`
	Phone       string `json:"phone" binding:"max=50"`
	Email       string `json:"email" binding:"omitempty,email,max=100"`
	TaxID       string `json:"tax_id" binding:"max=50"`
	Currency    string `json:"currency" binding:"max=10"`
}

// Get godoc
// @Summary  Get the company settings (seller details shown on invoices)
// @Tags     Settings
// @Produce  json
// @Security BearerAuth
// @Success  200  {object}  map[string]interface{}
// @Router   /settings [get]
func (ctrl *SettingController) Get(c *gin.Context) {
	setting, err := ctrl.service.Get()
	if err != nil {
		response.InternalError(c, "Failed to load settings")
		return
	}
	response.Success(c, "Settings", setting)
}

// Update godoc
// @Summary  Update the company settings
// @Tags     Settings
// @Accept   json
// @Produce  json
// @Security BearerAuth
// @Param    body  body      UpdateSettingRequest  true  "Company settings"
// @Success  200   {object}  map[string]interface{}
// @Router   /settings [put]
func (ctrl *SettingController) Update(c *gin.Context) {
	var req UpdateSettingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Validation failed", response.ValidationErrors(err))
		return
	}

	updated, err := ctrl.service.Update(&models.Setting{
		CompanyName: req.CompanyName,
		Address:     req.Address,
		Phone:       req.Phone,
		Email:       req.Email,
		TaxID:       req.TaxID,
		Currency:    req.Currency,
	})
	if err != nil {
		if errors.Is(err, services.ErrCompanyNameRequired) {
			response.BadRequest(c, err.Error(), nil)
			return
		}
		response.InternalError(c, "Failed to save settings")
		return
	}
	response.Success(c, "Settings saved", updated)
}
