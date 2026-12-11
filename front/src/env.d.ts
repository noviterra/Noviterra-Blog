/// <reference types="vite/client" />
interface ImportMetaEnv {
  readonly VITE_DATA_SOURCE?: 'api' | 'demo'
  readonly VITE_IDENTITY_API_BASE?: string
  readonly VITE_ARTICLE_API_BASE?: string
  readonly VITE_NOTICE_API_BASE?: string
  readonly VITE_USER_API_BASE?: string
  readonly VITE_COMMENT_API_BASE?: string
  readonly VITE_SITE_API_BASE?: string
  readonly VITE_AGENT_API_BASE?: string
  readonly VITE_MEDIA_BASE_URL?: string
  readonly VITE_USER_AVATAR_BASE_URL?: string
  readonly VITE_ARTICLE_CONTENT_IMAGE_BASE_URL?: string
  readonly VITE_ARTICLE_CONTENT_FORMAT?: 'markdown' | 'html' | 'text'
  readonly VITE_SITE_OWNER?: string
  readonly VITE_SITE_DESCRIPTION?: string
  readonly VITE_SITE_LOCATION?: string
  readonly VITE_WEATHER_CITY?: string
  readonly VITE_WEATHER_LATITUDE?: string
  readonly VITE_WEATHER_LONGITUDE?: string
  readonly VITE_WEATHER_ENDPOINT?: string
}
interface ImportMeta {
  readonly env: ImportMetaEnv
}
