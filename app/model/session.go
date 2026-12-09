package model

import "time"

type Session struct {
	BaseModel
	TokenHash string    `gorm:"type:varchar(64);not null;uniqueIndex"`
	OfficerId string    `gorm:"type:varchar(50);not null"`
	ExpiredAt time.Time `gorm:"type:datetime(0)"`
	DateTime
}

func (Session) TableName() string {
	return "sessions"
}
