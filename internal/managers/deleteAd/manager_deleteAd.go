package deleteAd

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	DeleteAd "api-tests-template/internal/client/http/deleteAd"
)

func DeleteAdvertisement(t *testing.T, id, token string, expectedStatusCode int) string {
	resp := DeleteAd.HttpDeleteAdvertisement(t, id, token)
	require.Equalf(t, expectedStatusCode, resp.StatusCode, "HTTP status code должен быть %d", expectedStatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return string(body)
}
