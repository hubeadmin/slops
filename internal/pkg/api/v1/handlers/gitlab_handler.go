package handlers

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
	"net/http"
	"slices"
	"strings"
)

type GitlabHandler struct {
	config *koanf.Koanf
	events []GitlabHookEventType
	log    *zap.SugaredLogger
}

func NewGitlabHandler(c *koanf.Koanf, log *zap.SugaredLogger) *GitlabHandler {

	var events []GitlabHookEventType
	for _, v := range c.Strings("slops.gitlab.events.subscribed") {
		events = append(events, GitlabHookEventType(v))
	}
	return &GitlabHandler{c, events, log.Named("gitlab.handler")}
}

func (h *GitlabHandler) Webhook(ctx *gin.Context) {

	instance := ctx.GetHeader(string(Instance))
	var secret string
	instances := h.config.StringMap("slops.gitlab.instance")
	for host, token := range instances {
		if host == instance {
			secret = token
			break
		}
	}

	if len(h.config.Slices("slops.gitlab.events.subscribed")) > 0 {
		signature := ctx.GetHeader(string(Token))
		if signature != secret {
			h.log.Errorf("token validation failed")
		}
	}

	event := ctx.GetHeader(string(Event))
	if strings.TrimSpace(event) == "" {
		h.log.Errorf("missing %s Header", string(Event))
		ctx.AbortWithStatus(http.StatusBadRequest)
	}

	eventType := GitlabHookEventType(event)
	if !isEventSubscribed(eventType, h.events) {
		h.log.Errorf("event not defined to be parsed")
		ctx.AbortWithStatus(http.StatusBadRequest)
	}

	var payload Payload
	if err := ctx.ShouldBind(&payload); err != nil {
		h.log.Errorf("failed to decode GitLab webhook payload: %v", err)
		ctx.AbortWithStatus(http.StatusBadRequest)
	}

	// Accept the webhook as soon as possible and continue parsing/operations afterwards
	// Launch event handlers in goroutines to avoid blocking webhook response
	switch GitlabEventType(eventType) {
	case PushEvent:
		h.log.Debugf("push event: %s", event)
		go h.handlePushEvent(payload)
		ctx.JSON(http.StatusAccepted, gin.H{"status": "accepted", "event": "push"})
		return

	case MergeRequestEventType:
		h.log.Debugf("merge request event: %s", event)
		go h.handleMergeRequestEvent(payload)
		ctx.JSON(http.StatusAccepted, gin.H{"status": "accepted", "event": "merge_request"})
		return

	case TagPushEvent:
		h.log.Debugf("tag push event: %s", event)
		go h.HandleTagPushEvent(payload)
		ctx.JSON(http.StatusAccepted, gin.H{"status": "accepted", "event": "tag_push"})
		return

	default:
		h.log.Debugf("unsupported event type: %s", eventType)
		ctx.JSON(http.StatusNotAcceptable, gin.H{"error": "event type not supported"})
		return
	}
}

func (h *GitlabHandler) handle(event any) error {
	str, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("could not marshal json event for logging: %v", err)
	}

	// Just write the event for this example.
	fmt.Println(string(str))

	return nil
}

func (h *GitlabHandler) handlePushEvent(payload Payload) {
	h.log.Infof("Processing push event for project: %s", payload.Project.PathWithNamespace)

	// Log basic event info
	h.log.Debugf("User: %s (%s)", payload.User.Name, payload.User.Username)
	h.log.Debugf("Project ID: %d", payload.ProjectId)
	h.log.Debugf("Repository URL: %s", payload.Repository.GitHttpUrl)
	h.log.Debugf("Total commits: %d", payload.TotalCommitsCount)

	// Process each commit
	for _, commit := range payload.Commits {
		h.log.Infof("Commit %s by %s: %s", commit.Id[:8], commit.Author.Name, commit.Title)

		// Log file changes
		if len(commit.Added) > 0 {
			h.log.Debugf("  Added files: %v", commit.Added)
		}
		if len(commit.Modified) > 0 {
			h.log.Debugf("  Modified files: %v", commit.Modified)
		}
		if len(commit.Removed) > 0 {
			h.log.Debugf("  Removed files: %v", commit.Removed)
		}

		// TODO: Analyze changes and trigger LLM suggestions
		// - Clone/fetch repository
		// - Get actual diff content
		// - Detect infrastructure files
		// - Send to LLM for analysis
		// - Post suggestions as comments
	}

	h.log.Infof("Push event processing completed")
	return
}

