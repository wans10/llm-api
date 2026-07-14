package relay

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// setupResolveTestDB creates an in-memory SQLite DB with both the Task and
// Channel tables — the Channel table is needed so GetChannelById succeeds.
func setupResolveTestDB(t *testing.T) func() {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Task{}, &model.Channel{}))
	old := model.DB
	model.DB = db
	return func() { model.DB = old }
}

// ginRemixCtx returns a *gin.Context matching a remix request.
// contextChannelId is set in the context to simulate the channel that would
// normally have been selected by the load-balancer middleware.
func ginRemixCtx(videoID string, contextChannelId int) *gin.Context {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/v1/videos/"+videoID+"/remix", nil)
	c.Request = req
	c.Params = gin.Params{{Key: "video_id", Value: videoID}}
	common.SetContextKey(c, constant.ContextKeyChannelId, contextChannelId)
	return c
}

// TestResolveOriginTask_NilChannelMeta is the regression test for the panic
// observed on 2026-07-14 09:20:59.
//
// Root cause:
//
//	RelayInfo embeds *ChannelMeta (relay_info.go:192).  ResolveOriginTask is
//	called from controller.RelayTask BEFORE RelayTaskSubmit, so info.ChannelMeta
//	is nil at that point.  The old code contained four accesses of promoted
//	fields that dereference the nil pointer:
//
//	  if originTask.ChannelId != info.ChannelId        // read  → panic
//	  info.ChannelId = originTask.ChannelId            // write → panic
//	  info.ChannelType = ch.Type                       // write → panic
//	  info.ChannelBaseUrl = ch.GetBaseURL()            // write → panic
//	  info.ApiKey = key                                // write → panic
//
// Fix: replace the read with common.GetContextKeyInt; remove all four writes.
// InitChannelMeta reads the values back from context keys set via SetContextKey.
// (Confirmed: relay_info.go lines 203, 202, 206, 209 respectively.)
func TestResolveOriginTask_NilChannelMeta(t *testing.T) {
	teardown := setupResolveTestDB(t)
	defer teardown()

	t.Run("promoted_read_panics", func(t *testing.T) {
		// Documents that reading a promoted field of a nil *ChannelMeta panics.
		defer func() {
			r := recover()
			assert.NotNil(t, r, "expected panic from nil *ChannelMeta promoted field read")
		}()
		info := &relaycommon.RelayInfo{}
		require.Nil(t, info.ChannelMeta)
		_ = info.ChannelId // nil dereference: info.ChannelMeta.ChannelId
	})

	t.Run("promoted_write_panics", func(t *testing.T) {
		// Documents that writing a promoted field of a nil *ChannelMeta panics.
		defer func() {
			r := recover()
			assert.NotNil(t, r, "expected panic from nil *ChannelMeta promoted field write")
		}()
		info := &relaycommon.RelayInfo{}
		require.Nil(t, info.ChannelMeta)
		info.ChannelBaseUrl = "https://x" // nil dereference: info.ChannelMeta.ChannelBaseUrl
	})

	// -------------------------------------------------------------------------
	// full_branch_executes verifies the entire if-block (GetChannelById →
	// ch.Status check → GetNextEnabledKey → all four SetContextKey calls →
	// closing brace) without panicking, even when info.ChannelMeta is nil.
	//
	// To make GetChannelById succeed we insert a real Channel record, and to
	// make GetNextEnabledKey return a key without entering multi-key mode we
	// set Channel.Key to a non-empty string and leave IsMultiKey=false
	// (GetNextEnabledKey returns channel.Key directly in that case, line 202).
	// -------------------------------------------------------------------------
	t.Run("full_branch_executes_without_panic", func(t *testing.T) {
		const (
			userID        = 42
			taskChannelID = 7  // channel used for the original task
			ctxChannelID  = 99 // channel currently "selected" in context (different → branch entered)
			taskPublicID  = "task_fullbranch"
			channelKey    = "test-api-key"
		)

		// Insert the channel that the original task used (id=7, enabled, single-key).
		baseURL := "https://test-vertex.example.com"
		ch := &model.Channel{
			Id:      taskChannelID,
			Type:    14, // VertexAI
			Key:     channelKey,
			Status:  common.ChannelStatusEnabled,
			Name:    "test-channel",
			BaseURL: &baseURL,
		}
		require.NoError(t, model.DB.Create(ch).Error)

		// Insert the task referencing that channel.
		require.NoError(t, model.DB.Create(&model.Task{
			TaskID:    taskPublicID,
			UserId:    userID,
			ChannelId: taskChannelID,
			Status:    model.TaskStatusSuccess,
			Platform:  constant.TaskPlatform("14"),
		}).Error)

		// Context carries ctxChannelID=99, ensuring originTask.ChannelId(7) !=
		// currentChannelId(99) so the if-branch is entered.
		c := ginRemixCtx(taskPublicID, ctxChannelID)

		// Track which SetContextKey calls were made by reading context after.
		info := &relaycommon.RelayInfo{}
		info.UserId = userID
		info.TaskRelayInfo = &relaycommon.TaskRelayInfo{}
		require.Nil(t, info.ChannelMeta, "pre-condition: ChannelMeta must be nil")

		taskErr := ResolveOriginTask(c, info)

		// The function must succeed with no error and no panic.
		require.Nil(t, taskErr, fmt.Sprintf("expected no error, got: %v", taskErr))

		// Verify all four SetContextKey calls executed by reading back the values.
		assert.Equal(t, channelKey, common.GetContextKeyString(c, constant.ContextKeyChannelKey),
			"ContextKeyChannelKey must be set to the channel's key")
		assert.Equal(t, 14, common.GetContextKeyInt(c, constant.ContextKeyChannelType),
			"ContextKeyChannelType must be set to channel.Type")
		assert.Equal(t, taskChannelID, common.GetContextKeyInt(c, constant.ContextKeyChannelId),
			"ContextKeyChannelId must be updated to originTask.ChannelId")
		// ContextKeyChannelBaseUrl: set to ch.GetBaseURL() = the explicit baseURL above.
		assert.Equal(t, baseURL, common.GetContextKeyString(c, constant.ContextKeyChannelBaseUrl),
			"ContextKeyChannelBaseUrl must be set to ch.GetBaseURL()")

		// info.ChannelMeta must still be nil — we intentionally never wrote to it.
		assert.Nil(t, info.ChannelMeta,
			"ChannelMeta must remain nil; only context keys are written in ResolveOriginTask")

		// info.LockedChannel must point to the found channel.
		lockedCh, ok := info.LockedChannel.(*model.Channel)
		require.True(t, ok && lockedCh != nil, "LockedChannel must be set to the found channel")
		assert.Equal(t, taskChannelID, lockedCh.Id)
	})
}
