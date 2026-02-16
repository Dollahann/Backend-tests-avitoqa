package advertisement

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	GetAd "api-tests-template/internal/client/http/getAd"
)

func GetAdvertisementByID(t *testing.T, id string, expectedStatusCode int) string {
	resp := GetAd.HttpGetAdvertisement(t, id)
	require.Equalf(t, expectedStatusCode, resp.StatusCode, "HTTP status code должен быть %d", expectedStatusCode)
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return string(b)
}
