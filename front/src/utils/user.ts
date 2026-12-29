import type { UserInfo } from '@/services/backend'

export function userLocation(profile?: Pick<UserInfo, 'province' | 'city'>) {
  const province = profile?.province?.trim()
  const city = profile?.city?.trim()
  return province && city && province !== city ? `${province} · ${city}` : city || province || ''
}

/** 本人的实时资料可能先于公开资料返回，其他用户只使用自己的公开位置。 */
export function profileLocation(profile?: UserInfo, self?: UserInfo) {
  const ownLocation = self && self.id === profile?.id ? userLocation(self) : ''
  return ownLocation || userLocation(profile) || '地球上的某个角落'
}

export type RoleTone = 'user' | 'admin' | 'owner'

/** 角色标签的唯一来源 0用户 1管理员 2及以上站主 */
export function userRoleLabel(role: number | undefined): string {
  if (role !== undefined && role >= 2) return '站主'
  if (role === 1) return '管理员'
  return '用户'
}

/** 角色徽标的配色档位 对应 .role-badge 的 is-* 修饰类 */
export function userRoleTone(role: number | undefined): RoleTone {
  if (role !== undefined && role >= 2) return 'owner'
  if (role === 1) return 'admin'
  return 'user'
}
