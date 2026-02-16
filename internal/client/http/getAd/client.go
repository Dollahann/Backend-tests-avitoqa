package getAd

import (
	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
	"net/http"
	"testing"
)

func HttpGetAdvertisement(t *testing.T, id string) *http.Response {
	return apiRunner.GetRunner().Create().Get(path.GetAdPath).
		ContentType("application/json").
		Query("id", id).
		Expect(t).
		End().Response
}

func HttpGetAdvertisements(t *testing.T, title string) *http.Response {
	return apiRunner.GetRunner().Create().Get(path.GetAdsPath).
		ContentType("application/json").
		Query("search", title).
		Expect(t).
		End().Response
}
