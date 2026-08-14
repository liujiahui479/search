package git

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/scan/classscan"
	"git.in.zhihu.com/go/base/telemetry/log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/xanzy/go-gitlab"
)

type Client struct {
	gitlabClient *gitlab.Client
	repository   string
	projectID    string
}

type File struct {
	FileName    string
	FileContent string
}

var ErrMergeRequestNoChanges = errors.New("merge request has no changes")
var ErrMergeRequestConflict = errors.New("merge request has conflicts")
var ErrMergeRefNotReady = errors.New("merge request merge ref is not ready")

const (
	mergeRequestHeadCheckAttempts = 11
	mergeRequestHeadCheckInterval = time.Second
	mergeRefCheckAttempts         = 5
	mergeRefCheckInterval         = time.Second
)

func NewGitClient(repository string, projectID string, token string) (*Client, error) {
	git, err := gitlab.NewClient(token, gitlab.WithBaseURL("https://git.in.zhihu.com"))
	if err != nil {
		return nil, err
	}
	return &Client{
		gitlabClient: git,
		projectID:    projectID,
		repository:   repository,
	}, nil
}

func (r Client) CreateBranch(branchName string, baseBranch string) error {
	_, _, err := r.gitlabClient.Branches.GetBranch(r.repository, branchName)
	if err == nil {
		return nil
	}
	if !errors.Is(err, gitlab.ErrNotFound) {
		return fmt.Errorf("check branch %s: %w", branchName, err)
	}

	_, _, err = r.gitlabClient.Branches.CreateBranch(r.repository, &gitlab.CreateBranchOptions{
		Branch: &branchName,
		Ref:    &baseBranch,
	})
	if err != nil {
		return fmt.Errorf("failed to create branch: %v", err)
	}
	return nil
}

func (r Client) CreateFiles(files []File, branchName string, commitMessage string) error {

	actions := make([]*gitlab.CommitActionOptions, 0)
	for _, file := range files {
		c := gitlab.FileCreate
		actions = append(actions, &gitlab.CommitActionOptions{
			Action:   &c,
			FilePath: &file.FileName,
			Content:  &file.FileContent,
		})
	}

	_, _, err := r.gitlabClient.Commits.CreateCommit(r.projectID, &gitlab.CreateCommitOptions{
		Branch:        &branchName,
		CommitMessage: &commitMessage,
		Actions:       actions,
	},
	)
	return err
}

func (r Client) CreateFile(filePath string, fileName string, fileContent string, branchName string, commitMessage string) error {

	_, _, err := r.gitlabClient.RepositoryFiles.CreateFile(r.repository, filePath+"/"+fileName, &gitlab.CreateFileOptions{
		Branch:        &branchName,
		Content:       &fileContent,
		CommitMessage: &commitMessage,
	})
	if err != nil {
		return fmt.Errorf("failed to create File: %v", err)
	}
	return nil
}

func (r Client) GetBranchHead(branchName string) (string, error) {
	branch, _, err := r.gitlabClient.Branches.GetBranch(r.projectID, branchName)
	if err != nil {
		return "", fmt.Errorf("get branch %s: %w", branchName, err)
	}
	if branch == nil || branch.Commit == nil {
		return "", fmt.Errorf("branch %s has no head commit", branchName)
	}
	return branch.Commit.ID, nil
}

