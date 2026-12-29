package response

import (
	"Noviterra/server/app/thirdparty/thirdpartyrpc/types/thirdparty"
	"Noviterra/server/pkg/infra/gaodeweb"
	"Noviterra/server/pkg/shared/errcode"
)

type ThirdpartResponse struct{}

func NewThirdpartResponse() *ThirdpartResponse { return &ThirdpartResponse{} }

func (tr *ThirdpartResponse) SuccessGetWeatherInfoResponse(province, city string,
	forecasts []gaodeweb.WeatherForecast) (*thirdparty.GetWeatherInfoResponse, error) {
	resp := &thirdparty.GetWeatherInfoResponse{
		Resp:     &thirdparty.Response{Message: "天气查询成功！", Code: errcode.Success, Status: errcode.RequestSuccess},
		Province: province,
		City:     city,
	}
	for _, f := range forecasts {
		resp.Weathers = append(resp.Weathers, &thirdparty.WeatherInfo{
			Date:         f.Date,
			Week:         f.Week,
			Dayweather:   f.DayWeather,
			Daytemp:      f.DayTemp,
			Daywind:      f.DayWind,
			Daypower:     f.DayPower,
			Nightweather: f.NightWeather,
			Nighttemp:    f.NightTemp,
			Nightwind:    f.NightWind,
			Nightpower:   f.NightPower,
		})
	}
	return resp, nil
}

func (tr *ThirdpartResponse) FailGetWeatherInfoResponse(msg string,
	status int32, code int64) (*thirdparty.GetWeatherInfoResponse, error) {
	return &thirdparty.GetWeatherInfoResponse{Resp: &thirdparty.Response{Message: msg, Status: status, Code: code}}, nil
}
