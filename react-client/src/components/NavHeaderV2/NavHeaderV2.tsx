import { useContext } from 'react'
import { AppContext } from 'src/contexts/app.context'
import { isDemo } from 'src/demo'
import { useKeycloak } from '@react-keycloak/web'
import userImage from 'src/assets/images/user.svg'
import { Link, useNavigate } from 'react-router-dom'
import path from 'src/constants/path'
import Popover from '../Popover'
import { useTranslation } from 'react-i18next'
import { locales } from 'src/i18n/i18n'
import { getAvatarUrl, isAdmin } from './Helpers'

export default function NavHeaderV2() {
  return isDemo ? <DemoNav /> : <KeycloakNav />
}

function DemoNav() {
  const navigate = useNavigate()
  const { keycloakAuth, reset } = useContext(AppContext)
  const logout = () => {
    reset()
    navigate(path.login)
  }
  return (
    <Navigation
      username={keycloakAuth?.userInfo.username}
      avatar={userImage}
      handleLogin={() => navigate(path.login)}
      handleLogout={logout}
    />
  )
}

function KeycloakNav() {
  const { keycloak } = useKeycloak()
  const username = keycloak.tokenParsed?.preferred_username
  const email = keycloak.tokenParsed?.email
  return (
    <Navigation
      username={keycloak.authenticated ? username || email : undefined}
      avatar={getAvatarUrl(email || username || '')}
      isAdminUser={keycloak.authenticated && isAdmin(keycloak)}
      handleLogin={() => keycloak.login()}
      handleLogout={() => keycloak.logout()}
    />
  )
}

interface NavigationProps {
  username?: string
  avatar: string
  isAdminUser?: boolean
  handleLogin: () => void
  handleLogout: () => void
}

