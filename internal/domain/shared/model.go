package shared

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"gorm.io/gorm"
)

type UUIDPrimaryKey struct {
	ID string `gorm:"column:id;type:char(32);primaryKey"`
}

func (m *UUIDPrimaryKey) BeforeCreate(_ *gorm.DB) error {
	if m.ID == "" {
		m.ID = NewUUID()
	}
	return nil
}

type Timestamps struct {
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

type CreatedAtOnly struct {
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func NewUUID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		now := time.Now().UTC().Format("20060102150405.000000000")
		return hex.EncodeToString([]byte(now))[:32]
	}
	return hex.EncodeToString(buf)
}
