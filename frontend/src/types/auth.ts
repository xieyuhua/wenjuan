export interface Profile {
  id: number
  username: string
  name: string
  avatar: string
  mobile: string
  employeeNo: string
  position: string
  role: string
  roleName: string
  deptId: number
  deptName: string
  deptPath: string
  deptFullName: string
  deptNames: string[]
  isAdmin: boolean
  isSuperAdmin: boolean
}

export interface LoginResult {
  token: string
  expiresAt: string
  profile: Profile
}
