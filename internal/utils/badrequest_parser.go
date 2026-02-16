package utils

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

// утилита проверки, что тело ошибки создания объявления содержит хоть какое-то сообщение (message/error)
func RequireBadRequestHasMessage(t *testing.T, errorBody string, expectedSubstrings ...string) {
	trimmed := strings.TrimSpace(errorBody)
	require.NotEmpty(t, trimmed, "тело ошибки не должно быть пустым")
	
	msg := gjson.Get(trimmed, "message").String()
	errCode := gjson.Get(trimmed, "error").String()

	require.NotEmpty(t, errCode, "в ошибке должно быть поле error. body=%s", trimmed)
	require.NotEmpty(t, msg, "в ошибке должно быть поле message. body=%s", trimmed)

	if len(expectedSubstrings) == 0 {
		return
	}

	lower := strings.ToLower(trimmed)

	found := false
	for _, s := range expectedSubstrings {
		if s == "" {
			continue
		}
		if strings.Contains(lower, strings.ToLower(s)) {
			found = true
			break
		}
	}

	require.True(t, found,
		"в ошибке ожидаем одно из: %v. body=%s", expectedSubstrings, trimmed)
}
