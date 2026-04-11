package advertisement

import (
	_ "embed"
	"net/http"
	"testing"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
)

func HttpGetAdvertisement(t *testing.T, token, advId string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Get(path.AdvertisementPath).
		Query("id", advId).
		Expect(t).
		Status(http.StatusOK).
		End().Response
}

func HttpPostAdvertisement(t *testing.T, statusCode int, token string, formDataParameters map[string]string, photosPath []string) *http.Response {
	request := apiRunner.GetRunner().Auth(token).Create().Post(path.AdvertisementPath)
	for k, v := range formDataParameters {
		request = request.MultipartFormData(k, v)
	}
	return request.
		MultipartFile("photos", photosPath...).
		Expect(t).
		Status(statusCode).
		End().Response
}