func (h *GitlabHandler) handleMergeRequestEvent(payload Payload) {
	mr := payload.ObjectAttributes
	action := mr.Action

	h.log.Infof("Processing merge request event: %s", action)
	h.log.Infof("MR !%d: %s", mr.Iid, mr.Title)
	h.log.Debugf("Source: %s -> Target: %s", mr.SourceBranch, mr.TargetBranch)
	h.log.Debugf("State: %s, Draft: %t", mr.State, mr.Draft)
	h.log.Debugf("Author: %s (%s)", payload.User.Name, payload.User.Username)

	// Handle different MR actions
	switch action {
	case "open":
		h.log.Infof("New merge request opened")
		h.handleMROpened(payload)

	case "update":
		h.log.Infof("Merge request updated")
		h.handleMRUpdated(payload)

	case "merge":
		h.log.Infof("Merge request merged")
		h.handleMRMerged(payload)

	case "close":
		h.log.Infof("Merge request closed")

	case "reopen":
		h.log.Infof("Merge request reopened")
		h.handleMROpened(payload)

	case "approved":
		h.log.Infof("Merge request approved")

	case "unapproved":
		h.log.Infof("Merge request approval removed")

	default:
		h.log.Debugf("Unhandled MR action: %s", action)
	}

	// Log changes if present
	if payload.Changes.Draft.Previous != payload.Changes.Draft.Current {
		h.log.Debugf("Draft status changed: %t -> %t",
			payload.Changes.Draft.Previous,
			payload.Changes.Draft.Current)
	}

	return
}

func (h *GitlabHandler) handleMROpened(payload Payload) {
	mr := payload.ObjectAttributes

	h.log.Infof("Analyzing MR for infrastructure suggestions")
	h.log.Debugf("MR URL: %s", mr.Url)
	h.log.Debugf("Last commit: %s", mr.LastCommit.Id[:8])

	// TODO: Implement MR analysis workflow
	// - Fetch the branch diff
	// - Analyze all changed files
	// - Detect patterns that need infrastructure updates
	// - Generate LLM suggestions
	// - Post initial comment with suggestions
}

func (h *GitlabHandler) handleMRUpdated(payload Payload) {
	mr := payload.ObjectAttributes

	h.log.Debugf("MR updated, last commit: %s", mr.LastCommit.Id[:8])

	// TODO: Implement incremental analysis
	// - Check if we've already analyzed this MR
	// - Analyze new commits since last analysis
	// - Update suggestions if needed
}

func (h *GitlabHandler) handleMRMerged(payload Payload) {
	mr := payload.ObjectAttributes

	h.log.Infof("MR merged into %s", mr.TargetBranch)

	// TODO: Implement post-merge actions
	// - If target is main/master and auto-deploy is enabled
	// - Trigger infrastructure updates
	// - Create deployment MR if needed
}

func (h *GitlabHandler) HandleTagPushEvent(payload Payload) {
	h.log.Infof("Processing tag push event for project: %s", payload.Project.PathWithNamespace)

	// Extract tag information from commits (GitLab sends the tagged commit)
	if len(payload.Commits) > 0 {
		commit := payload.Commits[0]
		h.log.Infof("Tag created pointing to commit: %s", commit.Id[:8])
		h.log.Infof("Commit message: %s", commit.Message)
		h.log.Debugf("Author: %s (%s)", commit.Author.Name, commit.Author.Email)
	}

	h.log.Debugf("Repository: %s", payload.Repository.GitHttpUrl)
	h.log.Debugf("User: %s (%s)", payload.User.Name, payload.User.Username)

	// TODO: Implement tag-based release workflow
	// - Extract tag name and version
	// - Check if it's a semantic version tag (v1.2.3)
	// - Trigger release automation:
	//   * Update deployment manifests with new image tags
	//   * Generate changelog from commits
	//   * Create release MR for infrastructure repo
	//   * Notify deployment channels

	h.log.Infof("Tag push event processing completed")
	return
}

func isEventSubscribed(event GitlabHookEventType, events []GitlabHookEventType) bool {
	return slices.Contains(events, event)
}