func (r Client) FindOpenMergeRequest(sourceBranch, targetBranch string) (*gitlab.MergeRequest, error) {
	mrs, _, err := r.gitlabClient.MergeRequests.ListProjectMergeRequests(r.projectID, &gitlab.ListProjectMergeRequestsOptions{
		SourceBranch:           gitlab.String(sourceBranch),
		TargetBranch:           gitlab.String(targetBranch),
		State:                  gitlab.String("opened"),
		Scope:                  gitlab.String("all"),
		Sort:                   gitlab.String("desc"),
		WithMergeStatusRecheck: gitlab.Bool(true),
		ListOptions: gitlab.ListOptions{
			PerPage: 1,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("list merge requests from %s to %s: %w", sourceBranch, targetBranch, err)
	}
	if len(mrs) == 0 {
		log.Infof(context.Background(), "shadow merge request list result source=%s target=%s found=false", sourceBranch, targetBranch)
		return nil, nil
	}
	logMergeRequest("list", mrs[0])
	return mrs[0], nil
}

func (r Client) GetMergeRequest(iid int) (*gitlab.MergeRequest, error) {
	mr, _, err := r.gitlabClient.MergeRequests.GetMergeRequest(r.projectID, iid, nil)
	if err != nil {
		return nil, fmt.Errorf("get merge request %d: %w", iid, err)
	}
	logMergeRequest("detail", mr)
	return mr, nil
}

func (r Client) EnsureMergeRequest(sourceBranch, targetBranch, title string) (*gitlab.MergeRequest, error) {
	mr, err := r.FindOpenMergeRequest(sourceBranch, targetBranch)
	if err != nil || mr != nil {
		if err != nil {
			log.Errorf(context.Background(), "shadow merge request lookup failed source=%s target=%s err=%v", sourceBranch, targetBranch, err)
		} else {
			logMergeRequest("reuse", mr)
		}
		return mr, err
	}

	squash := false
	removeSourceBranch := false
	mr, _, err = r.gitlabClient.MergeRequests.CreateMergeRequest(r.projectID, &gitlab.CreateMergeRequestOptions{
		SourceBranch:       gitlab.String(sourceBranch),
		TargetBranch:       gitlab.String(targetBranch),
		Title:              gitlab.String(title),
		Squash:             &squash,
		RemoveSourceBranch: &removeSourceBranch,
	})
	if err != nil {
		if isNoChangesMergeRequestError(err) {
			return nil, ErrMergeRequestNoChanges
		}
		return nil, fmt.Errorf("create merge request from %s to %s: %w", sourceBranch, targetBranch, err)
	}
	logMergeRequest("created", mr)
	return mr, nil
}

func isNoChangesMergeRequestError(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "no commits between") ||
		strings.Contains(message, "no changes")
}

func (r Client) AcceptMergeRequest(iid int, sourceSHA string) (*gitlab.MergeRequest, error) {
	log.Infof(context.Background(), "shadow merge request accept start iid=%d source_sha=%s", iid, sourceSHA)
	squash := false
	removeSourceBranch := false
	mr, _, err := r.gitlabClient.MergeRequests.AcceptMergeRequest(r.projectID, iid, &gitlab.AcceptMergeRequestOptions{
		SHA:                      gitlab.String(sourceSHA),
		Squash:                   &squash,
		ShouldRemoveSourceBranch: &removeSourceBranch,
	})
	if err != nil {
		log.Errorf(context.Background(), "shadow merge request accept failed iid=%d source_sha=%s err=%v", iid, sourceSHA, err)
		return nil, fmt.Errorf("accept merge request %d: %w", iid, err)
	}
	logMergeRequest("accepted", mr)
	return mr, nil
}

type mergeRef struct {
	CommitID string `json:"commit_id"`
}

func (r Client) CheckMergeRef(iid int) (string, error) {
	path := fmt.Sprintf("projects/%s/merge_requests/%d/merge_ref", gitlab.PathEscape(r.projectID), iid)
	req, err := r.gitlabClient.NewRequest(http.MethodGet, path, nil, nil)
	if err != nil {
		return "", fmt.Errorf("create merge ref request for merge request %d: %w", iid, err)
	}

	result := new(mergeRef)
	_, err = r.gitlabClient.Do(req, result)
	if err == nil {
		log.Infof(context.Background(), "shadow merge request merge ref ready iid=%d commit_id=%s", iid, result.CommitID)
		return result.CommitID, nil
	}

	message := strings.ToLower(err.Error())
	switch {
	case strings.Contains(message, "merge request is not mergeable"):
		return "", ErrMergeRequestConflict
	case strings.Contains(message, "merge ref cannot be updated"):
		return "", ErrMergeRefNotReady
	default:
		return "", fmt.Errorf("check merge ref for merge request %d: %w", iid, err)
	}
}

func (r Client) MergeShadowBranch(sourceBranch, targetBranch, title, sourceSHA string) (*gitlab.MergeRequest, error) {
	log.Infof(context.Background(), "shadow merge start source=%s target=%s source_sha=%s", sourceBranch, targetBranch, sourceSHA)
	mr, err := r.EnsureMergeRequest(sourceBranch, targetBranch, title)
	if err != nil {
		log.Errorf(context.Background(), "shadow merge ensure request failed source=%s target=%s source_sha=%s err=%v", sourceBranch, targetBranch, sourceSHA, err)
		return nil, err
	}
	mr, err = r.waitMergeRequestHead(mr, sourceSHA)
	if err != nil {
		log.Errorf(context.Background(), "shadow merge request not ready iid=%d source=%s target=%s source_sha=%s err=%v", mr.IID, sourceBranch, targetBranch, sourceSHA, err)
		return mr, err
	}
	if err = r.waitMergeRefReady(mr, sourceSHA); err != nil {
		log.Errorf(context.Background(), "shadow merge request merge ref not ready iid=%d source=%s target=%s source_sha=%s err=%v", mr.IID, sourceBranch, targetBranch, sourceSHA, err)
		return mr, err
	}

	mergedMR, err := r.AcceptMergeRequest(mr.IID, sourceSHA)
	if err != nil {
		return nil, err
	}
	logMergeRequest("merge-complete", mergedMR)
	return mergedMR, nil
}

func (r Client) waitMergeRequestHead(mr *gitlab.MergeRequest, sourceSHA string) (*gitlab.MergeRequest, error) {
	for attempt := 0; attempt < mergeRequestHeadCheckAttempts; attempt++ {
		log.Infof(context.Background(), "shadow merge request head check attempt=%d/%d", attempt+1, mergeRequestHeadCheckAttempts)
		logMergeRequest("head-check", mr)
		if mr.SHA == sourceSHA {
			return mr, nil
		}
		log.Infof(context.Background(), "shadow merge request head not ready iid=%d mr_sha=%s source_sha=%s", mr.IID, mr.SHA, sourceSHA)

		if attempt == mergeRequestHeadCheckAttempts-1 {
			break
		}
		time.Sleep(mergeRequestHeadCheckInterval)
		latestMR, err := r.GetMergeRequest(mr.IID)
		if err != nil {
			return nil, err
		}
		mr = latestMR
	}
	return mr, fmt.Errorf("merge request %d head check timed out: mr_sha=%s source_sha=%s", mr.IID, mr.SHA, sourceSHA)
}

func (r Client) waitMergeRefReady(mr *gitlab.MergeRequest, sourceSHA string) error {
	for attempt := 0; attempt < mergeRefCheckAttempts; attempt++ {
		log.Infof(context.Background(), "shadow merge request merge ref check attempt=%d/%d iid=%d", attempt+1, mergeRefCheckAttempts, mr.IID)
		_, err := r.CheckMergeRef(mr.IID)
		if err == nil || errors.Is(err, ErrMergeRequestConflict) {
			return err
		}
		if !errors.Is(err, ErrMergeRefNotReady) {
			return err
		}
		if attempt == mergeRefCheckAttempts-1 {
			break
		}

		time.Sleep(mergeRefCheckInterval)
		latestMR, refreshErr := r.GetMergeRequest(mr.IID)
		if refreshErr != nil {
			return refreshErr
		}
		if latestMR.SHA != sourceSHA {
			return fmt.Errorf("merge request %d head changed while checking merge ref: mr_sha=%s source_sha=%s", mr.IID, latestMR.SHA, sourceSHA)
		}
	}
	return fmt.Errorf("merge request %d merge ref check timed out: %w", mr.IID, ErrMergeRefNotReady)
}

func logMergeRequest(stage string, mr *gitlab.MergeRequest) {
	if mr == nil {
		log.Warnf(context.Background(), "shadow merge request stage=%s mr=nil", stage)
		return
	}
	log.Infof(context.Background(), "shadow merge request stage=%s iid=%d source=%s target=%s state=%s merge_status=%s detailed_merge_status=%s sha=%s has_conflicts=%t", stage, mr.IID, mr.SourceBranch, mr.TargetBranch, mr.State, mr.MergeStatus, mr.DetailedMergeStatus, mr.SHA, mr.HasConflicts)
}

func (r Client) DeleteBranch(branchName string) error {
	_, err := r.gitlabClient.Branches.DeleteBranch(r.projectID, branchName)
	if err != nil {
		return fmt.Errorf("delete branch %s: %w", branchName, err)
	}
	return nil
}
func (r Client) DeleteFile(filePath string, branchName string, commitMessage string) error {

	_, err := r.gitlabClient.RepositoryFiles.DeleteFile(r.repository, filePath, &gitlab.DeleteFileOptions{
		Branch:        &branchName,
		CommitMessage: &commitMessage,
	})
	if err != nil {
		return fmt.Errorf("failed to delete File: %v", err)
	}
	return nil
}

func (r Client) DeleteFullDir(branchName, dir string) error {
	commitMessage := "Delete all files in directory"

	var allFiles []*gitlab.TreeNode
	listOpt := &gitlab.ListTreeOptions{
		Path:      &dir,
		Ref:       &branchName,
		Recursive: gitlab.Bool(true),

		ListOptions: gitlab.ListOptions{
			PerPage: 100,
			Page:    1,
		},
	}

	for {
		files, resp, err := r.gitlabClient.Repositories.ListTree(r.repository, listOpt)
		if err != nil {
			return err
		}
		allFiles = append(allFiles, files...)

		if resp.CurrentPage == resp.TotalPages {
			break
		}
		listOpt.ListOptions.Page = resp.NextPage
	}

	var actions []*gitlab.CommitActionOptions
	for _, file := range allFiles {
		if file.Type == "blob" {
			actionType := gitlab.FileDelete
			actions = append(actions, &gitlab.CommitActionOptions{
				Action:   &actionType,
				FilePath: &file.Path,
			})
		}
	}

	if len(actions) == 0 {
		return nil
	}

	const batchSize = 100
	for i := 0; i < len(actions); i += batchSize {
		end := i + batchSize
		if end > len(actions) {
			end = len(actions)
		}

		_, _, err := r.gitlabClient.Commits.CreateCommit(r.repository, &gitlab.CreateCommitOptions{
			Branch:        &branchName,
			CommitMessage: &commitMessage,
			Actions:       actions[i:end],
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (r Client) FetchAllFiles(branchName string) ([]*gitlab.TreeNode, error) {
	return r.FetchFiles(branchName, "")
}

func (r Client) FetchFiles(branchName string, dir string) ([]*gitlab.TreeNode, error) {
	var allFiles []*gitlab.TreeNode

	page := 1

	for {
		opt := &gitlab.ListTreeOptions{
			Ref:       gitlab.Ptr(branchName),
			Path:      gitlab.Ptr(dir),
			Recursive: gitlab.Ptr(true),
			ListOptions: gitlab.ListOptions{
				Page: page,
			},
		}

		files, _, err := r.gitlabClient.Repositories.ListTree(r.repository, opt)
		if err != nil {
			return nil, fmt.Errorf("[FetchFiles] branchName[%s] dir[%s] err %w", branchName, dir, err)
		}

		if len(files) == 0 {
			break
		}

		allFiles = append(allFiles, files...)
		page++
	}

	return allFiles, nil
}

func (r Client) DownloadFile(branchName, filePath string) ([]byte, error) {
	opt := &gitlab.GetRawFileOptions{
		Ref: gitlab.Ptr(branchName),
	}
	file, _, err := r.gitlabClient.RepositoryFiles.GetRawFile(r.repository, filePath, opt)

	if err != nil {
		return nil, fmt.Errorf("[DownloadFile] branchName[%s] filePath[%s] err: %w", branchName, filePath, err)
	}
	return file, nil
}

func (r Client) FetchFilesByMergeRequest(projectID, IID int, sourceBranch string) ([]string, []string, error) {
	mergeRequest, _, err := r.gitlabClient.MergeRequests.GetMergeRequestChanges(projectID, IID, nil)
	if err != nil {
		return nil, nil, err
	}
	if err != nil {
		return nil, nil, fmt.Errorf("[FetchFilesByMergeRequest] projectID[%d] IID[%d] err: %w", projectID, IID, err)
	}
	var diffFileContents []string
	var diffFileNames []string
	for _, diffRow := range mergeRequest.Changes {
		if diffRow.DeletedFile {
			continue
		}
		file, _, err2 := r.gitlabClient.RepositoryFiles.GetFile(projectID, diffRow.NewPath, &gitlab.GetFileOptions{Ref: gitlab.String(sourceBranch)})
		if err2 != nil {
			return nil, nil, err2
		}

		decodeContent, err := base64.StdEncoding.DecodeString(file.Content)
		if err != nil {
			return nil, nil, err
		}
		diffFileContents = append(diffFileContents, string(decodeContent))
		diffFileNames = append(diffFileNames, diffRow.NewPath)
	}

	return diffFileContents, diffFileNames, nil
}

func (r Client) CommentByMergeRequest(projectID, IID int, comments []*classscan.CommentResponse) error {
	err := r.deletePreviousNotes(projectID, IID)
	if err != nil {
		return err
	}

	for _, comment := range comments {
		markDown := fmt.Sprintf("# 发现算子 ***%v*** 定义缺少必要注释\n  **文件名:** *%v*  **算子名:** *%v* \n", comment.LogicName, comment.FileName, comment.LogicName)
		markDown += comment.Comment + "\n"
		var link = " **要求详见:** [算子定义规范](https://zhihu.kdocs.cn/l/ca3IvZRwiHpy)"
		markDown += link + "\n"
		_, _, err := r.gitlabClient.Notes.CreateMergeRequestNote(projectID, IID, &gitlab.CreateMergeRequestNoteOptions{
			Body: &markDown,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (r Client) deletePreviousNotes(projectID, IID int) error {
	notes, _, err := r.gitlabClient.Notes.ListMergeRequestNotes(projectID, IID, nil)
	if err != nil {
		return err
	}
	for _, note := range notes {
		if note.Author.ID != 4552 {
			continue
		}
		_, err := r.gitlabClient.Notes.DeleteMergeRequestNote(projectID, IID, note.ID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r Client) BranchExists(branchName string) bool {

	branch, resp, err := r.gitlabClient.Branches.GetBranch(r.projectID, branchName)
	if err != nil {

		if resp != nil && resp.StatusCode == 404 {
			return false
		}

		return false
	}

	if branch != nil {
		return true
	}

	return false
}

func (r Client) GetMRID(branchName string, onlyOpenMR bool) (int, error) {
	var state *string
	if onlyOpenMR {
		state = gitlab.String("opened")
	}

	mrs, _, err := r.gitlabClient.MergeRequests.ListMergeRequests(&gitlab.ListMergeRequestsOptions{
		SourceBranch: gitlab.String(branchName),
		Scope:        gitlab.String("all"),
		State:        state,
	})
	if err != nil {
		return 0, err
	}

	if len(mrs) == 0 {
		return 0, fmt.Errorf("no merge requests found for branch %s", branchName)
	}
	return mrs[0].IID, nil
}

func (r Client) FetchAllFilesByBranch(branchName string, dirPath string) (map[string]string, error) {
	return GetDirFilesContent(r.gitlabClient, r.projectID, branchName, dirPath, true)
}

func GetDirFilesContent(client *gitlab.Client, projectID, ref, dirPath string, recursive bool) (map[string]string, error) {

	fileContents := make(map[string]string)

	page := 1
	perPage := 100

	for {

		treeOpts := &gitlab.ListTreeOptions{
			Ref:       &ref,
			Path:      &dirPath,
			Recursive: &recursive,
			ListOptions: gitlab.ListOptions{
				Page:    page,
				PerPage: perPage,
			},
		}

		treeNodes, resp, err := client.Repositories.ListTree(projectID, treeOpts)
		if err != nil {
			return nil, fmt.Errorf("获取目录树失败: %v", err)
		}

		var wg sync.WaitGroup
		contentChan := make(chan struct {
			path    string
			content string
		}, len(treeNodes))

		for _, node := range treeNodes {
			if node.Type == "blob" {
				wg.Add(1)
				go func(p string) {
					defer wg.Done()
					content, err := getFileContent(client, projectID, ref, p)
					if err == nil {
						contentChan <- struct {
							path    string
							content string
						}{p, content}
					}
				}(node.Path)
			}
		}

		wg.Wait()
		close(contentChan)

		for item := range contentChan {
			fileContents[item.path] = item.content
		}

		if resp.CurrentPage >= resp.TotalPages {
			break
		}
		page = resp.NextPage
	}

	return fileContents, nil
}

func getFileContent(client *gitlab.Client, projectID, ref, filePath string) (string, error) {
	fileOpts := &gitlab.GetFileOptions{Ref: &ref}
	file, _, err := client.RepositoryFiles.GetFile(projectID, filePath, fileOpts)
	if err != nil {
		return "", err
	}

	contentBytes, err := base64.StdEncoding.DecodeString(file.Content)
	if err != nil {
		return "", fmt.Errorf("Base64 解码失败: %v", err)
	}

	return string(contentBytes), nil
}
