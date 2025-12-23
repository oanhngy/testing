package Logic

import (
	"time"
	"wan-api-kol-event/Initializers"
	"wan-api-kol-event/Models"
)

func GetKolLogic(pageIndex, pageSize int, useActiveDate bool) ([]Models.Kol, int64, error) {
	if pageIndex < 1 {
		pageIndex = 1
	}
	if pageSize < 1 {
		pageSize = 100
	}
	if pageSize > 200 {
		pageSize = 200
	}
	offset := (pageIndex - 1) * pageSize
	now := time.Now().UTC()

	q := Initializers.DB.Model(&Models.Kol{}).
		Where("\"Active\" = ?", true).
		Where("\"Enabled\" = ?", true).
		Where("\"IsRemove\" = ?", false)

	if useActiveDate {
		q = q.Where("\"ActiveDate\" <= ?", now)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var kols []Models.Kol
	if err := q.Order("\"KolID\" asc").Limit(pageSize).Offset(offset).Find(&kols).Error; err != nil {
		return nil, 0, err
	}

	return kols, total, nil
}
