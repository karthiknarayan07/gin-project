package domain

import "time"

type Purchase struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Vendor    string  `gorm:"size:255;not null" json:"vendor"`
	Amount    float64 `gorm:"not null" json:"amount"`
	CreatedBy uint    `gorm:"not null" json:"created_by"`
	User      User    `gorm:"foreignKey:CreatedBy" json:"-"`
}

func (Purchase) TableName() string {
	return "purchases"
}
