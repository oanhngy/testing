package ViewModels

import "wan-api-kol-event/DTO"

type KolViewModel struct {
	Result         string               `json:"result"`
	ErrorMessage   string               `json:"errorMessage"`
	PageIndex      int                  `json:"pageIndex"`
	PageSize       int                  `json:"pageSize"`
	TotalCount     int64                `json:"totalCount"`
	KolInformation []DTO.KolResponseDTO `json:"KolInformation"`
	Guid           string               `json:"guid,omitempty"`
}
