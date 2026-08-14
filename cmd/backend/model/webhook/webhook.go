package webhook

import "strings"

type PushRequest struct {
	Ref         string   `json:"ref"`
	Project     Project  `json:"project"`
	Commits     []Commit `json:"commits"`
	Before      string   `json:"before"`
	After       string   `json:"after"`
	CheckOutSHA string   `json:"checkout_sha"`
}

const emptyCommitID = "0000000000000000000000000000000000000000"

type GitEventType int

const (
	GitEventBranchCreate = 1
	GitEventBranchDelete = 2
	GitEventBranchUpdate = 3
)

func (p PushRequest) GetRepository() string {
	return p.Project.PathWithNamespace
}

func (p PushRequest) GetBranchName() string {

	if strings.HasPrefix(p.Ref, "refs/heads/") {

		return strings.TrimPrefix(p.Ref, "refs/heads/")
	}
	return ""
}

func (p PushRequest) GetLastCommitID() string {
	return p.After
}

func (p PushRequest) GetLastCommitAuthor() string {
	if len(p.Commits) == 0 {
		return ""
	}
	return p.Commits[0].Author.Name
}

func (p PushRequest) GitBranchEvent() GitEventType {
	if len(p.Commits) == 0 && p.After == emptyCommitID {
		return GitEventBranchDelete
	}
	if len(p.Commits) == 0 && p.Before == emptyCommitID {
		return GitEventBranchCreate
	}
	return GitEventBranchUpdate
}

func (p PushRequest) GetMergeSourceBranch() string {
	if len(p.Commits) == 0 {
		return ""
	}

	for _, commit := range p.Commits {
		if commit.ID == p.After {
			return extractSourceBranchFromMergeMessage(commit.Message)
		}
	}

	commitMessage := p.Commits[0].Message
	return extractSourceBranchFromMergeMessage(commitMessage)
}

func extractSourceBranchFromMergeMessage(message string) string {

	if !strings.HasPrefix(message, "Merge branch '") {
		return ""
	}

	start := strings.Index(message, "'")
	if start == -1 {
		return ""
	}

	end := strings.Index(message[start+1:], "'")
	if end == -1 {
		return ""
	}

	sourceBranch := message[start+1 : start+1+end]
	return sourceBranch
}

type Author struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Project struct {
	ID                int     `json:"id"`
	Name              string  `json:"name"`
	Description       string  `json:"description"`
	WebURL            string  `json:"web_url"`
	AvatarURL         *string `json:"avatar_url"`
	GitSSHURL         string  `json:"git_ssh_url"`
	GitHTTPURL        string  `json:"git_http_url"`
	Namespace         string  `json:"namespace"`
	VisibilityLevel   int     `json:"visibility_level"`
	PathWithNamespace string  `json:"path_with_namespace"`
	DefaultBranch     string  `json:"default_branch"`
	CIConfigPath      *string `json:"ci_config_path"`
	Homepage          string  `json:"homepage"`
	URL               string  `json:"url"`
	SSHURL            string  `json:"ssh_url"`
	HTTPURL           string  `json:"http_url"`
}

type Commit struct {
	ID        string   `json:"id"`
	Message   string   `json:"message"`
	Title     string   `json:"title"`
	Timestamp string   `json:"timestamp"`
	URL       string   `json:"url"`
	Author    Author   `json:"author"`
	Added     []string `json:"added"`
	Modified  []string `json:"modified"`
	Removed   []string `json:"removed"`
}
