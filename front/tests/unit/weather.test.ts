import { afterEach, describe, expect, it, vi } from 'vitest'
import { getCurrentWeather, getWeatherLocation, weatherDescription } from '@/services/weather'

afterEach(() => vi.unstubAllGlobals())

describe('optional weather widget', () => {
  it('requires an explicit city and valid coordinates; zero is a legal coordinate', () => {
    expect(getWeatherLocation('示例', '', '0')).toBeNull()
    expect(getWeatherLocation('示例', '91', '0')).toBeNull()
    expect(getWeatherLocation(' 示例 ', '0', '0')).toEqual({ city: '示例', latitude: 0, longitude: 0 })
  })

  it('maps the model response without requesting credentials or reader location', async () => {
    const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(
      Response.json({
        current: {
          temperature_2m: 23.4,
          relative_humidity_2m: 63,
          wind_speed_10m: 9.5,
          weather_code: 2,
        },
      }),
    )
    vi.stubGlobal('fetch', fetchMock)
    await expect(
      getCurrentWeather({ city: '示例', latitude: 30, longitude: 120 }, new AbortController().signal),
    ).resolves.toEqual({ temperature: 23.4, humidity: 63, windSpeed: 9.5, code: 2 })
    expect(fetchMock.mock.calls[0]?.[0]).toContain('latitude=30&longitude=120')
    expect(fetchMock.mock.calls[0]?.[1]).toMatchObject({ credentials: 'omit', referrerPolicy: 'no-referrer' })
    expect(weatherDescription(95)).toBe('雷雨')
  })
})
