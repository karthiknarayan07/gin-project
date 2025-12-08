package domain

import "time"

type Sale struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Product   string  `gorm:"size:255;not null" json:"product"`
	Amount    float64 `gorm:"not null" json:"amount"`
	CreatedBy uint    `gorm:"not null" json:"created_by"`
	User      User    `gorm:"foreignKey:CreatedBy" json:"-"`
}

func (Sale) TableName() string {
	return "sales"
}
