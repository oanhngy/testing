package Initializers

import (
	"fmt"
	"math/rand"
	"time"
	"wan-api-kol-event/Models"
)

func SeedKolsIfEmpty() error {
	var count int64
	if err := DB.Model(&Models.Kol{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	now := time.Now().UTC()
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	kols := make([]Models.Kol, 0, 30)
	for i := 1; i <= 30; i++ {
		// tạo 1 số record không available để test filter
		active := i%5 != 0
		enabled := i%7 != 0
		isRemove := i%11 == 0

		activeDate := now.Add(time.Duration(-i) * time.Hour)
		if i%9 == 0 {
			activeDate = now.Add(24 * time.Hour)
		}

		lang := "en"
		if i%2 == 0 {
			lang = "vn"
		}

		kols = append(kols, Models.Kol{
			KolID:                int64(100 + i),
			UserProfileID:        int64(2000 + i),
			Language:             lang,
			Education:            "Bachelor's",
			ExpectedSalary:       int64(40000 + r.Intn(40000)),
			ExpectedSalaryEnable: i%3 != 0,
			ChannelSettingTypeID: int64(1 + (i % 3)),
			IDFrontURL:           fmt.Sprintf("https://example.com/id-front-%d.jpg", i),
			IDBackURL:            fmt.Sprintf("https://example.com/id-back-%d.jpg", i),
			PortraitURL:          fmt.Sprintf("https://example.com/portrait-%d.jpg", i),
			RewardID:             int64(300 + i),
			PaymentMethodID:      int64(400 + i),
			TestimonialsID:       int64(500 + i),

			VerificationStatus: i%2 == 0, // true/false

			Enabled:      enabled,
			ActiveDate:   activeDate,
			Active:       active,
			CreatedBy:    "seed",
			CreatedDate:  now.Add(-48 * time.Hour),
			ModifiedBy:   "seed",
			ModifiedDate: now.Add(-24 * time.Hour),
			IsRemove:     isRemove,
			IsOnBoarding: i%2 == 0,
			Code:         fmt.Sprintf("KOL2024%03d", i),

			PortraitRightURL: fmt.Sprintf("https://example.com/portrait-right-%d.jpg", i),
			PortraitLeftURL:  fmt.Sprintf("https://example.com/portrait-left-%d.jpg", i),

			LivenessStatus: i%2 == 0, // true/false
		})
	}

	return DB.Create(&kols).Error
}
