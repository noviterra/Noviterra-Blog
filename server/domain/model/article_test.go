package model

import "testing"

func TestVisibleTo(t *testing.T) {
	for _, tc := range []struct {
		status        int32
		guest, author bool
	}{
		{ArticleDraft, false, true}, {ArticlePublished, true, true}, {ArticlePrivate, false, true}, {ArticleDeleted, false, false}, {99, false, false},
	} {
		a := Article{PublisherID: "author", Status: tc.status}
		if a.VisibleTo("") != tc.guest || a.VisibleTo("another") != tc.guest || a.VisibleTo("author") != tc.author {
			t.Errorf("status %d", tc.status)
		}
	}
}
