package createAdvertisement

import (
	"api-tests-template/internal/managers/advertisement"
	"api-tests-template/internal/managers/deleteAd"
	"api-tests-template/internal/utils"
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"github.com/tidwall/gjson"

	Auth "api-tests-template/internal/managers/auth"
	AuthModels "api-tests-template/internal/managers/auth/models"
	CreateAd "api-tests-template/internal/managers/createAd"
	Photos "api-tests-template/internal/managers/photos"
	base "api-tests-template/tests"
)

type TestSuite struct {
	suite.Suite
	loginData AuthModels.LoginOkResponse
}

func TestSuiteRun(t *testing.T) {
	suite.Run(t, &TestSuite{})
}

func (s *TestSuite) SetupSuite() {
	base.SetupSuite()

	base.Precondition("Авторизация пользователя с кредами из переменных окружения и получение его параметров")
	s.loginData = Auth.Login(s.T(), os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))
}

func (s *TestSuite) TearDownTest() {
	base.TearDownSuite()
}

func (s *TestSuite) TestCreateAdvertisementPositive() {
	var createdAdBody string
	var createdID string
	var createdTitle string

	s.Run("Создаём новое объявление", func() {
		createdAdBody = CreateAd.CreateAdPositive(s.T(), s.loginData.Token, http.StatusCreated)

		createdID = gjson.Get(createdAdBody, "id").String()
		require.NotEmpty(s.T(), createdID, "в ответе должен быть id созданного объявления")
		createdTitle = gjson.Get(createdAdBody, "title").String()
		require.NotEmpty(s.T(), createdTitle, "в ответе должен быть title созданного объявления")
	})

	s.Run("Проверяем, что объявление доступно через GET /advertisement", func() {
		gotByIdAdBody := advertisement.GetAdvertisementByID(s.T(), createdID, http.StatusOK)
		require.Equal(s.T(), createdID, gjson.Get(gotByIdAdBody, "id").String())
	})

	s.Run("Проверяем, что объявление доступно в глобальном поиске по названию", func() {
		searchBody := advertisement.GetAdvertisementsByTitle(s.T(), createdTitle, http.StatusOK)
		require.True(s.T(), gjson.Get(searchBody, "items").IsArray(), "не возвращается массив объявлений")
		found := false
		gjson.Get(searchBody, "items").ForEach(func(_, v gjson.Result) bool {
			if v.Get("id").String() == createdID {
				require.Equal(s.T(), createdTitle, v.Get("title").String(), "title не совпадает")
				found = true
				return false
			}
			return true
		})
		require.True(s.T(), found, "созданное объявление (id=%s) не найдено в глобальном поиске", createdID)
	})

	s.Run("Проверяем, что фото доступно через GET /advertisements/{id}/photos", func() {
		photosBody := Photos.GetAdPhotos(s.T(), createdID, s.loginData.Token, http.StatusOK)
		require.True(s.T(), gjson.Parse(photosBody).IsArray(), "не возвращается массив фотографий")
		require.GreaterOrEqual(s.T(), int(gjson.Get(photosBody, "#").Int()), 1, "не вернулось ни одно фото")
		require.NotEmpty(s.T(), gjson.Get(photosBody, "0.id").String(), "id у фото должен быть заполнен")
		require.NotEmpty(s.T(), gjson.Get(photosBody, "0.url").String(), "url у фото должен быть заполнен")
	})

	s.Run("Удаляем созданное объявление", func() {
		s.T().Cleanup(func() {
			deleteAd.DeleteAdvertisement(s.T(), createdID, s.loginData.Token, http.StatusNoContent)
		})
	})
}

func (s *TestSuite) TestCreateAdvertisementIncorrectToken() {
	var createdAdBody string
	s.Run("Получаем список собственных объявлений с неправильным авторизационным токеном", func() {
		createdAdBody = CreateAd.CreateAdPositive(s.T(), "incorrect_token", http.StatusUnauthorized)
	})

	s.Run("Проверяем, что показывается правильная ошибка", func() {
		require.Equal(s.T(), "unauthorized", gjson.Get(createdAdBody, "error").String(),
			"Некорректное значение error параметра")
		require.Equal(s.T(), "Invalid or expired token", gjson.Get(createdAdBody, "message").String(),
			"Некорректное значение message параметра")
	})
}

func (s *TestSuite) TestCreateAdvertisementNegative_MissingRequiredFields() {
	s.Run("Создание без title -> 400", func() {
		body := CreateAd.CreateAdMissingTitle(s.T(), s.loginData.Token, http.StatusBadRequest)
		utils.RequireBadRequestHasMessage(s.T(), body, "title")
	})

	s.Run("Создание без description -> 400", func() {
		body := CreateAd.CreateAdMissingDescription(s.T(), s.loginData.Token, http.StatusBadRequest)
		utils.RequireBadRequestHasMessage(s.T(), body, "description")
	})

	s.Run("Создание без photos -> 400", func() {
		body := CreateAd.CreateAdMissingPhotos(s.T(), s.loginData.Token, http.StatusBadRequest)
		utils.RequireBadRequestHasMessage(s.T(), body, "photo")
	})
}
