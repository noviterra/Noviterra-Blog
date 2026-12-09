package logic

import (
	"context"
	"strings"
	"testing"

	"Noviterra/server/app/model"
	"Noviterra/server/app/site/siterpc/types/siterpc"
	"Noviterra/server/pkg/api/response"
	"Noviterra/server/pkg/shared/ctxdata"
	"Noviterra/server/pkg/shared/errcode"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type siteRepoStub struct {
	siteOperationsRepository
	subscribed        bool
	subscriptionCalls int
	feedback          *model.SiteFeedback
	feedbackCalls     int
	feedbackError     error
	feedbackRootID    int64
	listStatus        int
	listRootID        int64
}

func (s *siteRepoStub) SetSubscription(_ context.Context, email string, subscribed bool) (bool, error) {
	if email != "owner@example.com" {
		panic("unexpected subscription email")
	}
	s.subscriptionCalls++
	changed := s.subscribed != subscribed
	s.subscribed = subscribed
	return changed, nil
}
func (s *siteRepoStub) CreateFeedback(_ context.Context, f *model.SiteFeedback) error {
	s.feedbackCalls++
	if s.feedbackError != nil {
		return s.feedbackError
	}
	f.ID = int64(s.feedbackCalls)
	f.RootID = s.feedbackRootID
	if f.ParentID == 0 {
		f.RootID = f.ID
	}
	s.feedback = f
	return nil
}
func (s *siteRepoStub) ListFeedback(_ context.Context, status int, rootID int64, page, pageSize int) ([]model.SiteFeedback, int64, error) {
	s.listStatus = status
	s.listRootID = rootID
	if s.feedback != nil && s.feedback.Status == status {
		return []model.SiteFeedback{*s.feedback}, 1, nil
	}
	return nil, 0, nil
}
func (s *siteRepoStub) ApproveFeedback(_ context.Context, id int64) (bool, error) {
	if s.feedback == nil || s.feedback.ID != id || s.feedback.Status != model.FeedbackPending {
		return false, nil
	}
	s.feedback.Status = model.FeedbackApproved
	return true, nil
}
func (s *siteRepoStub) DeleteFeedback(_ context.Context, id int64) (bool, error) {
	if s.feedback == nil || s.feedback.ID != id {
		return false, nil
	}
	s.feedback = nil
	return true, nil
}

type siteIdentityStub struct{ role int }

func (s siteIdentityStub) GetUserEmailByID(context.Context, string) (string, error) {
	return "Owner@example.com", nil
}
func (s siteIdentityStub) GetUserRole(context.Context, string) (int, error) { return s.role, nil }

func siteOpsForTest(repo *siteRepoStub, role int, userID string) siteOperations {
	cd := ctxdata.NewCtxData()
	ctx := cd.StoreUserIDInContext(context.Background(), userID)
	return siteOperations{
		ctx:      ctx,
		ctxdata:  cd,
		repo:     repo,
		identity: siteIdentityStub{role},
		response: response.NewSiteResponse(),
		Logger:   logx.WithContext(ctx),
	}
}

func TestSubscriptionIdempotencyAndEmailOwnership(t *testing.T) {
	repo := &siteRepoStub{}
	l := siteOpsForTest(repo, model.RoleUser, "reader")
	if resp := l.setSubscription(&siterpc.SubscriptionRequest{Email: "other@example.com"}, true); resp.GetResp().GetCode() != errcode.SiteSubscriptionInvalid || repo.subscriptionCalls != 0 {
		t.Fatalf("unexpected subscription: %v", resp)
	}
	for _, tc := range []struct {
		want    bool
		changed bool
	}{
		{true, true},
		{true, false},
		{false, true},
		{false, false},
	} {
		resp := l.setSubscription(&siterpc.SubscriptionRequest{Email: "Owner@example.com"}, tc.want)
		if resp.GetResp().GetCode() != errcode.Success || resp.Subscribed != tc.want || resp.Changed != tc.changed || resp.PrivacyNotice == "" {
			t.Fatalf("unexpected subscription: %v", resp)
		}
	}
}

func TestFeedbackModerationVisibility(t *testing.T) {
	repo := &siteRepoStub{}
	member := siteOpsForTest(repo, model.RoleUser, "reader")
	admin := siteOpsForTest(repo, model.RoleAdmin, "moderator")
	guest := siteOpsForTest(repo, model.RoleUser, "")
	created := member.createFeedback(&siterpc.CreateFeedbackRequest{
		Comment: " nice ",
	})
	if created.GetResp().GetCode() != errcode.Success || created.GetFeedback().GetStatus() != model.FeedbackPending || created.GetFeedback().GetComment() != "nice" {
		t.Fatalf("unexpected create result: %v", created)
	}
	list := &siterpc.ListFeedbackRequest{
		Page:     1,
		PageSize: 20,
	}
	if resp := guest.listFeedback(list); resp.GetTotalCount() != 0 || repo.listStatus != model.FeedbackApproved {
		t.Fatalf("unexpected public list: %v", resp)
	}
	if resp := member.moderate(created.Feedback.ID, true); resp.Status != errcode.Forbidden {
		t.Fatalf("non-admin approved: %v", resp)
	}
	pending := &siterpc.ListFeedbackRequest{
		Page:     1,
		PageSize: 20,
		Pending:  true,
	}
	if resp := member.listFeedback(pending); resp.GetResp().GetStatus() != errcode.Forbidden {
		t.Fatalf("non-admin read pending: %v", resp)
	}
	if resp := admin.listFeedback(pending); resp.GetTotalCount() != 1 {
		t.Fatalf("admin could not read pending: %v", resp)
	}
	if resp := admin.moderate(created.Feedback.ID, true); resp.Code != errcode.Success {
		t.Fatalf("approve failed: %v", resp)
	}
	if resp := guest.listFeedback(list); resp.GetTotalCount() != 1 {
		t.Fatalf("approved feedback not visible: %v", resp)
	}
	if resp := admin.moderate(created.Feedback.ID, false); resp.Code != errcode.Success {
		t.Fatalf("delete failed: %v", resp)
	}
	if resp := guest.listFeedback(list); resp.GetTotalCount() != 0 {
		t.Fatalf("deleted feedback still visible: %v", resp)
	}
}

func TestFeedbackContentValidation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		comment  string
		parentID int64
		valid    bool
	}{
		{
			name: "empty",
		},
		{
			name:    "whitespace",
			comment: " \t\n　",
		},
		{
			name:    "too long",
			comment: strings.Repeat("评", 281),
		},
		{
			name:    "unicode limit",
			comment: strings.Repeat("评", 280),
			valid:   true,
		},
		{
			name:     "negative parent",
			comment:  "文字评论",
			parentID: -1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &siteRepoStub{}
			member := siteOpsForTest(repo, model.RoleUser, "reader")
			resp := member.createFeedback(&siterpc.CreateFeedbackRequest{
				Comment:  tc.comment,
				ParentID: tc.parentID,
			})
			if tc.valid {
				if resp.GetResp().GetCode() != errcode.Success || repo.feedbackCalls != 1 {
					t.Fatalf("valid text rejected: %v", resp)
				}
				return
			}
			if resp.GetResp().GetCode() != errcode.SiteFeedbackInvalid || repo.feedbackCalls != 0 {
				t.Fatalf("invalid text reached storage: %v", resp)
			}
		})
	}
}

