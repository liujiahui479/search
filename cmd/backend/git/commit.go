package git

import (
	"github.com/xanzy/go-gitlab"
	"sync"
)

type CommitClient struct {
	gitlabClient *Client
	actions      []*gitlab.CommitActionOptions
	branch       string
	lock         *sync.Mutex
}

func NewCommitClient(gitlabClient *Client, branch string) *CommitClient {
	return &CommitClient{
		gitlabClient: gitlabClient,
		branch:       branch,
		lock:         &sync.Mutex{},
	}
}

func (c *CommitClient) AddCreateFileAction(filename string, content string) {
	a := gitlab.FileCreate
	action := &gitlab.CommitActionOptions{
		Action:   &a,
		FilePath: &filename,
		Content:  &content,
	}
	c.AddAction(action)
}

func (c *CommitClient) AddAction(action *gitlab.CommitActionOptions) {
	defer c.lock.Unlock()
	c.lock.Lock()
	c.actions = append(c.actions, action)
}

func (c *CommitClient) Commit(message string) error {
	defer c.lock.Unlock()
	c.lock.Lock()
	if len(c.actions) == 0 {
		return nil
	}
	commitOptions := &gitlab.CreateCommitOptions{
		Branch:        &c.branch,
		Actions:       c.actions,
		CommitMessage: &message,
	}
	_, _, err := c.gitlabClient.gitlabClient.Commits.CreateCommit(c.gitlabClient.projectID, commitOptions)
	c.actions = nil
	return err
}
