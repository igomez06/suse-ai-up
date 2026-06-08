package handlers

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestGitHubUserInfoUnmarshalNumericID(t *testing.T) {
	payload := []byte(`{"id":123456789,"login":"octocat","name":"The Octocat","email":"octocat@example.com"}`)

	var userInfo GitHubUserInfo
	if err := json.Unmarshal(payload, &userInfo); err != nil {
		t.Fatalf("expected GitHub user info to decode, got error: %v", err)
	}

	if got := fmt.Sprintf("%d", userInfo.ID); got != "123456789" {
		t.Fatalf("expected stringified GitHub ID 123456789, got %s", got)
	}
}