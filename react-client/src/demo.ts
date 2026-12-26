import type { UserResponse } from './types/user.type'

export const isDemo = /^\/demo(?:\/|$)/.test(window.location.pathname)

export const demoProfile: UserResponse = {
  id: 1,
  name: 'Nguyễn Minh Anh',
  email: 'minhanh@example.com',
  phone_number: '0900000000',
  address: 'TP. Hồ Chí Minh',
  gender: 'FEMALE',
  date_of_birth: '1998-01-01',
  avatar: '',
  role_name: 'MEMBER',
  status: 'active',
  is_active: true,
  preferred_language: 'vi',
  preferred_currency: 'VND',
  created_at: '2025-01-01',
  updated_at: '2025-01-01'
}

export const demoUsername = 'minhanh_demo'
