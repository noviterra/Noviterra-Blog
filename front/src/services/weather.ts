import { z } from 'zod'

export interface WeatherLocation {
  city: string
  latitude: number
  longitude: number
}

export interface CurrentWeather {
  temperature: number
  humidity: number
  windSpeed: number
  code: number
}

export function getWeatherLocation(city = '', latitude = '', longitude = ''): WeatherLocation | null {
  if (!city.trim() || !latitude.trim() || !longitude.trim()) return null
  const lat = Number(latitude)
  const lon = Number(longitude)
  if (!Number.isFinite(lat) || !Number.isFinite(lon) || Math.abs(lat) > 90 || Math.abs(lon) > 180) return null
  return { city: city.trim(), latitude: lat, longitude: lon }
}

const forecastSchema = z.object({
  current: z.object({
    temperature_2m: z.number(),
    relative_humidity_2m: z.number().min(0).max(100),
    wind_speed_10m: z.number().nonnegative(),
    weather_code: z.number().int(),
  }),
})

/** Display-only widget: only the configured city, never the reader's device location. */
export async function getCurrentWeather(
  location: WeatherLocation,
  signal: AbortSignal,
): Promise<CurrentWeather> {
  const params = new URLSearchParams({
    latitude: String(location.latitude),
    longitude: String(location.longitude),
    current: 'temperature_2m,relative_humidity_2m,wind_speed_10m,weather_code',
    temperature_unit: 'celsius',
    wind_speed_unit: 'kmh',
  })
  const endpoint = new URL(
    import.meta.env.VITE_WEATHER_ENDPOINT || 'https://api.open-meteo.com/v1/forecast',
    window.location.origin,
  )
  params.forEach((value, key) => endpoint.searchParams.set(key, value))
  const response = await fetch(endpoint.href, {
    credentials: 'omit',
    referrerPolicy: 'no-referrer',
    signal: AbortSignal.any([signal, AbortSignal.timeout(6500)]),
  })
  if (!response.ok) throw new Error('Weather data is unavailable.')
  const { current } = forecastSchema.parse(await response.json())
  return {
    temperature: current.temperature_2m,
    humidity: current.relative_humidity_2m,
    windSpeed: current.wind_speed_10m,
    code: current.weather_code,
  }
}

export function weatherDescription(code: number): string {
  if (code === 0) return '晴'
  if (code === 1 || code === 2) return '晴间多云'
  if (code === 3) return '阴'
  if ([45, 48].includes(code)) return '雾'
  if ([51, 53, 55, 56, 57].includes(code)) return '毛毛雨'
  if ([61, 63, 65, 66, 67, 80, 81, 82].includes(code)) return '有雨'
  if ([71, 73, 75, 77, 85, 86].includes(code)) return '有雪'
  if ([95, 96, 99].includes(code)) return '雷雨'
  return '天气状况未知'
}
