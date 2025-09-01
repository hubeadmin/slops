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

	// accept the webhook as soon as possible and continue parsing/operations afterwards
	switch GitlabEventType(eventType) {
	case PushEvent:
		h.log.Debugf("push event: %s", event)
		// start event handler then return webhook
		h.handlePushEvent(payload)
		return
	case MergeRequestEventType:
		h.log.Debugf("merge request event: %s", event)
		h.handleMergeRequestEvent(payload)
		return
	case TagPushEvent:
		h.log.Debugf("tag push event: %s", event)
		h.HandleTagPushEvent(payload)
	default:
		h.log.Debugf(" type: %s", eventType)
		ctx.AbortWithStatus(http.StatusNotAcceptable)
	}
	ctx.AbortWithStatus(http.StatusAccepted)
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
	h.log.Warnf("unimplemented")
	return
}

func (h *GitlabHandler) handleMergeRequestEvent(payload Payload) {
	h.log.Warnf("unimplemented")
	return
}

func (h *GitlabHandler) HandleTagPushEvent(payload Payload) {
	h.log.Warnf("unimplemented")
	return
}

func isEventSubscribed(event GitlabHookEventType, events []GitlabHookEventType) bool {
	return slices.Contains(events, event)
}
