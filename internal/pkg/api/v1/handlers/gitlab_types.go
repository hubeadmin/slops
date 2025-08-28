package handlers

import "time"

type GitlabEventType string
type GitlabHookEventType string
type GitlabNoteType string
type GitlabEventHookHeader string

const (
	// Event Types
	PushEvent             GitlabEventType = "push"
	TagPushEvent          GitlabEventType = "tag_push"
	CommentEventType      GitlabEventType = "comment"
	MergeRequestEventType GitlabEventType = "merge_request"

	// X-Gitlab header Keys
	Event    GitlabEventHookHeader = "X-Gitlab-Event"
	Token    GitlabEventHookHeader = "X-Gitlab-Token"
	Instance GitlabEventHookHeader = "X-Gitlab-Instance"

	// GitlabEventHeader Header Values
	HookNoteEvent         GitlabHookEventType = "Note Hook"
	HookTagPushEvent      GitlabHookEventType = "Tag Push Hook"
	HookPushEvent         GitlabHookEventType = "Push Hook"
	HookMergeRequestEvent GitlabHookEventType = "Merge Request Hook"

	// NoteType
	CommitNote       GitlabNoteType = "Commit"
	IssueNote        GitlabNoteType = "Issue"
	MergeRequestNote GitlabNoteType = "MergeRequest"
)