func TestFeedbackRepeatedCommentsAndReplies(t *testing.T) {
	repo := &siteRepoStub{
		feedbackRootID: 42,
	}
	member := siteOpsForTest(repo, model.RoleUser, "reader")
	for _, parentID := range []int64{0, 0, 42, 43, 43} {
		resp := member.createFeedback(&siterpc.CreateFeedbackRequest{
			Comment:  " 再说一句 ",
			ParentID: parentID,
		})
		if resp.GetResp().GetCode() != errcode.Success || resp.GetFeedback().GetID() != int64(repo.feedbackCalls) {
			t.Fatalf("repeated comment rejected: %v", resp)
		}
		if repo.feedback.AuthorID != "reader" || resp.GetFeedback().GetParentID() != parentID {
			t.Fatalf("comment identity or parent changed: %v", resp)
		}
		if parentID > 0 && resp.GetFeedback().GetRootID() != 42 {
			t.Fatalf("reply root missing: %v", resp)
		}
	}
	if repo.feedbackCalls != 5 {
		t.Fatalf("expected five independent submissions, got %d", repo.feedbackCalls)
	}
}

func TestFeedbackUnavailableParent(t *testing.T) {
	repo := &siteRepoStub{
		feedbackError: gorm.ErrRecordNotFound,
	}
	member := siteOpsForTest(repo, model.RoleUser, "reader")
	resp := member.createFeedback(&siterpc.CreateFeedbackRequest{
		Comment:  "回复内容",
		ParentID: 42,
	})
	if resp.GetResp().GetCode() != errcode.SiteFeedbackNotFound || resp.GetResp().GetStatus() != errcode.NotFound {
		t.Fatalf("unavailable parent returned success: %v", resp)
	}
}

func TestFeedbackTreePagination(t *testing.T) {
	repo := &siteRepoStub{}
	guest := siteOpsForTest(repo, model.RoleUser, "")
	resp := guest.listFeedback(&siterpc.ListFeedbackRequest{
		Page:     2,
		PageSize: 20,
		RootID:   42,
	})
	if resp.GetResp().GetCode() != errcode.Success || repo.listRootID != 42 || repo.listStatus != model.FeedbackApproved {
		t.Fatalf("reply tree filter missing: %v", resp)
	}
	resp = guest.listFeedback(&siterpc.ListFeedbackRequest{
		Page:     1,
		PageSize: 20,
		RootID:   -1,
	})
	if resp.GetResp().GetCode() != errcode.SiteFeedbackInvalid {
		t.Fatalf("negative root accepted: %v", resp)
	}
}
