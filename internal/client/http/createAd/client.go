package createAd

import (
	createAdModels "api-tests-template/internal/managers/createAd/models"
	"fmt"
	"net/http"
	"testing"

	"api-tests-template/internal/constants/path"
	apiRunner "api-tests-template/internal/helpers/api-runner"

	"github.com/stretchr/testify/require"
)

func HttpCreateAdvertisement(t *testing.T, request createAdModels.CreateAdRequest, token string) *http.Response {
	r := apiRunner.GetRunner().Auth(token).Create().Post(path.CreateAdPath).
		MultipartFormData("title", request.Title).
		MultipartFormData("description", request.Description)
	if request.Price != 0 {
		r = r.MultipartFormData("price", fmt.Sprintf("%v", request.Price))
	}
	if request.Quantity != 0 {
		r = r.MultipartFormData("quantity", fmt.Sprintf("%d", request.Quantity))
	}
	for _, p := range request.Photos {
		require.NotEmpty(t, p, "путь до файла пустой")
		require.FileExists(t, request.Photos[0], "фото не найдено по пути: %s", request.Photos[0])
		r = r.MultipartFile("photos", p)
	}
	result := r.Expect(t).End()
	return result.Response
}
