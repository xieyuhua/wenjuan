export interface Appearance {
  siteName: string
  logoUrl: string
  themeColor: string
  bannerUrl: string
  notice: string
  footerText: string
  cardColumns: number
  cardRadius: number
  bgColor: string
  showNotice: boolean
  showSearch: boolean
  homeTitle: string
  homeSubtitle: string
}

export interface Switches {
  wecomLogin: boolean
  passwordLogin: boolean
  formCenter: boolean
  selfView: boolean
  export: boolean
  verify: boolean
  register: boolean
  orgSync: boolean
  bookingCheckin?: boolean
  bookingGuest?: boolean
}
