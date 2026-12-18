package api

import (
	"strings"

	"io"

	"bugmanager/internal/service"

	"github.com/gin-gonic/gin"
)

// ---------- Bug ----------

type BugHandler struct {
	svc *service.BugService
}

func (h *BugHandler) List(c *gin.Context) {
	q := service.ListQuery{
		ProjectID:  queryInt64(c, "project_id"),
		Status:     c.Query("status"),
		Severity:   c.Query("severity"),
		Priority:   c.Query("priority"),
		BugType:    c.Query("bug_type"),
		Assignee:   queryInt64(c, "assignee_id"),
		Creator:    queryInt64(c, "creator_id"),
		Keyword:    c.Query("keyword"),
		Unresolved: c.Query("unresolved") == "true",
		Sort:       c.Query("sort"),
		Order:      c.Query("order"),
		Page:       queryInt(c, "page", 1),
		PageSize:   queryInt(c, "page_size", 20),
	}
	bugs, total, pageSize, err := h.svc.List(operator(c), q)
	if err != nil {
		Fail(c, err)
		return
	}
	OKPage(c, bugs, total, q.Page, pageSize)
}

func (h *BugHandler) Create(c *gin.Context) {
	var req service.CreateBugInput
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, ErrBadRequest)
		return
	}
	bug, err := h.svc.Create(operator(c), req)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, bug)
}

func (h *BugHandler) Get(c *gin.Context) {
	bug, err := h.svc.Get(operator(c), paramInt64(c, "id"))
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, bug)
}

func (h *BugHandler) Update(c *gin.Context) {
	var req service.UpdateBugInput
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, ErrBadRequest)
		return
	}
	bug, err := h.svc.Update(operator(c), paramInt64(c, "id"), req)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, bug)
}

func (h *BugHandler) Delete(c *gin.Context) {
	if err := h.svc.Delete(operator(c), paramInt64(c, "id")); err != nil {
		Fail(c, err)
		return
	}
	OK(c, nil)
}

func (h *BugHandler) ListHistory(c *gin.Context) {
	list, err := h.svc.ListHistory(operator(c), paramInt64(c, "id"))
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, list)
}

func (h *BugHandler) Dashboard(c *gin.Context) {
	d, err := h.svc.Dashboard(operator(c))
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, d)
}

// ---------- 协作:评论 / 附件 / 通知 ----------

type CollabHandler struct {
	svc *service.CollabService
}

func (h *CollabHandler) ListComments(c *gin.Context) {
	list, err := h.svc.ListComments(operator(c), paramInt64(c, "id"))
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, list)
}

type createCommentReq struct {
	Content string `json:"content" binding:"required"`
}

func (h *CollabHandler) CreateComment(c *gin.Context) {
	var req createCommentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		Fail(c, ErrBadRequest)
		return
	}
	comment, err := h.svc.CreateComment(operator(c), paramInt64(c, "id"), req.Content)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, comment)
}

// Upload 附件上传
func (h *CollabHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		Fail(c, NewError(1410, 400, "请选择要上传的文件"))
		return
	}
	src, err := file.Open()
	if err != nil {
		Fail(c, ErrInternal)
		return
	}
	defer src.Close()

	buf, err := io.ReadAll(src)
	if err != nil {
		Fail(c, ErrInternal)
		return
	}

	in := service.UploadInput{
		BugID:    queryInt64(c, "bug_id"),
		FileName: file.Filename,
		FileSize: file.Size,
		Content:  buf,
	}
	a, err := h.svc.Upload(operator(c), in)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, a)
}

// Download 附件下载 / 图片预览
func (h *CollabHandler) Download(c *gin.Context) {
	a, content, err := h.svc.Download(operator(c), paramInt64(c, "id"))
	if err != nil {
		Fail(c, err)
		return
	}
	safeName := strings.ReplaceAll(a.FileName, "\"", "_")
	safeName = strings.ReplaceAll(safeName, "\r", "_")
	safeName = strings.ReplaceAll(safeName, "\n", "_")
	c.Header("Content-Disposition", "inline; filename=\""+safeName+"\"")
	c.Data(200, a.ContentType, content)
}

func (h *CollabHandler) ListAttachments(c *gin.Context) {
	list, err := h.svc.ListAttachments(operator(c), paramInt64(c, "id"))
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, list)
}

func (h *CollabHandler) DeleteAttachment(c *gin.Context) {
	if err := h.svc.DeleteAttachment(operator(c), paramInt64(c, "id")); err != nil {
		Fail(c, err)
		return
	}
	OK(c, nil)
}

// ---------- 通知 ----------

func (h *CollabHandler) ListNotifications(c *gin.Context) {
	unreadOnly := c.Query("unread_only") == "true"
	list, unread, err := h.svc.ListNotifications(operator(c).UserID, unreadOnly)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"items": list, "unread_count": unread})
}

func (h *CollabHandler) UnreadCount(c *gin.Context) {
	n, err := h.svc.UnreadCount(operator(c).UserID)
	if err != nil {
		Fail(c, err)
		return
	}
	OK(c, gin.H{"unread_count": n})
}

func (h *CollabHandler) MarkRead(c *gin.Context) {
	if err := h.svc.MarkRead(operator(c).UserID, paramInt64(c, "id")); err != nil {
		Fail(c, err)
		return
	}
	OK(c, nil)
}

func (h *CollabHandler) MarkAllRead(c *gin.Context) {
	if err := h.svc.MarkAllRead(operator(c).UserID); err != nil {
		Fail(c, err)
		return
	}
	OK(c, nil)
}
