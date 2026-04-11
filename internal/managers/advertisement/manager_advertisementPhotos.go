package advertisement

import (
	"encoding/json"
	"io"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/advertisementPhotos"
	"api-tests-template/internal/managers/advertisement/models"
)

func GetAdvertisementPhotos(t *testing.T, token, advId string) []models.Photo {
	getPhotosRawResponse := advertisementPhotos.HttpGetAdvertisementPhoto(t, token, advId)

	respArray, errResponse := io.ReadAll(getPhotosRawResponse.Body)
	require.NoError(t, errResponse)

	var getPhotosResponse []models.Photo
	err := json.Unmarshal(respArray, &getPhotosResponse)
	require.NoError(t, err)

	return getPhotosResponse
}
