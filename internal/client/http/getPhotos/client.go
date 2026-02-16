package getPhotos

import (
	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"
	"net/http"
	"strings"
	"testing"
)

func HttpGetPhotos(t *testing.T, id, token string) *http.Response {
	endpoint := strings.Replace(path.GetPhotos, "{id}", id, 1)
	return apiRunner.GetRunner().Auth(token).Create().Get(endpoint).
		ContentType("application/json").
		Expect(t).
		End().Response
}
