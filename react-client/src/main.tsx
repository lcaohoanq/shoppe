import './index.css'
import { isDemo } from './demo'
import App from 'src/App'
import { BrowserRouter } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { AppProvider } from './contexts/app.context'
import { createRoot } from 'react-dom/client'
import { worker } from './msw/browser'
import { I18nextProvider } from 'react-i18next'
import i18n from 'src/i18n/i18n'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      retry: 0
    }
  }
})

async function enableMocking() {
  if (isDemo) {
    const { demoHandlers } = await import('./msw/demo.msw')
    worker.use(...demoHandlers())
  }
  await worker.start({ onUnhandledRequest: 'bypass' })
}

enableMocking()
  .then(() => {
    createRoot(document.getElementById('root') as HTMLElement).render(
      <BrowserRouter basename={isDemo ? '/demo' : '/'}>
        <QueryClientProvider client={queryClient}>
          <I18nextProvider i18n={i18n}>
            <AppProvider>
              <App />
            </AppProvider>
          </I18nextProvider>
        </QueryClientProvider>
      </BrowserRouter>
    )
  })
  .catch((error) => {
    console.error('Could not start MSW', error)
    document.getElementById('root')!.textContent = 'Không thể tải dữ liệu mẫu. Vui lòng tải lại trang.'
  })
