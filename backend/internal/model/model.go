package model

import (
	"time"
)

// BaseModel 所有表公共字段
type BaseModel struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ---------- 用户 ----------

type User struct {
	BaseModel
	Username string `gorm:"size:64;uniqueIndex;not null" json:"username"`
	Password string `gorm:"size:128;not null" json:"-"`
	Nickname string `gorm:"size:64" json:"nickname"`
	Email    string `gorm:"size:128" json:"email"`
	Role     string `gorm:"size:16;default:user;not null" json:"role"`     // admin | user
	Status   string `gorm:"size:16;default:active;not null" json:"status"` // active | disabled
}

func (User) TableName() string { return "users" }

// ---------- 项目 ----------

type Project struct {
	BaseModel
	Name        string `gorm:"size:128;not null" json:"name"`
	Key         string `gorm:"size:16;uniqueIndex;not null" json:"key"`
	Description string `gorm:"size:512" json:"description"`
	Status      string `gorm:"size:16;default:active;not null" json:"status"` // active | archived
	CreatedBy   int64  `json:"created_by"`
	Creator     *User  `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
}

func (Project) TableName() string { return "projects" }

// ---------- 项目成员 ----------

type ProjectMember struct {
	BaseModel
	ProjectID int64 `gorm:"uniqueIndex:idx_pm_project_user;not null" json:"project_id"`
	UserID    int64 `gorm:"uniqueIndex:idx_pm_project_user;not null" json:"user_id"`
	User      *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (ProjectMember) TableName() string { return "project_members" }

// ---------- Bug ----------

type Bug struct {
	BaseModel
	ProjectID   int64      `gorm:"index;not null" json:"project_id"`
	BugNo       string     `gorm:"size:32;uniqueIndex;not null" json:"bug_no"`
	Title       string     `gorm:"size:256;not null" json:"title"`
	Description string     `gorm:"type:text" json:"description"`
	Status      string     `gorm:"size:16;index;default:OPEN;not null" json:"status"`
	Severity    string     `gorm:"size:16;not null" json:"severity"`
	Priority    string     `gorm:"size:8;default:P2;not null" json:"priority"`
	BugType     string     `gorm:"size:32" json:"bug_type"`
	Version     string     `gorm:"size:64" json:"version"`
	CreatorID   int64      `gorm:"index;not null" json:"creator_id"`
	AssigneeID  *int64     `gorm:"index" json:"assignee_id"`
	ResolverID  *int64     `json:"resolver_id"`
	ResolvedAt  *time.Time `json:"resolved_at"`
	ClosedAt    *time.Time `json:"closed_at"`

	Project  *Project `gorm:"foreignKey:ProjectID" json:"project,omitempty"`
	Creator  *User    `gorm:"foreignKey:CreatorID" json:"creator,omitempty"`
	Assignee *User    `gorm:"foreignKey:AssigneeID" json:"assignee,omitempty"`
	Resolver *User    `gorm:"foreignKey:ResolverID" json:"resolver,omitempty"`
}

func (Bug) TableName() string { return "bugs" }

// ---------- 评论 ----------

type Comment struct {
	BaseModel
	BugID   int64  `gorm:"index;not null" json:"bug_id"`
	UserID  int64  `gorm:"not null" json:"user_id"`
	Content string `gorm:"type:text;not null" json:"content"`
	Deleted bool   `gorm:"default:false" json:"deleted"`
	User    *User  `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (Comment) TableName() string { return "comments" }

// ---------- 附件 ----------

type Attachment struct {
	BaseModel
	BugID       int64  `gorm:"index" json:"bug_id"`
	CommentID   int64  `gorm:"index" json:"comment_id"`
	FileName    string `gorm:"size:256;not null" json:"file_name"`
	FilePath    string `gorm:"size:512;not null" json:"file_path"`
	FileSize    int64  `json:"file_size"`
	ContentType string `gorm:"size:128" json:"content_type"`
	UploadedBy  int64  `json:"uploaded_by"`
	Uploader    *User  `gorm:"foreignKey:UploadedBy" json:"uploader,omitempty"`
}

func (Attachment) TableName() string { return "attachments" }

// ---------- 操作历史 ----------

type BugHistory struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	BugID     int64     `gorm:"index;not null" json:"bug_id"`
	UserID    int64     `json:"user_id"`
	Action    string    `gorm:"size:32" json:"action"` // create/update/comment/attachment/status...
	Field     string    `gorm:"size:32" json:"field"`
	OldValue  string    `gorm:"size:512" json:"old_value"`
	NewValue  string    `gorm:"size:512" json:"new_value"`
	CreatedAt time.Time `json:"created_at"`
	User      *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (BugHistory) TableName() string { return "bug_histories" }

// ---------- API 密钥(AK/SK) ----------

type ApiKey struct {
	BaseModel
	UserID     int64      `gorm:"index;not null" json:"user_id"`
	AccessKey  string     `gorm:"size:32;uniqueIndex;not null" json:"access_key"`
	SecretKey  string     `gorm:"size:128;not null" json:"-"` // 仅创建时一次性返回
	Name       string     `gorm:"size:64" json:"name"`
	Status     string     `gorm:"size:16;default:active;not null" json:"status"` // active | disabled
	LastUsedAt *time.Time `json:"last_used_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (ApiKey) TableName() string { return "api_keys" }

// ---------- 通知 ----------

type Notification struct {
	BaseModel
	UserID   int64  `gorm:"index;not null" json:"user_id"`
	BugID    int64  `gorm:"index" json:"bug_id"`
	BugNo    string `gorm:"size:32" json:"bug_no"`
	BugTitle string `gorm:"size:256" json:"bug_title"`
	Content  string `gorm:"size:512" json:"content"`
	Read     bool   `gorm:"default:false;index" json:"read"`
}

func (Notification) TableName() string { return "notifications" }
