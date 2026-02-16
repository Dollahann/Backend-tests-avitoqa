package advertisement

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	GetAds "api-tests-template/internal/client/http/getAd"
)

func GetAdvertisementsByTitle(t *testing.T, title string, expectedStatusCode int) string {
	resp := GetAds.HttpGetAdvertisements(t, title)
	require.Equalf(t, expectedStatusCode, resp.StatusCode, "HTTP status code должен быть %d", expectedStatusCode)

	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return string(b)
}
