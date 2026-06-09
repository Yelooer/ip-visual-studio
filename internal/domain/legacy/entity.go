package legacy

import "time"

type AuthGroup struct {
	ID   uint   `gorm:"column:id;primaryKey;autoIncrement"`
	Name string `gorm:"column:name;type:varchar(150);not null;uniqueIndex"`
}

func (AuthGroup) TableName() string {
	return "auth_group"
}

type AuthPermission struct {
	ID            uint   `gorm:"column:id;primaryKey;autoIncrement"`
	ContentTypeID uint   `gorm:"column:content_type_id;not null;uniqueIndex:uniq_auth_permission_content_codename,priority:1"`
	Codename      string `gorm:"column:codename;type:varchar(100);not null;uniqueIndex:uniq_auth_permission_content_codename,priority:2"`
	Name          string `gorm:"column:name;type:varchar(255);not null"`
}

func (AuthPermission) TableName() string {
	return "auth_permission"
}

type AuthGroupPermission struct {
	ID           uint `gorm:"column:id;primaryKey;autoIncrement"`
	GroupID      uint `gorm:"column:group_id;not null;uniqueIndex:uniq_auth_group_permission,priority:1"`
	PermissionID uint `gorm:"column:permission_id;not null;uniqueIndex:uniq_auth_group_permission,priority:2"`
}

func (AuthGroupPermission) TableName() string {
	return "auth_group_permissions"
}

type AuthUserGroup struct {
	ID      uint `gorm:"column:id;primaryKey;autoIncrement"`
	UserID  uint `gorm:"column:user_id;not null;uniqueIndex:uniq_auth_user_group,priority:1"`
	GroupID uint `gorm:"column:group_id;not null;uniqueIndex:uniq_auth_user_group,priority:2"`
}

func (AuthUserGroup) TableName() string {
	return "auth_user_groups"
}

type AuthUserUserPermission struct {
	ID           uint `gorm:"column:id;primaryKey;autoIncrement"`
	UserID       uint `gorm:"column:user_id;not null;uniqueIndex:uniq_auth_user_permission,priority:1"`
	PermissionID uint `gorm:"column:permission_id;not null;uniqueIndex:uniq_auth_user_permission,priority:2"`
}

func (AuthUserUserPermission) TableName() string {
	return "auth_user_user_permissions"
}

type DjangoContentType struct {
	ID       uint   `gorm:"column:id;primaryKey;autoIncrement"`
	AppLabel string `gorm:"column:app_label;type:varchar(100);not null;uniqueIndex:uniq_django_content_type,priority:1"`
	Model    string `gorm:"column:model;type:varchar(100);not null;uniqueIndex:uniq_django_content_type,priority:2"`
}

func (DjangoContentType) TableName() string {
	return "django_content_type"
}

type DjangoMigration struct {
	ID      uint      `gorm:"column:id;primaryKey;autoIncrement"`
	App     string    `gorm:"column:app;type:varchar(255);not null"`
	Name    string    `gorm:"column:name;type:varchar(255);not null"`
	Applied time.Time `gorm:"column:applied;not null"`
}

func (DjangoMigration) TableName() string {
	return "django_migrations"
}

type DjangoAdminLog struct {
	ID            uint      `gorm:"column:id;primaryKey;autoIncrement"`
	ActionTime    time.Time `gorm:"column:action_time;not null"`
	ObjectID      *string   `gorm:"column:object_id;type:text"`
	ObjectRepr    string    `gorm:"column:object_repr;type:varchar(200);not null"`
	ChangeMessage string    `gorm:"column:change_message;type:text;not null"`
	ContentTypeID *uint     `gorm:"column:content_type_id"`
	UserID        uint      `gorm:"column:user_id;not null"`
	ActionFlag    uint16    `gorm:"column:action_flag;not null"`
}

func (DjangoAdminLog) TableName() string {
	return "django_admin_log"
}

type DjangoSession struct {
	SessionKey  string    `gorm:"column:session_key;type:varchar(40);primaryKey"`
	SessionData string    `gorm:"column:session_data;type:text;not null"`
	ExpireDate  time.Time `gorm:"column:expire_date;not null"`
}

func (DjangoSession) TableName() string {
	return "django_session"
}

type CeleryBeatClockedSchedule struct {
	ID          uint      `gorm:"column:id;primaryKey;autoIncrement"`
	ClockedTime time.Time `gorm:"column:clocked_time;not null"`
}

func (CeleryBeatClockedSchedule) TableName() string {
	return "django_celery_beat_clockedschedule"
}

type CeleryBeatCrontabSchedule struct {
	ID          uint   `gorm:"column:id;primaryKey;autoIncrement"`
	Minute      string `gorm:"column:minute;type:varchar(240);not null"`
	Hour        string `gorm:"column:hour;type:varchar(96);not null"`
	DayOfWeek   string `gorm:"column:day_of_week;type:varchar(64);not null"`
	DayOfMonth  string `gorm:"column:day_of_month;type:varchar(124);not null"`
	MonthOfYear string `gorm:"column:month_of_year;type:varchar(64);not null"`
	Timezone    string `gorm:"column:timezone;type:varchar(63);not null"`
}

