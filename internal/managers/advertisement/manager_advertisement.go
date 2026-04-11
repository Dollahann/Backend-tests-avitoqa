package advertisement

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"api-tests-template/internal/client/http/advertisement"
	"api-tests-template/internal/managers/advertisement/models"
)

func CreateAdvertisement(t *testing.T, token string, advParams map[string]string, photos []string) models.Advertisement {
	createAdvRawResponse := advertisement.HttpPostAdvertisement(t, http.StatusCreated, token, advParams, photos)

	respArray, errResponse := io.ReadAll(createAdvRawResponse.Body)
	require.NoError(t, errResponse)

	adCreateResponse := models.Advertisement{}
	err := json.Unmarshal(respArray, &adCreateResponse)
	require.NoError(t, err)

	return adCreateResponse
}

func CreateAdvertisementErrorWithStatusCode(t *testing.T, statusCode int, token string, advParams map[string]string, photos []string) models.CreateAdvertisementError {
	createAdvRawResponse := advertisement.HttpPostAdvertisement(t, statusCode, token, advParams, photos)

	respArray, errResponse := io.ReadAll(createAdvRawResponse.Body)
	require.NoError(t, errResponse)

	adCreateResponse := models.CreateAdvertisementError{}
	err := json.Unmarshal(respArray, &adCreateResponse)
	require.NoError(t, err)

	return adCreateResponse
}

func CreateAdvertisementError(t *testing.T, token string, advParams map[string]string, photos []string) models.CreateAdvertisementError {
	return CreateAdvertisementErrorWithStatusCode(t, http.StatusBadRequest, token, advParams, photos)
}

func CreateAdvertisementError500(t *testing.T, token string, advParams map[string]string, photos []string) models.CreateAdvertisementError {
	return CreateAdvertisementErrorWithStatusCode(t, http.StatusInternalServerError, token, advParams, photos)
}

func CreateAdvertisementErrorUnauthorized(t *testing.T, advParams map[string]string, photos []string) models.CreateAdvertisementError {
	return CreateAdvertisementErrorWithStatusCode(t, http.StatusUnauthorized, "incorrect_token", advParams, photos)
}

func GetAdvertisement(t *testing.T, token, advId string) models.Advertisement {
	getAdvRawResponse := advertisement.HttpGetAdvertisement(t, token, advId)

	respArray, errResponse := io.ReadAll(getAdvRawResponse.Body)
	require.NoError(t, errResponse)

	adGetResponse := models.Advertisement{}
	err := json.Unmarshal(respArray, &adGetResponse)
	require.NoError(t, err)

	return adGetResponse
}
