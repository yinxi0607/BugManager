package service

import (
	"testing"

	"bugmanager/internal/config"
	"bugmanager/internal/errs"
	"bugmanager/internal/model"
	"bugmanager/internal/repository"
	"strconv"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// setupTestDB 内存数据库 + 全部仓库/服务
func setupTestDB(t *testing.T) (*BugService, *CollabService, *UserService, *ProjectService) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("打开内存数据库失败: %v", err)
	}
	if err := db.AutoMigrate(
		&model.User{}, &model.Project{}, &model.ProjectMember{}, &model.Bug{},
		&model.Comment{}, &model.Attachment{}, &model.BugHistory{}, &model.Notification{},
	); err != nil {
		t.Fatalf("迁移失败: %v", err)
	}

	cfg := &config.Config{
		JWTSecret:      "test-secret",
		TokenExpiryHrs: 1,
		UploadPath:     t.TempDir(),
		MaxUploadSize:  1024 * 1024,
	}

	userRepo := &repository.UserRepo{DB: db}
	projectRepo := &repository.ProjectRepo{DB: db}
	bugRepo := &repository.BugRepo{DB: db}
	commentRepo := &repository.CommentRepo{DB: db}
	attachRepo := &repository.AttachmentRepo{DB: db}
	histRepo := &repository.HistoryRepo{DB: db}
	notifRepo := &repository.NotificationRepo{DB: db}

	bugSvc := NewBugService(bugRepo, projectRepo, userRepo, histRepo, notifRepo, attachRepo, cfg.UploadPath)
	collabSvc := NewCollabService(cfg, bugRepo, commentRepo, attachRepo, histRepo, notifRepo)
	userSvc := NewUserService(cfg, userRepo)
	projectSvc := NewProjectService(projectRepo, userRepo)
	return bugSvc, collabSvc, userSvc, projectSvc
}

var admin = &OperatorInfo{UserID: 99999, Username: "admin", Role: "admin"}

func seedUser(t *testing.T, userSvc *UserService, username, role string) *model.User {
	t.Helper()
	u, err := userSvc.AdminCreateUser(CreateUserInput{
		Username: username, Password: "123456", Nickname: username, Role: role,
	})
	if err != nil {
		t.Fatalf("创建用户失败: %v", err)
	}
	return u
}

// 测试:创建项目 → 创建 Bug → 编号生成
func TestCreateBugAndNumbering(t *testing.T) {
	bugSvc, _, userSvc, projectSvc := setupTestDB(t)
	p, err := projectSvc.Create(admin, CreateProjectInput{Name: "运维平台", Key: "ops"})
	if err != nil {
		t.Fatalf("创建项目失败: %v", err)
	}
	u := seedUser(t, userSvc, "zhangsan", "user")
	if err := projectSvc.AddMember(admin, p.ID, u.ID); err != nil {
		t.Fatal(err)
	}

	op := &OperatorInfo{UserID: u.ID, Username: u.Username, Role: "user"}
	assignee := u.ID
	b1, err := bugSvc.Create(op, CreateBugInput{ProjectID: p.ID, Title: "Bug one", Severity: "CRITICAL", AssigneeID: &assignee})
	if err != nil {
		t.Fatalf("创建 Bug 失败: %v", err)
	}
	if b1.BugNo != "OPS-1" {
		t.Errorf("期望编号 OPS-1,实际 %s", b1.BugNo)
	}
	b2, err := bugSvc.Create(op, CreateBugInput{ProjectID: p.ID, Title: "Bug two", Severity: "MINOR"})
	if err != nil {
		t.Fatalf("创建第二个 Bug 失败: %v", err)
	}
	if b2.BugNo != "OPS-2" {
		t.Errorf("期望编号 OPS-2,实际 %s", b2.BugNo)
	}
}

