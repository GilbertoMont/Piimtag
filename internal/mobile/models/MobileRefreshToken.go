package mobilemodels

import "time"

type MobileRefreshToken struct {
	ID         uint64    `gorm:"column:ID;primaryKey;autoIncrement"`
	Email      string    `gorm:"column:Email;type:varchar(255);not null;index"`
	TokenHash  string    `gorm:"column:TokenHash;type:varchar(255);not null"`
	DeviceName string    `gorm:"column:DeviceName;type:varchar(120)"`
	Platform   string    `gorm:"column:Platform;type:varchar(20);not null;default:flutter"`
	IsRevoked  bool      `gorm:"column:IsRevoked;not null;default:false"`
	ExpiresAt  time.Time `gorm:"column:ExpiresAt;not null;index"`
	CreatedAt  time.Time `gorm:"column:CreatedAt"`
	UpdatedAt  time.Time `gorm:"column:UpdatedAt"`
}

func (MobileRefreshToken) TableName() string {
	return "MobileRefreshTokens"
}
