package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"Noviterra/server/infrastructure/gaodeweb"

	"github.com/redis/go-redis/v9"
)

type ThirdpartyCache struct {
	rdb *redis.Client
}

func NewThirdpartCache(c RedisConfig) *ThirdpartyCache {
	return &ThirdpartyCache{
		rdb: NewRDB(c),
	}
}

type IPLocation struct {
	Province string `json:"province"`
	City     string `json:"city"`
}

// 公开资料只保留用户最近一次登录访问时的省市，不保存用户与 IP 的对应关系。
func (tc *ThirdpartyCache) SetUserLocation(ctx context.Context, userID string, location IPLocation) error {
	data, err := json.Marshal(location)
	if err != nil {
		return err
	}
	return tc.rdb.Set(ctx, "gaode:location:"+userID, data, 24*time.Hour).Err()
}

func (tc *ThirdpartyCache) GetUserLocation(ctx context.Context, userID string) (IPLocation, error) {
	data, err := tc.rdb.Get(ctx, "gaode:location:"+userID).Bytes()
	if errors.Is(err, redis.Nil) {
		return IPLocation{}, nil
	}
	if err != nil {
		return IPLocation{}, err
	}
	var location IPLocation
	err = json.Unmarshal(data, &location)
	return location, err
}

// SetIPInfo ip为键 存储对应的省份与城市
func (tc *ThirdpartyCache) SetIPInfo(ctx context.Context,
	ip, province, city string) error {
	payLoad, err := json.Marshal(IPLocation{
		Province: province,
		City:     city,
	})
	if err != nil {
		return fmt.Errorf("ip 信息序列化失败：%w", err)
	}

	key := gaodeIPInfo(ip)
	if err = tc.rdb.Set(ctx, key, payLoad, 24*time.Hour).Err(); err != nil {
		return fmt.Errorf("缓存存储 IP 位置信息失败：%w", err)
	}

	return nil
}

// GetIPInfo 得到缓存中ip对应的省份与城市
func (tc *ThirdpartyCache) GetIPInfo(ctx context.Context,
	ip string) (IPLocation, error) {
	key := gaodeIPInfo(ip)

	val, err := tc.rdb.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return IPLocation{}, nil
	}
	if err != nil {
		return IPLocation{}, err
	}

	var result IPLocation
	if err = json.Unmarshal([]byte(val), &result); err != nil {
		return IPLocation{}, fmt.Errorf("IP 信息反序列化失败！")
	}

	return result, nil
}

func gaodeWeatherKey(province, city string) string {
	return fmt.Sprintf("gaode:weather:%s:%s", url.PathEscape(province), url.PathEscape(city))
}

func (tc *ThirdpartyCache) GetWeatherInfo(ctx context.Context, province, city string) ([]gaodeweb.WeatherForecast, error) {
	data, err := tc.rdb.Get(ctx, gaodeWeatherKey(province, city)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("读取天气缓存失败：%w", err)
	}
	var forecasts []gaodeweb.WeatherForecast
	if err = json.Unmarshal(data, &forecasts); err != nil {
		return nil, fmt.Errorf("解析天气缓存失败：%w", err)
	}
	return forecasts, nil
}

func (tc *ThirdpartyCache) SetWeatherInfo(ctx context.Context, province, city string, forecasts []gaodeweb.WeatherForecast) error {
	data, err := json.Marshal(forecasts)
	if err != nil {
		return fmt.Errorf("序列化天气缓存失败：%w", err)
	}
	now := gaodeweb.ChinaTime(time.Now())
	midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	if err = tc.rdb.Set(ctx, gaodeWeatherKey(province, city), data, midnight.Sub(now)).Err(); err != nil {
		return fmt.Errorf("存储天气缓存失败：%w", err)
	}
	return nil
}
