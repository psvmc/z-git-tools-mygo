package models

type RepoInfo struct {
	Path                   string `json:"path"`
	Name                   string `json:"name"`
	CurrentBranch          string `json:"currentBranch"`
	IsDirty                bool   `json:"isDirty"`
	IsMerging              bool   `json:"isMerging"`
	SuggestedCommitMessage string `json:"suggestedCommitMessage"`
}

type FileChange struct {
	Path            string `json:"path"`
	Status          string `json:"status"`
	Staged          bool   `json:"staged"`
	PartiallyStaged bool   `json:"partiallyStaged"`
}

type WorkingTreeStatus struct {
	Staged    []FileChange `json:"staged"`
	Unstaged  []FileChange `json:"unstaged"`
	Untracked []FileChange `json:"untracked"`
	Conflicts []FileChange `json:"conflicts"`
}

// StagedFileSize 表示暂存区中某个文件将要提交的内容大小（字节）。
type StagedFileSize struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

type BranchInfo struct {
	Name      string `json:"name"`
	IsCurrent bool   `json:"isCurrent"`
	IsRemote  bool   `json:"isRemote"`
	Upstream  string `json:"upstream"`
	Ahead     int    `json:"ahead"`
	Behind    int    `json:"behind"`
}

type CommitInfo struct {
	Hash      string   `json:"hash"`
	ShortHash string   `json:"shortHash"`
	Author    string   `json:"author"`
	Email     string   `json:"email"`
	Date      string   `json:"date"`
	DateUnix  int64    `json:"dateUnix"`
	Message   string   `json:"message"`
	Parents   []string `json:"parents"`
	Refs      []string `json:"refs"`
}

type CommitFileChange struct {
	Path      string `json:"path"`
	Status    string `json:"status"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
}

type CommitChanges struct {
	FileCount int                `json:"fileCount"`
	Additions int                `json:"additions"`
	Deletions int                `json:"deletions"`
	Files     []CommitFileChange `json:"files"`
}

type RemoteInfo struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	// ConfigURL 是 .git/config 里的原始地址；URL 是 git 解析后的有效地址
	// （可能被 url.<base>.insteadOf 改写成镜像）。界面显示和编辑用 ConfigURL。
	ConfigURL string `json:"configUrl"`
}

type TabSession struct {
	Paths      []string `json:"paths"`
	ActivePath string   `json:"activePath"`
}

type RecentRepoLocalStatus struct {
	Path            string `json:"path"`
	HasLocalChanges bool   `json:"hasLocalChanges"`
	Missing         bool   `json:"missing,omitempty"`
	Error           string `json:"error,omitempty"`
}

type OperationResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type PushBranchItem struct {
	LocalBranch  string `json:"localBranch"`
	RemoteBranch string `json:"remoteBranch"`
	Track        bool   `json:"track"`
}

type PushOptions struct {
	Remote   string           `json:"remote"`
	Branches []PushBranchItem `json:"branches"`
	PushTags bool             `json:"pushTags"`
	Force    bool             `json:"force"`
}

type AuthorInfo struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type GitUserInfo struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type TagInfo struct {
	Name    string   `json:"name"`
	Hash    string   `json:"hash"`
	Message string   `json:"message"`
	Remotes []string `json:"remotes,omitempty"`
}

type CredentialClearResult struct {
	ClearedHosts     []string `json:"clearedHosts"`
	HasSSHRemote     bool     `json:"hasSSHRemote"`
	HelperConfigured bool     `json:"helperConfigured"`
}

type LogFilterOptions struct {
	Authors   []string `json:"authors"`
	SinceDate string   `json:"sinceDate"`
	UntilDate string   `json:"untilDate"`
}

type RepoTabSnapshot struct {
	Path     string            `json:"path"`
	Repo     RepoInfo          `json:"repo"`
	Status   WorkingTreeStatus `json:"status"`
	Branches []BranchInfo      `json:"branches,omitempty"`
	Commits  []CommitInfo      `json:"commits,omitempty"`
	Remotes  []RemoteInfo      `json:"remotes,omitempty"`
	Tags     []TagInfo         `json:"tags,omitempty"`
	// CurrentBranch 是本次刷新时读到的当前分支（含上游与领先/落后数量）。
	// 只读状态的轻量刷新不读分支列表，靠它更新分支列表里当前分支的 ahead/behind。
	CurrentBranch *BranchInfo `json:"currentBranch,omitempty"`
	Error         string      `json:"error,omitempty"`
	FetchError    string      `json:"fetchError,omitempty"`
	SyncError     string      `json:"syncError,omitempty"`
}
