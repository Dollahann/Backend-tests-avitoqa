package advertisement

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"api-tests-template/internal/managers/advertisement"
	advModels "api-tests-template/internal/managers/advertisement/models"
	advList "api-tests-template/internal/managers/advertisements"
	advListModels "api-tests-template/internal/managers/advertisements/models"
	"api-tests-template/internal/managers/auth"
	"api-tests-template/internal/managers/auth/models"
	"api-tests-template/internal/utils"
	base "api-tests-template/tests"
)

type TestSuite struct {
	suite.Suite
	loginData      models.LoginOkResponse
	currentDirName string

	advExpectedParams map[string]string
	advPhotos         []string
}

const (
	invalidRequestError         = "invalid_request"
	invalidRequestErrorAssert   = "Неправильная ошибка"
	invalidRequestMessageAssert = "Неправильное сообщение об ошибке"
)

func TestSuiteRun(t *testing.T) {
	suite.Run(t, &TestSuite{})
}

func (s *TestSuite) SetupSuite() {
	base.SetupSuite()

	base.Precondition("Сохраняем текущую директорию, чтобы потом передавать фотографии")
	var err error
	s.currentDirName, err = os.Getwd()
	if err != nil {
		require.Fail(s.T(), "невозможно получить текущую директорию")
	}

	base.Precondition("Создаем параметры объявления")
	var randomString = utils.RandomString(8)
	s.advExpectedParams = map[string]string{
		"title":       "title_" + randomString,
		"description": "description_" + randomString,
		"price":       "1717",
		"quantity":    "5",
	}
	s.advPhotos = []string{
		fmt.Sprintf("%s%cimages%cadvertisementImage1.jpeg", s.currentDirName, os.PathSeparator, os.PathSeparator),
		fmt.Sprintf("%s%cimages%cadvertisementImage2.jpeg", s.currentDirName, os.PathSeparator, os.PathSeparator),
		fmt.Sprintf("%s%cimages%cadvertisementImage3.jpeg", s.currentDirName, os.PathSeparator, os.PathSeparator),
	}

	base.Precondition("Авторизация пользователя с кредами из переменных окружения и получение его параметров")
	s.loginData = auth.Login(s.T(), os.Getenv("TEST_LOGIN"), os.Getenv("TEST_PASSWORD"))
}

func (s *TestSuite) TearDownTest() {
	base.TearDownSuite()
}

// Positive: Проверяем получение собственных объявлений в профиле
func (s *TestSuite) TestPostAdvertisementsPositive() {
	var advCreateResponse advModels.Advertisement
	s.Run("Создаем объявление", func() {
		advCreateResponse = advertisement.CreateAdvertisement(s.T(), s.loginData.Token, s.advExpectedParams, s.advPhotos)
	})

	s.Run("Проверяем, что созданное объявление имеет правильные параметры", func() {
		require.Equal(s.T(), s.advExpectedParams["title"], advCreateResponse.Title, "title не совпадает")
		require.Equal(s.T(), s.advExpectedParams["description"], advCreateResponse.Description, "description не совпадает")
		require.Equal(s.T(), s.advExpectedParams["price"], strconv.Itoa(advCreateResponse.Price), "price не совпадает")
		require.Equal(s.T(), s.advExpectedParams["quantity"], strconv.Itoa(advCreateResponse.Quantity), "quantity не совпадает")
		require.Len(s.T(), advCreateResponse.Photos, 3, "загружены не все фотографии")
	})

	var advertisementGet advModels.Advertisement
	s.Run("Получаем объявление по ID", func() {
		advertisementGet = advertisement.GetAdvertisement(s.T(), s.loginData.Token, advCreateResponse.Id)
	})

	s.Run("Проверяем, вернулся то же объявление, что и при создании", func() {
		advertisementGetWithoutUser := advertisementGet
		advertisementGetWithoutUser.User = models.User{}
		require.Equal(s.T(), advCreateResponse, advertisementGetWithoutUser, "объекты объявлений не совпадают")
	})

	var advertisementPhotos []advModels.Photo
	s.Run("Получаем список фотографий по объявлениям", func() {
		advertisementPhotos = advertisement.GetAdvertisementPhotos(s.T(), s.loginData.Token, advCreateResponse.Id)
	})

	s.Run("Проверяем, что нам приходят те же фотографии, что и в объявлении", func() {
		require.Len(s.T(), advertisementPhotos, 3, "загружены не все фотографии")
		for index, advPhoto := range advCreateResponse.Photos {
			require.Equal(s.T(), advPhoto, advertisementPhotos[index], "объекты фотографий не совпадают")
		}
	})

	var advertisementsList advListModels.AdvertisementsList
	s.Run("Получаем список объявлений по полному названию", func() {
		advertisementsList = advList.GetAdvertisementsList(s.T(), s.loginData.Token, advCreateResponse.Title)
	})

	s.Run("Проверяем, что в поиске вернулось ранее добавленное объявление", func() {
		require.Len(s.T(), advertisementsList.Items, 1, "Количество найденных объявлений не равно 1")
		require.Equal(s.T(), advertisementGet, advertisementsList.Items[0], "Вернулось другое объявление")
	})
}

