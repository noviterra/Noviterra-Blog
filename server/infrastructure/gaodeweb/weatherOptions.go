package gaodeweb

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"time"
)

type AmapWeatherResp struct {
	Status string `json:"status"`
	Info   string `json:"info"`
	//lives  []struct {}  // 实际天气实际信息
	Forecasts []struct { // 预报天气数据信息
		City       string `json:"city"`
		Adcode     string `json:"adcode"`
		Province   string `json:"province"`
		ReportTime string `json:"reporttime"`
		Casts      []struct {
			Date         string `json:"date"`
			Week         string `json:"week"`
			DayWeather   string `json:"dayweather"`
			NightWeather string `json:"nightweather"`
			DayTemp      string `json:"daytemp"`
			NightTemp    string `json:"nighttemp"`
			DayWind      string `json:"daywind"`
			NightWind    string `json:"nightwind"`
			DayPower     string `json:"daypower"`
			NightPower   string `json:"nightpower"`
		} `json:"casts"`
	} `json:"forecasts"`
}

func (g *GaodeClient) GetAddressWeather(province, city string) (AmapWeatherResp, error) {
	// 优先使用城市位置进行查询
	queryAddress := city
	if queryAddress == "" {
		queryAddress = province
	}
	if queryAddress == "" {
		return AmapWeatherResp{}, errors.New("省份和城市都为空！")
	}

	// 构建请求
	requestURL := fmt.Sprintf(
		"https://restapi.amap.com/v3/weather/weatherInfo?key=%s&city=%s&extensions=all",
		url.QueryEscape(g.cfg.Key),
		url.QueryEscape(queryAddress),
	)

	// HTTP请求
	resp, err := g.httpClient.Get(requestURL)
	if err != nil {
		return AmapWeatherResp{}, fmt.Errorf("请求天气信息失败： %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return AmapWeatherResp{}, fmt.Errorf("读取天气 API 返回的数据失败：%w", err)
	}

	// 解析请求
	var weatherInfo AmapWeatherResp
	if err = json.Unmarshal(body, &weatherInfo); err != nil {
		return AmapWeatherResp{}, fmt.Errorf("天气 API 数据解析失败： %w, body: %s",
			err, string(body))
	}

	// 检查业务状态
	if weatherInfo.Status != "1" {
		return AmapWeatherResp{}, fmt.Errorf("天气 API 业务失败：%s", weatherInfo.Info)
	}
	if len(weatherInfo.Forecasts) == 0 {
		return AmapWeatherResp{}, errors.New("天气 API 返回的数据为空！")
	}

	return weatherInfo, nil
}

var chinaLocation = time.FixedZone("CST", 8*60*60)

func ChinaTime(t time.Time) time.Time { return t.In(chinaLocation) }

type WeatherForecast struct {
	Date         string
	Week         string
	DayWeather   string
	DayTemp      string
	DayWind      string
	DayPower     string
	NightWeather string
	NightTemp    string
	NightWind    string
	NightPower   string
}

// ForecastDays 按日期取今天起连续三天的预报。
func ForecastDays(forecasts []WeatherForecast, now time.Time) ([]WeatherForecast, error) {
	today := ChinaTime(now)
	byDate := make(map[string]WeatherForecast, len(forecasts))
	for _, forecast := range forecasts {
		byDate[forecast.Date] = forecast
	}
	days := make([]WeatherForecast, 0, 3)
	for i := 0; i < 3; i++ {
		date := today.AddDate(0, 0, i).Format("2006-01-02")
		forecast, ok := byDate[date]
		if !ok {
			return nil, fmt.Errorf("天气预报缺少日期 %s", date)
		}
		days = append(days, forecast)
	}
	return days, nil
}

func (r AmapWeatherResp) ForecastsForCity() []WeatherForecast {
	var forecasts []WeatherForecast
	for _, item := range r.Forecasts {
		for _, cast := range item.Casts {
			forecasts = append(forecasts, WeatherForecast{
				Date: cast.Date, Week: cast.Week, DayWeather: cast.DayWeather,
				DayTemp: cast.DayTemp, DayWind: cast.DayWind, DayPower: cast.DayPower,
				NightWeather: cast.NightWeather, NightTemp: cast.NightTemp,
				NightWind: cast.NightWind, NightPower: cast.NightPower,
			})
		}
	}
	return forecasts
}
