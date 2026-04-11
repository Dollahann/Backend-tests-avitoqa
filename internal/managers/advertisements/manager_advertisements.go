package advertisement

import (
	"encoding/json"
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/advertisements"
	"api-tests-template/internal/managers/advertisements/models"
)

func GetAdvertisementsList(t *testing.T, token, text string) models.AdvertisementsList {
	getAdvListRawResponse := advertisements.HttpGetAdvertisements(t, token, text)

	respArray, errResponse := io.ReadAll(getAdvListRawResponse.Body)
	require.NoError(t, errResponse)

	advListGetResponse := models.AdvertisementsList{}
	err := json.Unmarshal(respArray, &advListGetResponse)
	require.NoError(t, err)

	return advListGetResponse
}
