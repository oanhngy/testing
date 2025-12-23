package Controllers

import (
	"net/http"
	"strconv"
	"wan-api-kol-event/Const"
	"wan-api-kol-event/DTO"
	"wan-api-kol-event/Logic"
	"wan-api-kol-event/ViewModels"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetKolsController(c *gin.Context) {
	var vm ViewModels.KolViewModel
	vm.Guid = uuid.New().String()

	// 1) parse query
	pageIndex, err1 := strconv.Atoi(c.DefaultQuery("pageIndex", "1"))
	pageSize, err2 := strconv.Atoi(c.DefaultQuery("pageSize", "100"))
	if err1 != nil || err2 != nil || pageIndex < 1 || pageSize < 1 {
		vm.Result = Const.UnSuccess
		vm.ErrorMessage = "Invalid pageIndex or pageSize"
		c.JSON(http.StatusBadRequest, vm)
		return
	}
	if pageSize > 200 {
		pageSize = 200
	}

	// optional: allow query useActiveDate=true/false
	useActiveDate := c.DefaultQuery("useActiveDate", "true") != "false"

	// 2) logic
	kols, total, err := Logic.GetKolLogic(pageIndex, pageSize, useActiveDate)
	if err != nil {
		vm.Result = Const.UnSuccess
		vm.ErrorMessage = err.Error()
		vm.PageIndex = pageIndex
		vm.PageSize = pageSize
		vm.TotalCount = 0
		c.JSON(http.StatusInternalServerError, vm)
		return
	}

	// 3) map -> PascalCase DTO
	out := make([]DTO.KolResponseDTO, 0, len(kols))
	for _, k := range kols {
		verification := "Pending"
		if k.VerificationStatus {
			verification = "Verified"
		}
		liveness := "Failed"
		if k.LivenessStatus {
			liveness = "Passed"
		}

		out = append(out, DTO.KolResponseDTO{
			KolID:                k.KolID,
			UserProfileID:        k.UserProfileID,
			Language:             k.Language,
			Education:            k.Education,
			ExpectedSalary:       k.ExpectedSalary,
			ExpectedSalaryEnable: k.ExpectedSalaryEnable,
			ChannelSettingTypeID: k.ChannelSettingTypeID,
			IDFrontURL:           k.IDFrontURL,
			IDBackURL:            k.IDBackURL,
			PortraitURL:          k.PortraitURL,
			RewardID:             k.RewardID,
			PaymentMethodID:      k.PaymentMethodID,
			TestimonialsID:       k.TestimonialsID,
			VerificationStatus:   verification,
			Enabled:              k.Enabled,
			ActiveDate:           k.ActiveDate,
			Active:               k.Active,
			CreatedBy:            k.CreatedBy,
			CreatedDate:          k.CreatedDate,
			ModifiedBy:           k.ModifiedBy,
			ModifiedDate:         k.ModifiedDate,
			IsRemove:             k.IsRemove,
			IsOnBoarding:         k.IsOnBoarding,
			Code:                 k.Code,
			PortraitRightURL:     k.PortraitRightURL,
			PortraitLeftURL:      k.PortraitLeftURL,
			LivenessStatus:       liveness,
		})
	}

	// 4) fill response viewmodel fields
	vm.Result = Const.Success
	vm.ErrorMessage = ""
	vm.PageIndex = pageIndex
	vm.PageSize = pageSize
	vm.TotalCount = total
	vm.KolInformation = out
	c.JSON(http.StatusOK, vm)
}