// 测试:状态流转与时间戳
func TestStatusTransition(t *testing.T) {
	bugSvc, _, userSvc, projectSvc := setupTestDB(t)
	p, _ := projectSvc.Create(admin, CreateProjectInput{Name: "P", Key: "pj"})
	u := seedUser(t, userSvc, "dev1", "user")
	_ = projectSvc.AddMember(admin, p.ID, u.ID)

	op := &OperatorInfo{UserID: u.ID, Username: u.Username, Role: "user"}
	bug, err := bugSvc.Create(op, CreateBugInput{ProjectID: p.ID, Title: "t", Severity: "MAJOR"})
	if err != nil {
		t.Fatal(err)
	}

	// IN_PROGRESS
	st := "IN_PROGRESS"
	bug, err = bugSvc.Update(op, bug.ID, UpdateBugInput{Status: &st})
	if err != nil {
		t.Fatal(err)
	}
	if bug.Status != "IN_PROGRESS" {
		t.Errorf("状态应为 IN_PROGRESS,实际 %s", bug.Status)
	}

	// RESOLVED 应设置 Resolver
	st = "RESOLVED"
	bug, err = bugSvc.Update(op, bug.ID, UpdateBugInput{Status: &st})
	if err != nil {
		t.Fatal(err)
	}
	if bug.ResolverID == nil || *bug.ResolverID != u.ID {
		t.Error("RESOLVED 后应记录解决人")
	}
	if bug.ResolvedAt == nil {
		t.Error("RESOLVED 后应记录解决时间")
	}

	// CLOSED
	st = "CLOSED"
	bug, err = bugSvc.Update(op, bug.ID, UpdateBugInput{Status: &st})
	if err != nil {
		t.Fatal(err)
	}
	if bug.ClosedAt == nil {
		t.Error("CLOSED 后应记录关闭时间")
	}

	// REOPENED 应清空 ClosedAt
	st = "REOPENED"
	bug, err = bugSvc.Update(op, bug.ID, UpdateBugInput{Status: &st})
	if err != nil {
		t.Fatal(err)
	}
	if bug.ClosedAt != nil {
		t.Error("REOPENED 后应清空关闭时间")
	}
}

// 测试:非法参数
func TestInvalidBugInput(t *testing.T) {
	bugSvc, _, _, projectSvc := setupTestDB(t)
	p, _ := projectSvc.Create(admin, CreateProjectInput{Name: "P", Key: "pj"})

	_, err := bugSvc.Create(admin, CreateBugInput{ProjectID: p.ID, Title: "", Severity: "MAJOR"})
	if err == nil {
		t.Error("空标题应报错")
	}
	_, err = bugSvc.Create(admin, CreateBugInput{ProjectID: p.ID, Title: "t", Severity: "INVALID"})
	if err == nil {
		t.Error("非法严重程度应报错")
	}
	_, err = bugSvc.Create(admin, CreateBugInput{ProjectID: 9999, Title: "t", Severity: "MAJOR"})
	if err == errs.ErrNotFound {
		// ok
	} else if err != nil {
		t.Errorf("不存在的项目应返回 NotFound,实际 %v", err)
	}
}

// 测试:权限 - 非项目成员不能创建 Bug
func TestProjectAccessDenied(t *testing.T) {
	bugSvc, _, userSvc, projectSvc := setupTestDB(t)
	p, _ := projectSvc.Create(admin, CreateProjectInput{Name: "P", Key: "pj"})
	outsider := seedUser(t, userSvc, "outsider", "user")
	op := &OperatorInfo{UserID: outsider.ID, Username: outsider.Username, Role: "user"}

	_, err := bugSvc.Create(op, CreateBugInput{ProjectID: p.ID, Title: "t", Severity: "MAJOR"})
	if err != errs.ErrForbidden {
		t.Errorf("非成员应被拒绝,实际 err=%v", err)
	}
}

