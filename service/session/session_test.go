package session

import "testing"

func TestBuildSessionTitle(t *testing.T) {
	title := buildSessionTitle("  下一步应该进行什么特征工程  ")
	if title != "下一步应该进行什么特征工程" {
		t.Fatalf("unexpected title: %s", title)
	}
}

func TestBuildSessionTitleTruncatesLongQuestion(t *testing.T) {
	title := buildSessionTitle("这是一个很长很长很长很长很长很长很长的问题，用于测试标题截断逻辑是否生效")
	if title != "这是一个很长很长很长很长很长很长很长的问..." {
		t.Fatalf("unexpected truncated title: %s", title)
	}
}

func TestBuildSessionTitleFallsBack(t *testing.T) {
	title := buildSessionTitle("   \n\t ")
	if title != "New Session" {
		t.Fatalf("expected fallback title, got %s", title)
	}
}

func TestShouldBackfillSessionTitle(t *testing.T) {
	if !shouldBackfillSessionTitle("", "session-id") {
		t.Fatal("expected empty title to require backfill")
	}
	if !shouldBackfillSessionTitle("session-id", "session-id") {
		t.Fatal("expected session id title to require backfill")
	}
	if shouldBackfillSessionTitle("正常标题", "session-id") {
		t.Fatal("did not expect explicit title to require backfill")
	}
}

func TestSelectNextSessionIDAfterDeletion(t *testing.T) {
	sessions := []string{"a", "b", "c"}
	next := selectNextSessionIDAfterDeletion(sessions, "b")
	if next != "a" {
		t.Fatalf("expected previous session to be selected, got %s", next)
	}

	next = selectNextSessionIDAfterDeletion([]string{"only"}, "only")
	if next != "" {
		t.Fatalf("expected empty selection for last session, got %s", next)
	}
}
