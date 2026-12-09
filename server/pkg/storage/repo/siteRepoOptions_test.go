package repo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"Noviterra/server/app/model"

	drivermysql "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func newSiteRepositoryForTest(t *testing.T) *SiteRepository {
	t.Helper()
	dsn := os.Getenv("NOVITERRA_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("set NOVITERRA_TEST_MYSQL_DSN to run MySQL integration tests")
	}
	config, err := drivermysql.ParseDSN(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.DBName = ""
	config.ParseTime = true
	admin, err := gorm.Open(mysql.Open(config.FormatDSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	adminSQL, err := admin.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = adminSQL.Close() })
	database := fmt.Sprintf("noviterra_comments_test_%d", time.Now().UnixNano())
	if err := admin.Exec("CREATE DATABASE " + database + " CHARACTER SET utf8mb4").Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := admin.Exec("DROP DATABASE " + database).Error; err != nil {
			t.Error(err)
		}
	})
	config.DBName = database
	db, err := gorm.Open(mysql.Open(config.FormatDSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return &SiteRepository{
		db: db,
	}
}

func applySiteMigration(t *testing.T, db *gorm.DB, name string, up bool) {
	t.Helper()
	data, err := os.ReadFile("../../../deploy/sql/migrations/" + name)
	if err != nil {
		t.Fatal(err)
	}
	sections := strings.Split(string(data), "-- +goose Down")
	section := sections[0]
	if !up {
		section = sections[1]
	}
	for _, statement := range strings.Split(section, ";") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if err := db.Exec(statement).Error; err != nil {
			t.Fatalf("migration %s: %v", name, err)
		}
	}
}

