package createAd

import (
	AdGenerator "api-tests-template/internal/helpers/ad-generator"
	createAdModels "api-tests-template/internal/managers/createAd/models"
	"io"
	"testing"

	"api-tests-template/internal/client/http/createAd"

	"github.com/stretchr/testify/require"
)

func CreateAdPositive(t *testing.T, token string, expectedStatusCode int) string {
	request := AdGenerator.NewRandomCreateAdRequest()
	require.NotEmpty(t, request.Title, "Требуется заголовок")
	require.NotEmpty(t, request.Description, "Требуется описание")
	require.GreaterOrEqual(t, len(request.Photos), 1, "Необходимо хотя бы одно фото для объявления")
	require.LessOrEqual(t, len(request.Photos), 3, "Можно добавить не более трёх фото для объявления")
	createAdRawResponse := createAd.HttpCreateAdvertisement(t, request, token)
	require.Equalf(t, expectedStatusCode, createAdRawResponse.StatusCode,
		"HTTP status code должен быть %d", expectedStatusCode)
	createAdPositiveResponse, errResponse := io.ReadAll(createAdRawResponse.Body)
	require.NoError(t, errResponse)
	return string(createAdPositiveResponse)
}

// базовый негативный генератор, используется в последующих методах
func createAdNegative(t *testing.T, token string, req createAdModels.CreateAdRequest, expectedStatusCode int) string {
	resp := createAd.HttpCreateAdvertisement(t, req, token)
	require.Equalf(t, expectedStatusCode, resp.StatusCode, "HTTP status code должен быть %d", expectedStatusCode)

	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return string(b)
}

func CreateAdMissingTitle(t *testing.T, token string, expectedStatusCode int) string {
	req := AdGenerator.NewCreateAdRequestMissingTitle()
	return createAdNegative(t, token, req, expectedStatusCode)
}

func CreateAdMissingDescription(t *testing.T, token string, expectedStatusCode int) string {
	req := AdGenerator.NewCreateAdRequestMissingDescription()
	return createAdNegative(t, token, req, expectedStatusCode)
}

func CreateAdMissingPhotos(t *testing.T, token string, expectedStatusCode int) string {
	req := AdGenerator.NewCreateAdRequestMissingPhotos()
	return createAdNegative(t, token, req, expectedStatusCode)
}

func CreateAdInvalidTitleSpaces(t *testing.T, token string, expectedStatusCode int) string {
	req := AdGenerator.NewCreateAdRequestInvalidTitleSpaces()
	return createAdNegative(t, token, req, expectedStatusCode)
}

func CreateAdInvalidDescriptionSpaces(t *testing.T, token string, expectedStatusCode int) string {
	req := AdGenerator.NewCreateAdRequestInvalidDescriptionSpaces()
	return createAdNegative(t, token, req, expectedStatusCode)
}
