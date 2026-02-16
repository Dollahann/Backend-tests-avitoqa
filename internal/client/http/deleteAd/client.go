package deleteAd

import (
	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
	"net/http"
	"testing"
)

func HttpDeleteAdvertisement(t *testing.T, id, token string) *http.Response {
	return apiRunner.GetRunner().Auth(token).Create().Delete(path.DeleteAd).
		ContentType("application/json").
		Query("id", id).
		Expect(t).
		End().Response
}