func (CeleryBeatCrontabSchedule) TableName() string {
	return "django_celery_beat_crontabschedule"
}

type CeleryBeatIntervalSchedule struct {
	ID     uint   `gorm:"column:id;primaryKey;autoIncrement"`
	Every  int    `gorm:"column:every;not null"`
	Period string `gorm:"column:period;type:varchar(24);not null"`
}

func (CeleryBeatIntervalSchedule) TableName() string {
	return "django_celery_beat_intervalschedule"
}

type CeleryBeatSolarSchedule struct {
	ID        uint    `gorm:"column:id;primaryKey;autoIncrement"`
	Latitude  float64 `gorm:"column:latitude;type:decimal(16,8);not null"`
	Longitude float64 `gorm:"column:longitude;type:decimal(16,8);not null"`
	Event     string  `gorm:"column:event;type:varchar(24);not null"`
}

func (CeleryBeatSolarSchedule) TableName() string {
	return "django_celery_beat_solarschedule"
}

type CeleryBeatPeriodicTask struct {
	ID            uint       `gorm:"column:id;primaryKey;autoIncrement"`
	Name          string     `gorm:"column:name;type:varchar(200);not null;uniqueIndex"`
	Task          string     `gorm:"column:task;type:varchar(200);not null"`
	Args          string     `gorm:"column:args;type:text;not null"`
	Kwargs        string     `gorm:"column:kwargs;type:text;not null"`
	Queue         *string    `gorm:"column:queue;type:varchar(200)"`
	Exchange      *string    `gorm:"column:exchange;type:varchar(200)"`
	RoutingKey    *string    `gorm:"column:routing_key;type:varchar(200)"`
	Expires       *time.Time `gorm:"column:expires"`
	Enabled       bool       `gorm:"column:enabled;not null"`
	LastRunAt     *time.Time `gorm:"column:last_run_at"`
	TotalRunCount uint       `gorm:"column:total_run_count;not null"`
	DateChanged   time.Time  `gorm:"column:date_changed;not null"`
	Description   string     `gorm:"column:description;type:text;not null"`
	CrontabID     *uint      `gorm:"column:crontab_id"`
	IntervalID    *uint      `gorm:"column:interval_id"`
	SolarID       *uint      `gorm:"column:solar_id"`
	OneOff        bool       `gorm:"column:one_off;not null"`
	StartTime     *time.Time `gorm:"column:start_time"`
	Priority      *uint      `gorm:"column:priority"`
	Headers       string     `gorm:"column:headers;type:text;not null"`
	ClockedID     *uint      `gorm:"column:clocked_id"`
	ExpireSeconds *uint      `gorm:"column:expire_seconds"`
}

func (CeleryBeatPeriodicTask) TableName() string {
	return "django_celery_beat_periodictask"
}

type CeleryBeatPeriodicTasks struct {
	Ident      uint16    `gorm:"column:ident;primaryKey;autoIncrement:false"`
	LastUpdate time.Time `gorm:"column:last_update;not null"`
}

func (CeleryBeatPeriodicTasks) TableName() string {
	return "django_celery_beat_periodictasks"
}

type OutstandingToken struct {
	ID        uint       `gorm:"column:id;primaryKey;autoIncrement"`
	Token     string     `gorm:"column:token;type:text;not null"`
	CreatedAt *time.Time `gorm:"column:created_at"`
	ExpiresAt time.Time  `gorm:"column:expires_at;not null"`
	UserID    *uint      `gorm:"column:user_id"`
	JTI       string     `gorm:"column:jti;type:varchar(255);not null;uniqueIndex"`
}

func (OutstandingToken) TableName() string {
	return "token_blacklist_outstandingtoken"
}

type BlacklistedToken struct {
	ID            uint      `gorm:"column:id;primaryKey;autoIncrement"`
	BlacklistedAt time.Time `gorm:"column:blacklisted_at;not null"`
	TokenID       uint      `gorm:"column:token_id;not null;uniqueIndex"`
}

func (BlacklistedToken) TableName() string {
	return "token_blacklist_blacklistedtoken"
}

type UserPreference struct {
	ID        uint      `gorm:"column:id;primaryKey;autoIncrement"`
	Key       string    `gorm:"column:key;type:varchar(128);not null;uniqueIndex:uniq_user_preference_key,priority:2"`
	Value     string    `gorm:"column:value;type:varchar(255);not null"`
	CreatedAt time.Time `gorm:"column:created_at;not null"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null"`
	UserID    uint      `gorm:"column:user_id;not null;uniqueIndex:uniq_user_preference_key,priority:1"`
}

func (UserPreference) TableName() string {
	return "user_preferences"
}
