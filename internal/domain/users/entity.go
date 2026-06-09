package users

import "time"

type User struct {
	ID          uint       `gorm:"column:id;primaryKey;autoIncrement"`
	Password    string     `gorm:"column:password;type:varchar(128);not null"`
	LastLogin   *time.Time `gorm:"column:last_login"`
	IsSuperuser bool       `gorm:"column:is_superuser;not null"`
	Username    string     `gorm:"column:username;type:varchar(150);not null;uniqueIndex"`
	LastName    string     `gorm:"column:last_name;type:varchar(150);not null"`
	Email       string     `gorm:"column:email;type:varchar(254);not null"`
	IsStaff     bool       `gorm:"column:is_staff;not null"`
	IsActive    bool       `gorm:"column:is_active;not null"`
	DateJoined  time.Time  `gorm:"column:date_joined;autoCreateTime"`
	FirstName   string     `gorm:"column:first_name;type:varchar(150);not null"`
}

func (User) TableName() string {
	return "auth_user"
}

func (User) TableComment() string {
	return "用户表"
}
