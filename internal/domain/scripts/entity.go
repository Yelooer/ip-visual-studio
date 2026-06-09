package scripts

import "videoBackend/internal/domain/shared"

type Screenplay struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	Title       string `gorm:"column:title;type:varchar(255);not null"`
	Description string `gorm:"column:description;type:text;not null"`
	Status      string `gorm:"column:status;type:varchar(20);not null;default:'draft'"`
	UserID      uint   `gorm:"column:user_id;not null;index:idx_screenplays_user_created"`
}

func (Screenplay) TableName() string {
	return "screenplays"
}

type ScreenplayEpisode struct {
	shared.UUIDPrimaryKey
	shared.Timestamps
	ScreenplayID  string `gorm:"column:screenplay_id;type:char(32);not null;uniqueIndex:uniq_screenplay_episode_number,priority:1;index:idx_screenplay_episode_sort,priority:1"`
	EpisodeNumber int    `gorm:"column:episode_number;not null;uniqueIndex:uniq_screenplay_episode_number,priority:2;index:idx_screenplay_episode_sort,priority:3"`
	EpisodeTitle  string `gorm:"column:episode_title;type:varchar(255);not null"`
	Content       string `gorm:"column:content;type:text;not null"`
	SortOrder     int    `gorm:"column:sort_order;not null;default:0;index:idx_screenplay_episode_sort,priority:2"`
}

func (ScreenplayEpisode) TableName() string {
	return "screenplay_episodes"
}
