package photos

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	GetPhotos "api-tests-template/internal/client/http/getPhotos"
)

func GetAdPhotos(t *testing.T, id, token string, expectedStatusCode int) string {
	t.Helper()

	resp := GetPhotos.HttpGetPhotos(t, id, token)
	require.Equalf(t, expectedStatusCode, resp.StatusCode, "HTTP status code должен быть %d", expectedStatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return string(body)
}