func TestSiteFeedbackMySQL(t *testing.T) {
	repo := newSiteRepositoryForTest(t)
	ctx := context.Background()
	applySiteMigration(t, repo.db, "00014_add_site_subscription_feedback.sql", true)
	if err := repo.db.Exec(
		"INSERT INTO site_feedback (author_id, rating, comment, status, created_at, updated_at) VALUES (?, ?, ?, ?, NOW(3), NOW(3))",
		"reader", 4, "已有评论", model.FeedbackApproved,
	).Error; err != nil {
		t.Fatal(err)
	}
	migration := "00016_use_threaded_site_comments.sql"
	applySiteMigration(t, repo.db, migration, true)
	applySiteMigration(t, repo.db, migration, false)
	applySiteMigration(t, repo.db, migration, true)
	var legacy model.SiteFeedback
	if err := repo.db.First(&legacy, 1).Error; err != nil {
		t.Fatal(err)
	}
	if legacy.Comment != "已有评论" || legacy.RootID != legacy.ID || legacy.ParentID != 0 || repo.db.Migrator().HasColumn("site_feedback", "rating") {
		t.Fatalf("migration lost text or retained rating: %+v", legacy)
	}

	first := &model.SiteFeedback{
		AuthorID: "reader",
		Comment:  "第一次评论",
	}
	second := &model.SiteFeedback{
		AuthorID: "reader",
		Comment:  "第一次评论",
	}
	for _, row := range []*model.SiteFeedback{first, second} {
		if err := repo.CreateFeedback(ctx, row); err != nil {
			t.Fatal(err)
		}
		if row.RootID != row.ID || row.Status != model.FeedbackPending {
			t.Fatalf("invalid root: %+v", row)
		}
	}
	if first.ID == second.ID {
		t.Fatal("repeated comments reused an ID")
	}
	pendingReply := &model.SiteFeedback{
		AuthorID: "reader",
		ParentID: first.ID,
		Comment:  "回复待审评论",
	}
	if err := repo.CreateFeedback(ctx, pendingReply); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("pending parent accepted: %v", err)
	}
	if changed, err := repo.ApproveFeedback(ctx, first.ID); err != nil || !changed {
		t.Fatalf("approve root: changed=%t err=%v", changed, err)
	}
	reply := &model.SiteFeedback{
		AuthorID: "reader",
		ParentID: first.ID,
		Comment:  "回复首评",
	}
	if err := repo.CreateFeedback(ctx, reply); err != nil {
		t.Fatal(err)
	}
	if changed, err := repo.ApproveFeedback(ctx, reply.ID); err != nil || !changed {
		t.Fatalf("approve reply: changed=%t err=%v", changed, err)
	}
	for range 2 {
		child := &model.SiteFeedback{
			AuthorID: "reader",
			ParentID: reply.ID,
			Comment:  "多次回复子评论",
		}
		if err := repo.CreateFeedback(ctx, child); err != nil {
			t.Fatal(err)
		}
		if child.RootID != first.ID {
			t.Fatalf("nested reply lost root: %+v", child)
		}
		if changed, err := repo.ApproveFeedback(ctx, child.ID); err != nil || !changed {
			t.Fatalf("approve nested reply: changed=%t err=%v", changed, err)
		}
	}
	rows, total, err := repo.ListFeedback(ctx, model.FeedbackApproved, first.ID, 2, 2)
	if err != nil || total != 3 || len(rows) != 1 || rows[0].ParentID != reply.ID {
		t.Fatalf("nested pagination: total=%d rows=%+v err=%v", total, rows, err)
	}
	rows, total, err = repo.ListFeedback(ctx, model.FeedbackApproved, 0, 1, 20)
	if err != nil || total != 2 || len(rows) != 2 {
		t.Fatalf("root pagination: total=%d rows=%+v err=%v", total, rows, err)
	}
	if changed, err := repo.DeleteFeedback(ctx, reply.ID); err != nil || !changed {
		t.Fatalf("delete subtree: changed=%t err=%v", changed, err)
	}
	rows, total, err = repo.ListFeedback(ctx, model.FeedbackApproved, first.ID, 1, 20)
	if err != nil || total != 0 || len(rows) != 0 {
		t.Fatalf("deleted subtree visible: total=%d rows=%+v err=%v", total, rows, err)
	}

	var workers sync.WaitGroup
	failures := make(chan error, 4)
	for range 4 {
		workers.Go(func() {
			failures <- repo.CreateFeedback(ctx, &model.SiteFeedback{
				AuthorID: "reader",
				ParentID: first.ID,
				Comment:  "并发回复",
			})
		})
	}
	workers.Wait()
	close(failures)
	for err := range failures {
		if err != nil {
			t.Fatalf("concurrent reply failed: %v", err)
		}
	}
	if changed, err := repo.DeleteFeedback(ctx, first.ID); err != nil || !changed {
		t.Fatalf("delete root: changed=%t err=%v", changed, err)
	}
	var remaining int64
	if err := repo.db.Model(&model.SiteFeedback{}).Where("root_id = ?", first.ID).Count(&remaining).Error; err != nil || remaining != 0 {
		t.Fatalf("deleted tree retains replies: count=%d err=%v", remaining, err)
	}
	if err := repo.CreateFeedback(ctx, pendingReply); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("deleted parent accepted: %v", err)
	}
	if changed, err := repo.DeleteFeedback(ctx, first.ID); err != nil || changed {
		t.Fatalf("repeated delete: changed=%t err=%v", changed, err)
	}

	for range 5 {
		root := &model.SiteFeedback{
			AuthorID: "reader",
			Comment:  "并发删除测试",
		}
		if err := repo.CreateFeedback(ctx, root); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.ApproveFeedback(ctx, root.ID); err != nil {
			t.Fatal(err)
		}
		outcomes := make(chan error, 5)
		var concurrent sync.WaitGroup
		for range 4 {
			concurrent.Go(func() {
				err := repo.CreateFeedback(ctx, &model.SiteFeedback{
					AuthorID: "reader",
					ParentID: root.ID,
					Comment:  "与删除并发的回复",
				})
				if errors.Is(err, gorm.ErrRecordNotFound) {
					err = nil
				}
				outcomes <- err
			})
		}
		concurrent.Go(func() {
			_, err := repo.DeleteFeedback(ctx, root.ID)
			outcomes <- err
		})
		concurrent.Wait()
		close(outcomes)
		for err := range outcomes {
			if err != nil {
				t.Fatalf("concurrent create/delete failed: %v", err)
			}
		}
		if err := repo.db.Model(&model.SiteFeedback{}).Where("root_id = ?", root.ID).Count(&remaining).Error; err != nil || remaining != 0 {
			t.Fatalf("concurrent delete left orphan replies: count=%d err=%v", remaining, err)
		}
	}
}