// Negative: Проверяем ошибку при создании объявления без заголовка
func (s *TestSuite) TestPostAdvertisementsNoTitleNegative() {
	var advCreateResponse advModels.CreateAdvertisementError
	s.Run("Создаем объявление с отсутствующим title параметром", func() {
		params := maps.Clone(s.advExpectedParams)
		delete(params, "title") // Удаляем title из ожидаемых параметров

		advCreateResponse = advertisement.CreateAdvertisementError(s.T(), s.loginData.Token, params, s.advPhotos)
	})

	s.Run("Проверяем ошибку", func() {
		require.Equal(s.T(), invalidRequestError, advCreateResponse.Error, invalidRequestErrorAssert)
		require.Equal(s.T(), "title is required", advCreateResponse.Message, invalidRequestMessageAssert)
	})
}

// Negative: Проверяем ошибку при создании объявления без описания
func (s *TestSuite) TestPostAdvertisementsNoDescriptionNegative() {
	var advCreateResponse advModels.CreateAdvertisementError
	s.Run("Создаем объявление с отсутствующим description параметром", func() {
		params := maps.Clone(s.advExpectedParams)
		delete(params, "description") // Удаляем title из ожидаемых параметров

		advCreateResponse = advertisement.CreateAdvertisementError(s.T(), s.loginData.Token, params, s.advPhotos)
	})

	s.Run("Проверяем ошибку", func() {
		require.Equal(s.T(), invalidRequestError, advCreateResponse.Error, invalidRequestErrorAssert)
		require.Equal(s.T(), "description is required", advCreateResponse.Message, invalidRequestMessageAssert)
	})
}

// Negative: Проверяем ошибку при создании объявления без фото
func (s *TestSuite) TestPostAdvertisementsNoPhotosNegative() {
	var advCreateResponse advModels.CreateAdvertisementError
	s.Run("Создаем объявление с отсутствующим photos параметром", func() {
		advCreateResponse = advertisement.CreateAdvertisementError(s.T(), s.loginData.Token, s.advExpectedParams, []string{})
	})

	s.Run("Проверяем ошибку", func() {
		require.Equal(s.T(), invalidRequestError, advCreateResponse.Error, invalidRequestErrorAssert)
		require.Equal(s.T(), "at least 1 photo is required", advCreateResponse.Message, invalidRequestMessageAssert)
	})
}

// Negative: Проверяем ошибку при создании объявления с более чем 3-мя фотографиями
func (s *TestSuite) TestPostAdvertisementsIncorrectPhotosAmountNegative() {
	var advCreateResponse advModels.CreateAdvertisementError
	s.Run("Создаем объявление с большим количеством (>3) фотографий", func() {
		incorrectPhotosAmount := slices.Clone(s.advPhotos)
		// Добавляем 4-ую фотографию
		incorrectPhotosAmount = append(incorrectPhotosAmount,
			fmt.Sprintf("%s%cimages%cadvertisementImage1.jpeg", s.currentDirName, os.PathSeparator, os.PathSeparator))

		advCreateResponse = advertisement.CreateAdvertisementError(s.T(), s.loginData.Token, s.advExpectedParams, incorrectPhotosAmount)
	})

	s.Run("Проверяем ошибку", func() {
		require.Equal(s.T(), invalidRequestError, advCreateResponse.Error, invalidRequestErrorAssert)
		require.Equal(s.T(), "maximum 3 photos allowed", advCreateResponse.Message, invalidRequestMessageAssert)
	})
}

