package repository

import (
	"bugmanager/internal/model"

	"gorm.io/gorm"
)

// ---------- 评论 ----------

type CommentRepo struct{ DB *gorm.DB }

func (r *CommentRepo) ListByBugID(bugID int64) ([]model.Comment, error) {
	var comments []model.Comment
	err := r.DB.Preload("User").Where("bug_id = ? AND deleted = false", bugID).Order("id ASC").Find(&comments).Error
	return comments, err
}

func (r *CommentRepo) Create(c *model.Comment) error {
	return r.DB.Create(c).Error
}

func (r *CommentRepo) FindByID(id int64) (*model.Comment, error) {
	var c model.Comment
	if err := r.DB.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CommentRepo) Delete(c *model.Comment) error {
	return r.DB.Save(c).Error // 软删除: deleted=true
}

// ---------- 附件 ----------

type AttachmentRepo struct{ DB *gorm.DB }

func (r *AttachmentRepo) Create(a *model.Attachment) error {
	return r.DB.Create(a).Error
}

func (r *AttachmentRepo) ListByBugID(bugID int64) ([]model.Attachment, error) {
	var list []model.Attachment
	err := r.DB.Preload("Uploader").Where("bug_id = ?", bugID).Order("id ASC").Find(&list).Error
	return list, err
}

func (r *AttachmentRepo) FindByID(id int64) (*model.Attachment, error) {
	var a model.Attachment
	if err := r.DB.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AttachmentRepo) Update(a *model.Attachment) error {
	return r.DB.Save(a).Error
}

func (r *AttachmentRepo) Delete(a *model.Attachment) error {
	return r.DB.Delete(a).Error
}

// ---------- 操作历史 ----------

type HistoryRepo struct{ DB *gorm.DB }

func (r *HistoryRepo) Create(h *model.BugHistory) error {
	return r.DB.Create(h).Error
}

func (r *HistoryRepo) ListByBugID(bugID int64) ([]model.BugHistory, error) {
	var list []model.BugHistory
	err := r.DB.Preload("User").Where("bug_id = ?", bugID).Order("id ASC").Find(&list).Error
	return list, err
}

// ---------- 通知 ----------

type NotificationRepo struct{ DB *gorm.DB }

func (r *NotificationRepo) Create(n *model.Notification) error {
	return r.DB.Create(n).Error
}

func (r *NotificationRepo) ListByUser(userID int64, unreadOnly bool, limit int) ([]model.Notification, error) {
	var list []model.Notification
	q := r.DB.Where("user_id = ?", userID)
	if unreadOnly {
		q = q.Where("read = false")
	}
	err := q.Order("id DESC").Limit(limit).Find(&list).Error
	return list, err
}

func (r *NotificationRepo) UnreadCount(userID int64) (int64, error) {
	var n int64
	err := r.DB.Model(&model.Notification{}).Where("user_id = ? AND read = false", userID).Count(&n).Error
	return n, err
}

func (r *NotificationRepo) MarkRead(userID, notificationID int64) error {
	return r.DB.Model(&model.Notification{}).
		Where("user_id = ? AND id = ?", userID, notificationID).
		Update("read", true).Error
}

func (r *NotificationRepo) MarkAllRead(userID int64) error {
	return r.DB.Model(&model.Notification{}).
		Where("user_id = ? AND read = false", userID).
		Update("read", true).Error
}
