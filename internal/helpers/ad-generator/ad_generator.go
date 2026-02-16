package ad_generator

//Генератор рандомных уникальных объявлений (валидных и невалидных)
import (
	createAdModels "api-tests-template/internal/managers/createAd/models"
	"api-tests-template/internal/utils"
	"math/rand"
	"time"
)

const testImagePath = "E:/Projects/api-tests-homework-v2-Dollahann/test_resources/test_image.jpg"

func NewRandomCreateAdRequest() createAdModels.CreateAdRequest {
	// #nosec G404 -- math/rand is enough for test data generation
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	return createAdModels.CreateAdRequest{
		Title:       utils.RandomString(12),
		Description: utils.RandomString(32),
		Price:       float64(r.Intn(100) + 1), // 1..100
		Quantity:    r.Intn(100) + 1,          // 1..100
		Photos:      []string{testImagePath},
	}
}

func NewCreateAdRequestMissingTitle() createAdModels.CreateAdRequest {
	req := NewRandomCreateAdRequest()
	req.Title = ""
	return req
}

func NewCreateAdRequestMissingDescription() createAdModels.CreateAdRequest {
	req := NewRandomCreateAdRequest()
	req.Description = ""
	return req
}

func NewCreateAdRequestMissingPhotos() createAdModels.CreateAdRequest {
	req := NewRandomCreateAdRequest()
	req.Photos = nil
	return req
}

// TODO: доработать генерацию некорректных данных (размеры полей title, descr > 1000 символов), добавить тесты на них
func NewCreateAdRequestInvalidTitleSpaces() createAdModels.CreateAdRequest {
	req := NewRandomCreateAdRequest()
	req.Title = "   "
	return req
}

func NewCreateAdRequestInvalidDescriptionSpaces() createAdModels.CreateAdRequest {
	req := NewRandomCreateAdRequest()
	req.Description = "   "
	return req
}

func NewCreateAdRequestInvalidPhotoPath() createAdModels.CreateAdRequest {
	req := NewRandomCreateAdRequest()
	req.Photos = []string{"E:/path/does/not/exist.jpg"}
	return req
}
