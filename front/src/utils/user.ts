export function userRoleLabel(role: number | undefined): string {
  if (role === 2) return '超级管理员'
  if (role === 1) return '管理员'
  return '用户'
}

export function userGenderLabel(gender: number | undefined): string {
  if (gender === 1) return '男'
  if (gender === 2) return '女'
  return '未填写'
}
