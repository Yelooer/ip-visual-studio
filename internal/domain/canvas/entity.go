package canvas

import (
	"encoding/json"
	"videoBackend/internal/domain/shared"
)

type Canvas struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	UserID     uint            `gorm:"column:user_id;not null;index:idx_canvases_user_updated"`
	Name       string          `gorm:"column:name;type:varchar(255);not null"`
	CanvasData json.RawMessage `gorm:"column:canvas_data;type:json"`
	Thumbnail  string          `gorm:"column:thumbnail;type:text;not null"`
}

func (Canvas) TableName() string {
	return "linknow_canvases"
}