type Payload struct {
	ObjectKind string `json:"object_kind"`
	EventType  string `json:"event_type"`
	User       struct {
		Id        int    `json:"id"`
		Name      string `json:"name"`
		Username  string `json:"username"`
		AvatarUrl string `json:"avatar_url"`
		Email     string `json:"email"`
	} `json:"user"`
	ProjectId int `json:"project_id"`
	Project   struct {
		Id                int         `json:"id"`
		Name              string      `json:"name"`
		Description       string      `json:"description"`
		WebUrl            string      `json:"web_url"`
		AvatarUrl         interface{} `json:"avatar_url"`
		GitSshUrl         string      `json:"git_ssh_url"`
		GitHttpUrl        string      `json:"git_http_url"`
		Namespace         string      `json:"namespace"`
		VisibilityLevel   int         `json:"visibility_level"`
		PathWithNamespace string      `json:"path_with_namespace"`
		DefaultBranch     string      `json:"default_branch"`
		CiConfigPath      string      `json:"ci_config_path"`
		Homepage          string      `json:"homepage"`
		Url               string      `json:"url"`
		SshUrl            string      `json:"ssh_url"`
		HttpUrl           string      `json:"http_url"`
	} `json:"project"`
	Repository struct {
		Name            string `json:"name"`
		Url             string `json:"url"`
		Description     string `json:"description"`
		Homepage        string `json:"homepage"`
		GitHttpUrl      string `json:"git_http_url"`
		GitSshUrl       string `json:"git_ssh_url"`
		VisibilityLevel int    `json:"visibility_level"`
	} `json:"repository"`
	Commits []struct {
		Id        string    `json:"id"`
		Message   string    `json:"message"`
		Title     string    `json:"title"`
		Timestamp time.Time `json:"timestamp"`
		Url       string    `json:"url"`
		Author    struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"author"`
		Added    []string      `json:"added"`
		Modified []string      `json:"modified"`
		Removed  []interface{} `json:"removed"`
	} `json:"commits"`
	TotalCommitsCount int `json:"total_commits_count"`
	ObjectAttributes  struct {
		Id                          int         `json:"id"`
		Iid                         int         `json:"iid"`
		TargetBranch                string      `json:"target_branch"`
		SourceBranch                string      `json:"source_branch"`
		SourceProjectId             int         `json:"source_project_id"`
		AuthorId                    int         `json:"author_id"`
		AssigneeIds                 []int       `json:"assignee_ids"`
		AssigneeId                  int         `json:"assignee_id"`
		ReviewerIds                 []int       `json:"reviewer_ids"`
		Title                       string      `json:"title"`
		CreatedAt                   time.Time   `json:"created_at"`
		UpdatedAt                   time.Time   `json:"updated_at"`
		LastEditedAt                time.Time   `json:"last_edited_at"`
		LastEditedById              int         `json:"last_edited_by_id"`
		MilestoneId                 interface{} `json:"milestone_id"`
		StateId                     int         `json:"state_id"`
		State                       string      `json:"state"`
		BlockingDiscussionsResolved bool        `json:"blocking_discussions_resolved"`
		WorkInProgress              bool        `json:"work_in_progress"`
		Draft                       bool        `json:"draft"`
		FirstContribution           bool        `json:"first_contribution"`
		MergeStatus                 string      `json:"merge_status"`
		TargetProjectId             int         `json:"target_project_id"`
		Description                 string      `json:"description"`
		PreparedAt                  time.Time   `json:"prepared_at"`
		TotalTimeSpent              int         `json:"total_time_spent"`
		TimeChange                  int         `json:"time_change"`
		HumanTotalTimeSpent         string      `json:"human_total_time_spent"`
		HumanTimeChange             string      `json:"human_time_change"`
		HumanTimeEstimate           string      `json:"human_time_estimate"`
		Url                         string      `json:"url"`
		Source                      struct {
			Name              string      `json:"name"`
			Description       string      `json:"description"`
			WebUrl            string      `json:"web_url"`
			AvatarUrl         interface{} `json:"avatar_url"`
			GitSshUrl         string      `json:"git_ssh_url"`
			GitHttpUrl        string      `json:"git_http_url"`
			Namespace         string      `json:"namespace"`
			VisibilityLevel   int         `json:"visibility_level"`
			PathWithNamespace string      `json:"path_with_namespace"`
			DefaultBranch     string      `json:"default_branch"`
			Homepage          string      `json:"homepage"`
			Url               string      `json:"url"`
			SshUrl            string      `json:"ssh_url"`
			HttpUrl           string      `json:"http_url"`
		} `json:"source"`
		Target struct {
			Name              string      `json:"name"`
			Description       string      `json:"description"`
			WebUrl            string      `json:"web_url"`
			AvatarUrl         interface{} `json:"avatar_url"`
			GitSshUrl         string      `json:"git_ssh_url"`
			GitHttpUrl        string      `json:"git_http_url"`
			Namespace         string      `json:"namespace"`
			VisibilityLevel   int         `json:"visibility_level"`
			PathWithNamespace string      `json:"path_with_namespace"`
			DefaultBranch     string      `json:"default_branch"`
			Homepage          string      `json:"homepage"`
			Url               string      `json:"url"`
			SshUrl            string      `json:"ssh_url"`
			HttpUrl           string      `json:"http_url"`
		} `json:"target"`
		LastCommit struct {
			Id        string    `json:"id"`
			Message   string    `json:"message"`
			Title     string    `json:"title"`
			Timestamp time.Time `json:"timestamp"`
			Url       string    `json:"url"`
			Author    struct {
				Name  string `json:"name"`
				Email string `json:"email"`
			} `json:"author"`
		} `json:"last_commit"`
		Labels []struct {
			Id          int       `json:"id"`
			Title       string    `json:"title"`
			Color       string    `json:"color"`
			ProjectId   int       `json:"project_id"`
			CreatedAt   time.Time `json:"created_at"`
			UpdatedAt   time.Time `json:"updated_at"`
			Template    bool      `json:"template"`
			Description string    `json:"description"`
			Type        string    `json:"type"`
			GroupId     int       `json:"group_id"`
		} `json:"labels"`
		Action              string `json:"action"`
		DetailedMergeStatus string `json:"detailed_merge_status"`
	} `json:"object_attributes"`
	Labels []struct {
		Id          int       `json:"id"`
		Title       string    `json:"title"`
		Color       string    `json:"color"`
		ProjectId   int       `json:"project_id"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
		Template    bool      `json:"template"`
		Description string    `json:"description"`
		Type        string    `json:"type"`
		GroupId     int       `json:"group_id"`
	} `json:"labels"`
	Changes struct {
		UpdatedById struct {
			Previous interface{} `json:"previous"`
			Current  int         `json:"current"`
		} `json:"updated_by_id"`
		Draft struct {
			Previous bool `json:"previous"`
			Current  bool `json:"current"`
		} `json:"draft"`
		UpdatedAt struct {
			Previous string `json:"previous"`
			Current  string `json:"current"`
		} `json:"updated_at"`
		Labels struct {
			Previous []struct {
				Id          int       `json:"id"`
				Title       string    `json:"title"`
				Color       string    `json:"color"`
				ProjectId   int       `json:"project_id"`
				CreatedAt   time.Time `json:"created_at"`
				UpdatedAt   time.Time `json:"updated_at"`
				Template    bool      `json:"template"`
				Description string    `json:"description"`
				Type        string    `json:"type"`
				GroupId     int       `json:"group_id"`
			} `json:"previous"`
			Current []struct {
				Id          int       `json:"id"`
				Title       string    `json:"title"`
				Color       string    `json:"color"`
				ProjectId   int       `json:"project_id"`
				CreatedAt   time.Time `json:"created_at"`
				UpdatedAt   time.Time `json:"updated_at"`
				Template    bool      `json:"template"`
				Description string    `json:"description"`
				Type        string    `json:"type"`
				GroupId     int       `json:"group_id"`
			} `json:"current"`
		} `json:"labels"`
		LastEditedAt struct {
			Previous interface{} `json:"previous"`
			Current  string      `json:"current"`
		} `json:"last_edited_at"`
		LastEditedById struct {
			Previous interface{} `json:"previous"`
			Current  int         `json:"current"`
		} `json:"last_edited_by_id"`
	} `json:"changes"`
	Assignees []struct {
		Id        int    `json:"id"`
		Name      string `json:"name"`
		Username  string `json:"username"`
		AvatarUrl string `json:"avatar_url"`
	} `json:"assignees"`
	Reviewers []struct {
		Id        int    `json:"id"`
		Name      string `json:"name"`
		Username  string `json:"username"`
		AvatarUrl string `json:"avatar_url"`
	} `json:"reviewers"`
	Snippet struct {
		Id              int    `json:"id"`
		Title           string `json:"title"`
		Description     string `json:"description"`
		Content         string `json:"content"`
		AuthorId        int    `json:"author_id"`
		ProjectId       int    `json:"project_id"`
		CreatedAt       string `json:"created_at"`
		UpdatedAt       string `json:"updated_at"`
		FileName        string `json:"file_name"`
		Type            string `json:"type"`
		VisibilityLevel int    `json:"visibility_level"`
		Url             string `json:"url"`
	} `json:"snippet"`
}
