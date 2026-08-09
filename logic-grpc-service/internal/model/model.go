package model

import "time"

type User struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"uniqueIndex;size:64;not null" json:"username"`
	Password  string    `gorm:"size:255;not null" json:"-"`
	Role      string    `gorm:"size:16;not null" json:"role"` // "hr" / "candidate"
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CandidateProfile struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     int64     `gorm:"uniqueIndex;not null" json:"user_id"`
	Name       string    `gorm:"size:64" json:"name"`
	Phone      string    `gorm:"size:20" json:"phone"`
	Education  string    `gorm:"size:32" json:"education"`    // 最高学历
	School     string    `gorm:"size:128" json:"school"`      // 毕业院校
	Experience string    `gorm:"type:text" json:"experience"` // 工作/项目经历
	Skills     string    `gorm:"size:255" json:"skills"`      // 核心技能标签
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Position struct {
	ID           int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	HrID         int64     `gorm:"index;not null" json:"hr_id"`
	Title        string    `gorm:"size:128;not null" json:"title"`
	Description  string    `gorm:"type:text" json:"description"`
	Requirements string    `gorm:"type:text" json:"requirements"`
	Status       string    `gorm:"size:16;default:open" json:"status"` // "open" / "closed"
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Resume struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"index;not null" json:"user_id"`
	FileName  string    `gorm:"size:255;not null" json:"file_name"`
	FileURL   string    `gorm:"size:512" json:"file_url"`
	FileSize  int64     `json:"file_size"`
	FileType  string    `gorm:"size:16" json:"file_type"` // pdf / doc / docx
	CreatedAt time.Time `json:"created_at"`
}

type Application struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	PositionID int64     `gorm:"index;not null" json:"position_id"`
	UserID     int64     `gorm:"index;not null" json:"user_id"`
	ResumeID   int64     `json:"resume_id"`
	Status     string    `gorm:"size:16;default:pending" json:"status"` // "pending" / "reviewed"
	CreatedAt  time.Time `json:"created_at"`
}

type ChatHistory struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	HrID      int64     `gorm:"index;not null" json:"hr_id"`
	Question  string    `gorm:"type:text;not null" json:"question"`
	Answer    string    `gorm:"type:text;not null" json:"answer"`
	CreatedAt time.Time `json:"created_at"`
}