function Navigation({ username, avatar, isAdminUser, handleLogin, handleLogout }: NavigationProps) {
  const { i18n } = useTranslation()
  const currentLanguage = locales[i18n.language as keyof typeof locales]

  const changeLanguage = (lng: 'en' | 'vi' | 'jp') => {
    i18n.changeLanguage(lng)
  }

  return (
    <div className='flex justify-between items-center'>
      <div className='flex items-center'>
        <div className='flex'>
          <Link to={path.register} className='mx-3 capitalize hover:text-white/70'>
            Kênh người bán
          </Link>
          <div className='h-4 border-r-[1px] border-r-white/40' />
          <Link to={path.login} className='mx-3 capitalize hover:text-white/70'>
            Tải ứng dụng
          </Link>
          <Link to={path.register} className='mx-3 capitalize hover:text-white/70'>
            Kết nối
          </Link>
          <div className='text-white flex gap-2'>
            <svg xmlns='http://www.w3.org/2000/svg' x='0px' y='0px' width='20' height='20' viewBox='0 0 50 50'>
              <path
                fill='#FFFFFF'
                d='M25,3C12.85,3,3,12.85,3,25c0,11.03,8.125,20.137,18.712,21.728V30.831h-5.443v-5.783h5.443v-3.848 c0-6.371,3.104-9.168,8.399-9.168c2.536,0,3.877,0.188,4.512,0.274v5.048h-3.612c-2.248,0-3.033,2.131-3.033,4.533v3.161h6.588 l-0.894,5.783h-5.694v15.944C38.716,45.318,47,36.137,47,25C47,12.85,37.15,3,25,3z'
              ></path>
            </svg>
            <svg xmlns='http://www.w3.org/2000/svg' x='0px' y='0px' width='20' height='20' viewBox='0 0 50 50'>
              <path
                fill='#FFFFFF'
                d='M 16 3 C 8.83 3 3 8.83 3 16 L 3 34 C 3 41.17 8.83 47 16 47 L 34 47 C 41.17 47 47 41.17 47 34 L 47 16 C 47 8.83 41.17 3 34 3 L 16 3 z M 37 11 C 38.1 11 39 11.9 39 13 C 39 14.1 38.1 15 37 15 C 35.9 15 35 14.1 35 13 C 35 11.9 35.9 11 37 11 z M 25 14 C 31.07 14 36 18.93 36 25 C 36 31.07 31.07 36 25 36 C 18.93 36 14 31.07 14 25 C 14 18.93 18.93 14 25 14 z M 25 16 C 20.04 16 16 20.04 16 25 C 16 29.96 20.04 34 25 34 C 29.96 34 34 29.96 34 25 C 34 20.04 29.96 16 25 16 z'
              ></path>
            </svg>
          </div>
        </div>
      </div>

      <div className='flex items-center'>
        {isAdminUser && (
          <div className='flex items-center'>
            <Link to="/admin" className='mx-3 capitalize hover:text-white/70'>
              Admin
            </Link>
            <div className='h-4 border-r-[1px] border-r-white/40' />
          </div>
        )}

        <div className='flex'>
          <img
            className='color-[#FFFFFF]'
            width='20'
            height='20'
            src='https://img.icons8.com/ios/50/help--v1.png'
            alt='help--v1'
          />
          <Link to={path.user_detail.notify.order} className='mx-3 capitalize hover:text-white/70'>
            Thông báo
          </Link>
          <svg xmlns='http://www.w3.org/2000/svg' x='0px' y='0px' width='20' height='20' viewBox='0 0 50 50'>
            <path
              fill='#FFFFFF'
              d='M 25 0 C 22.800781 0 21 1.800781 21 4 C 21 4.515625 21.101563 5.015625 21.28125 5.46875 C 15.65625 6.929688 12 11.816406 12 18 C 12 25.832031 10.078125 29.398438 8.25 31.40625 C 7.335938 32.410156 6.433594 33.019531 5.65625 33.59375 C 5.265625 33.878906 4.910156 34.164063 4.59375 34.53125 C 4.277344 34.898438 4 35.421875 4 36 C 4 37.375 4.84375 38.542969 6.03125 39.3125 C 7.21875 40.082031 8.777344 40.578125 10.65625 40.96875 C 13.09375 41.472656 16.101563 41.738281 19.40625 41.875 C 19.15625 42.539063 19 43.253906 19 44 C 19 47.300781 21.699219 50 25 50 C 28.300781 50 31 47.300781 31 44 C 31 43.25 30.847656 42.535156 30.59375 41.875 C 33.898438 41.738281 36.90625 41.472656 39.34375 40.96875 C 41.222656 40.578125 42.78125 40.082031 43.96875 39.3125 C 45.15625 38.542969 46 37.375 46 36 C 46 35.421875 45.722656 34.898438 45.40625 34.53125 C 45.089844 34.164063 44.734375 33.878906 44.34375 33.59375 C 43.566406 33.019531 42.664063 32.410156 41.75 31.40625 C 39.921875 29.398438 38 25.832031 38 18 C 38 11.820313 34.335938 6.9375 28.71875 5.46875 C 28.898438 5.015625 29 4.515625 29 4 C 29 1.800781 27.199219 0 25 0 Z M 25 2 C 26.117188 2 27 2.882813 27 4 C 27 5.117188 26.117188 6 25 6 C 23.882813 6 23 5.117188 23 4 C 23 2.882813 23.882813 2 25 2 Z M 27.34375 7.1875 C 32.675781 8.136719 36 12.257813 36 18 C 36 26.167969 38.078125 30.363281 40.25 32.75 C 41.335938 33.941406 42.433594 34.6875 43.15625 35.21875 C 43.515625 35.484375 43.785156 35.707031 43.90625 35.84375 C 44.027344 35.980469 44 35.96875 44 36 C 44 36.625 43.710938 37.082031 42.875 37.625 C 42.039063 38.167969 40.679688 38.671875 38.9375 39.03125 C 35.453125 39.753906 30.492188 40 25 40 C 19.507813 40 14.546875 39.753906 11.0625 39.03125 C 9.320313 38.671875 7.960938 38.167969 7.125 37.625 C 6.289063 37.082031 6 36.625 6 36 C 6 35.96875 5.972656 35.980469 6.09375 35.84375 C 6.214844 35.707031 6.484375 35.484375 6.84375 35.21875 C 7.566406 34.6875 8.664063 33.941406 9.75 32.75 C 11.921875 30.363281 14 26.167969 14 18 C 14 12.261719 17.328125 8.171875 22.65625 7.21875 C 23.320313 7.707031 24.121094 8 25 8 C 25.886719 8 26.679688 7.683594 27.34375 7.1875 Z M 21.5625 41.9375 C 22.683594 41.960938 23.824219 42 25 42 C 26.175781 42 27.316406 41.960938 28.4375 41.9375 C 28.792969 42.539063 29 43.25 29 44 C 29 46.222656 27.222656 48 25 48 C 22.777344 48 21 46.222656 21 44 C 21 43.242188 21.199219 42.539063 21.5625 41.9375 Z'
            ></path>
          </svg>
          <Link to={path.login} className='mx-3 capitalize hover:text-white/70'>
            Hỗ trợ
          </Link>
        </div>

        <Popover
          className='flex cursor-pointer items-center py-1 hover:text-white/70 ml-4'
          renderPopover={
            <div className='relative rounded-sm border border-gray-200 bg-white shadow-md'>
              <div className='flex flex-col py-2 pr-28 pl-3'>
                <button className='py-2 px-3 text-left hover:text-orange' onClick={() => changeLanguage('vi')}>
                  Tiếng Việt
                </button>
                <button className='mt-2 py-2 px-3 text-left hover:text-orange' onClick={() => changeLanguage('en')}>
                  English
                </button>
                <button className='mt-2 py-2 px-3 text-left hover:text-orange' onClick={() => changeLanguage('jp')}>
                  日本語
                </button>
              </div>
            </div>
          }
        >
          <svg
            xmlns='http://www.w3.org/2000/svg'
            fill='none'
            viewBox='0 0 24 24'
            strokeWidth={1.5}
            stroke='currentColor'
            className='h-5 w-5'
          >
            <path
              strokeLinecap='round'
              strokeLinejoin='round'
              d='M12 21a9.004 9.004 0 008.716-6.747M12 21a9.004 9.004 0 01-8.716-6.747M12 21c2.485 0 4.5-4.03 4.5-9S14.485 3 12 3m0 18c-2.485 0-4.5-4.03-4.5-9S9.515 3 12 3m0 0a8.997 8.997 0 017.843 4.582M12 3a8.997 8.997 0 00-7.843 4.582m15.686 0A11.953 11.953 0 0112 10.5c-2.998 0-5.74-1.1-7.843-2.918m15.686 0A8.959 8.959 0 0121 12c0 .778-.099 1.533-.284 2.253m0 0A17.919 17.919 0 0112 16.5c-3.162 0-6.133-.815-8.716-2.247m0 0A9.015 9.015 0 013 12c0-1.605.42-3.113 1.157-4.418'
            />
          </svg>
          <span className='mx-1'>{currentLanguage}</span>
          <svg
            xmlns='http://www.w3.org/2000/svg'
            fill='none'
            viewBox='0 0 24 24'
            strokeWidth={1.5}
            stroke='currentColor'
            className='h-5 w-5'
          >
            <path strokeLinecap='round' strokeLinejoin='round' d='M19.5 8.25l-7.5 7.5-7.5-7.5' />
          </svg>
        </Popover>

        {username ? (
          <Popover
            className='ml-6 flex cursor-pointer items-center py-1 hover:text-white/70'
            renderPopover={
              <div className='relative rounded-sm border border-gray-200 bg-white shadow-md'>
                <Link
                  to={path.profile}
                  className='block w-full bg-white py-3 px-4 text-left hover:bg-slate-100 hover:text-cyan-500'
                >
                  Tài khoản của tôi
                </Link>
                <Link
                  to={path.historyPurchase}
                  className='block w-full bg-white py-3 px-4 text-left hover:bg-slate-100 hover:text-cyan-500'
                >
                  Đơn mua
                </Link>
                {isAdminUser && (
                  <Link
                    to="/admin"
                    className='block w-full bg-white py-3 px-4 text-left hover:bg-slate-100 hover:text-cyan-500'
                  >
                    Admin Panel
                  </Link>
                )}
                <button
                  onClick={handleLogout}
                  className='block w-full bg-white py-3 px-4 text-left hover:bg-slate-100 hover:text-cyan-500'
                >
                  Đăng xuất
                </button>
              </div>
            }
          >
            <div className='mr-2 h-6 w-6 flex-shrink-0'>
              <img
                src={avatar}
                alt='avatar'
                className='h-full w-full rounded-full object-cover'
              />
            </div>
            <div>{username}</div>
          </Popover>
        ) : (
          <div className='flex items-center'>
            <Link to={path.register} className='mx-3 capitalize hover:text-white/70'>
              Đăng ký
            </Link>
            <div className='h-4 border-r-[1px] border-r-white/40' />
            <button onClick={handleLogin} className='mx-3 capitalize hover:text-white/70'>
              Đăng nhập
            </button>
          </div>
        )}
      </div>
    </div>
  )
}
