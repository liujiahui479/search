package git

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xanzy/go-gitlab"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := gitlab.NewClient("token", gitlab.WithBaseURL(server.URL+"/api/v4/"))
	if err != nil {
		t.Fatalf("new gitlab client: %v", err)
	}
	return &Client{gitlabClient: client, repository: "ad-engine/tower", projectID: "61183"}
}

func TestEnsureMergeRequestCreatesNonSquashMR(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v4/projects/61183/merge_requests" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		switch r.Method {
		case http.MethodGet:
			if got := r.URL.Query().Get("source_branch"); got != "tower-auto-config/42" {
				t.Fatalf("source_branch = %q", got)
			}
			if got := r.URL.Query().Get("target_branch"); got != "feature/example" {
				t.Fatalf("target_branch = %q", got)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[]`))
		case http.MethodPost:
			var request struct {
				SourceBranch       string `json:"source_branch"`
				TargetBranch       string `json:"target_branch"`
				Squash             bool   `json:"squash"`
				RemoveSourceBranch bool   `json:"remove_source_branch"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Fatalf("decode request: %v", err)
			}
			if request.SourceBranch != "tower-auto-config/42" || request.TargetBranch != "feature/example" {
				t.Fatalf("unexpected branches: %+v", request)
			}
			if request.Squash || request.RemoveSourceBranch {
				t.Fatalf("merge request must preserve ancestry and source branch: %+v", request)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"iid":7,"web_url":"https://git.example/mr/7"}`))
		default:
			t.Fatalf("unexpected method: %s", r.Method)
		}
	})

	mr, err := client.EnsureMergeRequest("tower-auto-config/42", "feature/example", "sync config")
	if err != nil {
		t.Fatalf("ensure merge request: %v", err)
	}
	if mr.IID != 7 {
		t.Fatalf("iid = %d", mr.IID)
	}
}

func TestEnsureMergeRequestReportsNoChanges(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`[]`))
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"No commits between source and target branches"}`))
	})

	_, err := client.EnsureMergeRequest("tower-auto-config/42", "feature/example", "sync config")
	if !errors.Is(err, ErrMergeRequestNoChanges) {
		t.Fatalf("expected ErrMergeRequestNoChanges, got %v", err)
	}
}

func TestFindOpenMergeRequestReturnsConflictStatus(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("with_merge_status_recheck"); got != "true" {
			t.Fatalf("with_merge_status_recheck = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"iid":7,"detailed_merge_status":"conflict"}]`))
	})

	mr, err := client.FindOpenMergeRequest("tower-auto-config/42", "feature/example")
	if err != nil {
		t.Fatalf("find merge request: %v", err)
	}
	if mr == nil || mr.DetailedMergeStatus != "conflict" {
		t.Fatalf("unexpected merge request: %+v", mr)
	}
}

func TestAcceptMergeRequestPinsShadowSHA(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v4/projects/61183/merge_requests/7/merge" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var request struct {
			SHA                      string `json:"sha"`
			Squash                   bool   `json:"squash"`
			ShouldRemoveSourceBranch bool   `json:"should_remove_source_branch"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if request.SHA != "abc123" || request.Squash || request.ShouldRemoveSourceBranch {
			t.Fatalf("unexpected merge options: %+v", request)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"iid":7,"state":"merged"}`))
	})

	if _, err := client.AcceptMergeRequest(7, "abc123"); err != nil {
		t.Fatalf("accept merge request: %v", err)
	}
}

func TestMergeShadowBranchCreatesAndAcceptsMergeRequest(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/61183/merge_requests":
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v4/projects/61183/merge_requests":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"iid":7,"web_url":"https://git.example/mr/7"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/61183/merge_requests/7":
			_, _ = w.Write([]byte(`{"iid":7,"sha":"abc123","detailed_merge_status":"mergeable","web_url":"https://git.example/mr/7"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/61183/merge_requests/7/merge_ref":
			_, _ = w.Write([]byte(`{"commit_id":"merge-ref-sha"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v4/projects/61183/merge_requests/7/merge":
			_, _ = w.Write([]byte(`{"iid":7,"state":"merged","web_url":"https://git.example/mr/7"}`))
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})

	mr, err := client.MergeShadowBranch("tower-auto-config/42", "feature/example", "sync config", "abc123")
	if err != nil {
		t.Fatalf("merge shadow branch: %v", err)
	}
	if mr.State != "merged" {
		t.Fatalf("unexpected merge request: %+v", mr)
	}
}

func TestMergeShadowBranchDoesNotWaitForApprovalStatus(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/61183/merge_requests":
			_, _ = w.Write([]byte(`[{"iid":7,"sha":"abc123","detailed_merge_status":"not_approved"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/61183/merge_requests/7/merge_ref":
			_, _ = w.Write([]byte(`{"commit_id":"merge-ref-sha"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v4/projects/61183/merge_requests/7/merge":
			_, _ = w.Write([]byte(`{"iid":7,"state":"merged"}`))
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})

	mr, err := client.MergeShadowBranch("tower-auto-config/42", "feature/example", "sync config", "abc123")
	if err != nil {
		t.Fatalf("merge shadow branch: %v", err)
	}
	if mr.State != "merged" {
		t.Fatalf("unexpected merge request: %+v", mr)
	}
}

func TestMergeShadowBranchWaitsForCurrentSourceSHA(t *testing.T) {
	detailCount := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/61183/merge_requests":
			_, _ = w.Write([]byte(`[{"iid":7,"sha":"old-sha","detailed_merge_status":"mergeable"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/61183/merge_requests/7":
			detailCount++
			_, _ = w.Write([]byte(`{"iid":7,"sha":"abc123","detailed_merge_status":"mergeable"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/61183/merge_requests/7/merge_ref":
			_, _ = w.Write([]byte(`{"commit_id":"merge-ref-sha"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v4/projects/61183/merge_requests/7/merge":
			if detailCount == 0 {
				t.Fatal("merge attempted before current source SHA was loaded")
			}
			_, _ = w.Write([]byte(`{"iid":7,"state":"merged"}`))
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})

	if _, err := client.MergeShadowBranch("tower-auto-config/42", "feature/example", "sync config", "abc123"); err != nil {
		t.Fatalf("merge shadow branch: %v", err)
	}
}

func TestMergeShadowBranchReturnsConflict(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/61183/merge_requests":
			_, _ = w.Write([]byte(`[{"iid":7,"sha":"abc123","detailed_merge_status":"not_approved","web_url":"https://git.example/mr/7"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v4/projects/61183/merge_requests/7/merge_ref":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"Merge request is not mergeable"}`))
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	})

	mr, err := client.MergeShadowBranch("tower-auto-config/42", "feature/example", "sync config", "abc123")
	if !errors.Is(err, ErrMergeRequestConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
	if mr == nil || mr.WebURL != "https://git.example/mr/7" {
		t.Fatalf("unexpected merge request: %+v", mr)
	}
}

func TestCheckMergeRefReportsNotReady(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v4/projects/61183/merge_requests/7/merge_ref" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"Merge ref cannot be updated"}`))
	})

	_, err := client.CheckMergeRef(7)
	if !errors.Is(err, ErrMergeRefNotReady) {
		t.Fatalf("expected ErrMergeRefNotReady, got %v", err)
	}
}

func TestCheckMergeRefPreservesUnexpectedError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"message":"Approval is required"}`))
	})

	_, err := client.CheckMergeRef(7)
	if err == nil || errors.Is(err, ErrMergeRequestConflict) || errors.Is(err, ErrMergeRefNotReady) {
		t.Fatalf("expected an unclassified API error, got %v", err)
	}
}