// Negative: Проверяем ошибку при создании объявления c длинным title
func (s *TestSuite) TestPostAdvertisementsLongTitleNegative() {
	var advCreateResponse advModels.CreateAdvertisementError
	s.Run("Создаем объявление с длинным title параметром", func() {
		params := maps.Clone(s.advExpectedParams)
		params["title"] = utils.RandomString(256)

		advCreateResponse = advertisement.CreateAdvertisementError(s.T(), s.loginData.Token, params, s.advPhotos)
	})

	s.Run("Проверяем ошибку", func() {
		require.Equal(s.T(), invalidRequestError, advCreateResponse.Error, invalidRequestErrorAssert)
		require.Equal(s.T(), "title must not exceed 255 characters", advCreateResponse.Message, invalidRequestMessageAssert)
	})
}

// Negative: Проверяем ошибку при создании объявления со строкой для цены
func (s *TestSuite) TestPostAdvertisementsStringPriceNegative() {
	var advCreateResponse advModels.CreateAdvertisementError
	s.Run("Создаем объявление со строкой в качестве цены", func() {
		params := maps.Clone(s.advExpectedParams)
		params["price"] = "price"

		advCreateResponse = advertisement.CreateAdvertisementError(s.T(), s.loginData.Token, params, s.advPhotos)
	})

	s.Run("Проверяем ошибку", func() {
		require.Equal(s.T(), invalidRequestError, advCreateResponse.Error, invalidRequestErrorAssert)
		require.Equal(s.T(), "invalid price format", advCreateResponse.Message, invalidRequestMessageAssert)
	})
}

// Negative: Проверяем ошибку при создании объявления со строкой для количества
func (s *TestSuite) TestPostAdvertisementsStringQuantityNegative() {
	var advCreateResponse advModels.CreateAdvertisementError
	s.Run("Создаем объявление со строкой в качестве количества", func() {
		params := maps.Clone(s.advExpectedParams)
		params["quantity"] = "quantity"

		advCreateResponse = advertisement.CreateAdvertisementError(s.T(), s.loginData.Token, params, s.advPhotos)
	})

	s.Run("Проверяем ошибку", func() {
		require.Equal(s.T(), invalidRequestError, advCreateResponse.Error, invalidRequestErrorAssert)
		require.Equal(s.T(), "invalid quantity format", advCreateResponse.Message, invalidRequestMessageAssert)
	})
}

// Negative: Проверяем ошибку при создании объявления с некорректным файлом для фотографии
func (s *TestSuite) TestPostAdvertisementsIncorrectImageNegative() {
	var advCreateResponse advModels.CreateAdvertisementError
	s.Run("Создаем объявление с некорректным файлом фотографии", func() {
		incorrectPhotos := []string{
			fmt.Sprintf("%s%cimages%cincorrectImage.txt", s.currentDirName, os.PathSeparator, os.PathSeparator),
		}
		advCreateResponse = advertisement.CreateAdvertisementError500(s.T(), s.loginData.Token, s.advExpectedParams, incorrectPhotos)
	})

	s.Run("Проверяем ошибку", func() {
		require.Equal(s.T(), "internal_error", advCreateResponse.Error, invalidRequestErrorAssert)
		require.Equal(s.T(), "Failed to create advertisement with photos", advCreateResponse.Message, invalidRequestMessageAssert)
	})
}

// Negative: Проверяем ошибку при создании объявления без токена авторизации
func (s *TestSuite) TestPostAdvertisementsNoAuthorizationTokenNegative() {
	var advCreateResponse advModels.CreateAdvertisementError
	s.Run("Создаем объявление без токена авторизации", func() {
		advCreateResponse = advertisement.CreateAdvertisementErrorUnauthorized(s.T(), s.advExpectedParams, s.advPhotos)
	})

	s.Run("Проверяем ошибку", func() {
		require.Equal(s.T(), "unauthorized", advCreateResponse.Error, invalidRequestErrorAssert)
		require.Equal(s.T(), "Invalid or expired token", advCreateResponse.Message, invalidRequestMessageAssert)
	})
}
