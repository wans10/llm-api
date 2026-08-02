package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestIssueAccessTokenWithTTL(t *testing.T) {
	identity := AuthIdentity{
		UserID:          100,
		SessionID:       "test-session-id-123",
		UserAuthVersion: 1,
		SessionVersion:  1,
	}

	// 1. 测试自定义 30 天 TTL 签发
	longLivedTTL := 30 * 24 * time.Hour
	token, expiresAt, err := IssueAccessTokenWithTTL(identity, longLivedTTL)
	require.NoError(t, err)
	require.NotEmpty(t, token)
	require.True(t, expiresAt > time.Now().Unix()+int64(29*24*3600))

	// 2. 测试签发出的 Token 能够成功解包出合法的 AuthIdentity
	parsedIdentity, err := ParseAccessToken(token)
	require.NoError(t, err)
	require.Equal(t, identity.UserID, parsedIdentity.UserID)
	require.Equal(t, identity.SessionID, parsedIdentity.SessionID)
	require.Equal(t, identity.UserAuthVersion, parsedIdentity.UserAuthVersion)
	require.Equal(t, identity.SessionVersion, parsedIdentity.SessionVersion)
}

func TestLongLivedTokenUsesRealIdentityFields(t *testing.T) {
	// 验证 AuthBundle 中的 Identity 保存了真实的 UserID, SessionID, UserAuthVersion, SessionVersion
	bundle := &AuthBundle{
		Identity: AuthIdentity{
			UserID:          42,
			SessionID:       "sess_abc123",
			UserAuthVersion: 5,
			SessionVersion:  3, // 模拟递增过的真实 SessionVersion
		},
	}

	longLivedToken, expiresAt, err := IssueAccessTokenWithTTL(bundle.Identity, LoginSessionTTL)
	require.NoError(t, err)
	require.NotEmpty(t, longLivedToken)
	require.True(t, expiresAt > time.Now().Unix()+int64(29*24*3600))

	parsed, err := ParseAccessToken(longLivedToken)
	require.NoError(t, err)
	require.Equal(t, 42, parsed.UserID)
	require.Equal(t, "sess_abc123", parsed.SessionID)
	require.Equal(t, int64(5), parsed.UserAuthVersion)
	require.Equal(t, int64(3), parsed.SessionVersion)
}
