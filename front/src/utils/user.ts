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

export function userGenderLabel(gender: number | undefined): string {
  if (gender === 1) return '男'
  if (gender === 2) return '女'
  return '未填写'
}
