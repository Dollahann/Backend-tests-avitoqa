package advertisementPhotos

import (
	"net/http"
	"strings"
	"testing"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
)

func HttpGetAdvertisementPhoto(t *testing.T, token, advId string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Get(strings.ReplaceAll(path.AdvertisementsPhotosPath, "{id}", advId)).
		ContentType("application/json").
		Expect(t).
		Status(http.StatusOK).
		End().Response
}