// 测试:指派通知与历史记录
func TestAssigneeNotificationAndHistory(t *testing.T) {
	bugSvc, collabSvc, userSvc, projectSvc := setupTestDB(t)
	p, _ := projectSvc.Create(admin, CreateProjectInput{Name: "P", Key: "pj"})
	creator := seedUser(t, userSvc, "c1", "user")
	assignee := seedUser(t, userSvc, "a1", "user")
	_ = projectSvc.AddMember(admin, p.ID, creator.ID)
	_ = projectSvc.AddMember(admin, p.ID, assignee.ID)

	op := &OperatorInfo{UserID: creator.ID, Username: creator.Username, Role: "user"}
	aid := assignee.ID
	bug, err := bugSvc.Create(op, CreateBugInput{ProjectID: p.ID, Title: "t", Severity: "MAJOR", AssigneeID: &aid})
	if err != nil {
		t.Fatal(err)
	}

	// 负责人应收到通知
	notifs, unread, err := collabSvc.ListNotifications(assignee.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if unread != 1 || len(notifs) != 1 {
		t.Errorf("负责人应收到 1 条通知,实际 unread=%d len=%d", unread, len(notifs))
	}

	// 历史应有 create 记录
	hist, err := bugSvc.ListHistory(op, bug.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) < 1 {
		t.Error("应有创建历史")
	}

	// 评论后创建人收到通知
	if _, err := collabSvc.CreateComment(
		&OperatorInfo{UserID: assignee.ID, Username: assignee.Username, Role: "user"},
		bug.ID, "已修复",
	); err != nil {
		t.Fatal(err)
	}
	_, creatorUnread, _ := collabSvc.ListNotifications(creator.ID, false)
	if creatorUnread != 1 {
		t.Errorf("创建人应收到评论通知,实际 %d", creatorUnread)
	}
}

// 测试:文件名清洗(路径穿越防护)
func TestSanitizeFilename(t *testing.T) {
	cases := map[string]string{
		"../../etc/passwd": "passwd",
		"a/b/c.png":        "c.png",
		"normal-file.txt":  "normal-file.txt",
		"..\\..\\win.dll":  "win.dll",
		"文件 <名>?.log":      "文件__名__.log",
	}
	for in, want := range cases {
		if got := sanitizeFilename(in); got != want {
			t.Errorf("sanitizeFilename(%q) = %q, 期望 %q", in, got, want)
		}
	}
}

// 测试:用户登录/密码
func TestUserLogin(t *testing.T) {
	_, _, userSvc, _ := setupTestDB(t)
	u := seedUser(t, userSvc, "loginuser", "user")

	// 正确密码
	if _, err := userSvc.Login("loginuser", "123456"); err != nil {
		t.Errorf("正确密码登录失败: %v", err)
	}
	// 错误密码
	if _, err := userSvc.Login("loginuser", "wrong"); err == nil {
		t.Error("错误密码应登录失败")
	}
	// 禁用用户
	disabled := "disabled"
	adminOp := &OperatorInfo{UserID: 999, Username: "root", Role: "admin"}
	if _, err := userSvc.AdminUpdateUser(adminOp.UserID, u.ID, nil, nil, nil, &disabled, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := userSvc.Login("loginuser", "123456"); err == nil {
		t.Error("禁用用户应无法登录")
	}
}

// 测试:@提及提取
func TestExtractMentions(t *testing.T) {
	names := ExtractMentions("@zhangsan 看一下 @lisi 这个问题")
	if len(names) != 2 || names[0] != "zhangsan" || names[1] != "lisi" {
		t.Errorf("提及提取错误: %v", names)
	}
}

// 回归测试:修改负责人必须真正写入数据库(GORM Save 关联覆盖陷阱)
func TestUpdateAssigneePersists(t *testing.T) {
	bugSvc, _, userSvc, projectSvc := setupTestDB(t)
	p, _ := projectSvc.Create(admin, CreateProjectInput{Name: "P", Key: "as"})
	a := seedUser(t, userSvc, "userA", "user")
	b := seedUser(t, userSvc, "userB", "user")
	projectSvc.AddMember(admin, p.ID, a.ID)
	projectSvc.AddMember(admin, p.ID, b.ID)

	assignee := a.ID
	bug, err := bugSvc.Create(admin, CreateBugInput{ProjectID: p.ID, Title: "t", Severity: "MAJOR", AssigneeID: &assignee})
	if err != nil {
		t.Fatal(err)
	}

	// 改为 B
	newA := b.ID
	bug, err = bugSvc.Update(admin, bug.ID, UpdateBugInput{AssigneeID: &newA})
	if err != nil {
		t.Fatal(err)
	}
	if bug.AssigneeID == nil || *bug.AssigneeID != b.ID {
		t.Fatalf("修改负责人后应为 %d,实际 %v", b.ID, bug.AssigneeID)
	}

	// 清空
	zero := int64(0)
	bug, err = bugSvc.Update(admin, bug.ID, UpdateBugInput{AssigneeID: &zero})
	if err != nil {
		t.Fatal(err)
	}
	if bug.AssigneeID != nil {
		t.Fatalf("清空负责人后应为 nil,实际 %v", *bug.AssigneeID)
	}

	// 再指回 A,验证可反复修改
	bug, err = bugSvc.Update(admin, bug.ID, UpdateBugInput{AssigneeID: &a.ID})
	if err != nil {
		t.Fatal(err)
	}
	if bug.AssigneeID == nil || *bug.AssigneeID != a.ID {
		t.Fatalf("重新指派后应为 %d,实际 %v", a.ID, bug.AssigneeID)
	}
}

// 回归测试:状态 + 其他字段组合修改,所有字段都必须落库(UpdateStatus 只写4列的丢数据陷阱)
func TestUpdateStatusWithFieldsCombo(t *testing.T) {
	bugSvc, _, userSvc, projectSvc := setupTestDB(t)
	p, _ := projectSvc.Create(admin, CreateProjectInput{Name: "P", Key: "cb"})
	a := seedUser(t, userSvc, "userA", "user")
	b := seedUser(t, userSvc, "userB", "user")
	projectSvc.AddMember(admin, p.ID, a.ID)
	projectSvc.AddMember(admin, p.ID, b.ID)

	assignee := a.ID
	bug, err := bugSvc.Create(admin, CreateBugInput{ProjectID: p.ID, Title: "原始标题", Severity: "MINOR", AssigneeID: &assignee})
	if err != nil {
		t.Fatal(err)
	}

	// 同一次请求:改状态 + 改标题 + 改负责人 + 改严重程度
	newA := b.ID
	title := "组合修改后的标题"
	updated, err := bugSvc.Update(admin, bug.ID, UpdateBugInput{
		Status:     strPtr("IN_PROGRESS"),
		Title:      &title,
		Severity:   strPtr("CRITICAL"),
		AssigneeID: &newA,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "IN_PROGRESS" || updated.Title != title ||
		updated.Severity != "CRITICAL" || updated.AssigneeID == nil || *updated.AssigneeID != b.ID {
		t.Fatalf("组合修改结果错误: status=%s title=%s severity=%s assignee=%v",
			updated.Status, updated.Title, updated.Severity, updated.AssigneeID)
	}

	// REOPENED 清空 resolver 的组合场景
	updated, err = bugSvc.Update(admin, bug.ID, UpdateBugInput{Status: strPtr("RESOLVED")})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ResolverID == nil {
		t.Fatal("RESOLVED 应记录 resolver")
	}
	prio := "P0"
	updated, err = bugSvc.Update(admin, bug.ID, UpdateBugInput{Status: strPtr("REOPENED"), Priority: &prio})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ResolverID != nil || updated.ResolvedAt != nil {
		t.Fatal("REOPENED 应清空 resolver/resolved_at")
	}
	if updated.Priority != "P0" {
		t.Fatalf("REOPENED+优先级组合修改丢失: priority=%s", updated.Priority)
	}
}

func strPtr(s string) *string { return &s }

// 测试:列表按编号排序(数字序,而非字符串序)+ 只看未解决筛选
func TestListSortByBugNoAndUnresolvedFilter(t *testing.T) {
	bugSvc, _, userSvc, projectSvc := setupTestDB(t)
	p, err := projectSvc.Create(admin, CreateProjectInput{Name: "排序项目", Key: "sort"})
	if err != nil {
		t.Fatalf("创建项目失败: %v", err)
	}
	// 创建 12 个 Bug,使编号出现两位数(验证 KEY-2 不排在 KEY-10 之后)
	for i := 0; i < 12; i++ {
		if _, err := bugSvc.Create(admin, CreateBugInput{ProjectID: p.ID, Title: "bug", Severity: "MINOR"}); err != nil {
			t.Fatal(err)
		}
	}
	_ = userSvc

	// 默认按编号降序(最新的编号在前)
	bugs, total, _, err := bugSvc.List(admin, ListQuery{PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if total != 12 {
		t.Fatalf("期望 12 条,实际 %d", total)
	}
	for i, b := range bugs {
		if want := "SORT-" + strconv.Itoa(12-i); b.BugNo != want {
			t.Fatalf("降序第 %d 位期望 %s,实际 %s", i, want, b.BugNo)
		}
	}

	// 编号升序
	bugs, _, _, err = bugSvc.List(admin, ListQuery{Sort: "bug_no", Order: "asc", PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if bugs[0].BugNo != "SORT-1" || bugs[11].BugNo != "SORT-12" {
		t.Fatalf("升序错误: 首=%s 尾=%s", bugs[0].BugNo, bugs[11].BugNo)
	}

	// 只看未解决
	st := "RESOLVED"
	if _, err := bugSvc.Update(admin, bugs[0].ID, UpdateBugInput{Status: &st}); err != nil {
		t.Fatal(err)
	}
	unresolved, total, _, err := bugSvc.List(admin, ListQuery{Unresolved: true, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if total != 11 {
		t.Fatalf("未解决应 11 条,实际 %d", total)
	}
	for _, b := range unresolved {
		if b.Status == "RESOLVED" || b.Status == "CLOSED" {
			t.Fatalf("未解决筛选泄露 %s(%s)", b.BugNo, b.Status)
		}
	}
}

// 测试:Dashboard 最新 Bug / 我的 Bug 同样按编号降序
func TestDashboardListsSortedByBugNoDesc(t *testing.T) {
	bugSvc, _, userSvc, projectSvc := setupTestDB(t)
	p, err := projectSvc.Create(admin, CreateProjectInput{Name: "看板项目", Key: "dash"})
	if err != nil {
		t.Fatalf("创建项目失败: %v", err)
	}
	u := seedUser(t, userSvc, "lisi", "user")
	if err := projectSvc.AddMember(admin, p.ID, u.ID); err != nil {
		t.Fatal(err)
	}
	op := &OperatorInfo{UserID: u.ID, Username: u.Username, Role: "user"}
	for i := 0; i < 12; i++ {
		if _, err := bugSvc.Create(op, CreateBugInput{ProjectID: p.ID, Title: "bug", Severity: "MINOR"}); err != nil {
			t.Fatal(err)
		}
	}

	d, err := bugSvc.Dashboard(admin)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Latest) != 10 {
		t.Fatalf("最新 Bug 应取 10 条,实际 %d", len(d.Latest))
	}
	if d.Latest[0].BugNo != "DASH-12" || d.Latest[9].BugNo != "DASH-3" {
		t.Fatalf("最新 Bug 编号降序错误: 首=%s 尾=%s", d.Latest[0].BugNo, d.Latest[9].BugNo)
	}

	d2, err := bugSvc.Dashboard(op)
	if err != nil {
		t.Fatal(err)
	}
	if len(d2.Mine) == 0 || d2.Mine[0].BugNo != "DASH-12" {
		t.Fatalf("我的 Bug 应按编号降序且包含刚创建的 Bug,首=%s", d2.Mine[0].BugNo)
	}
}
