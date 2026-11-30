import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AppShell } from '../components/layout/AppShell'
import { ApiKeysPage } from '../pages/ApiKeysPage'
import { ChannelsPage } from '../pages/ChannelsPage'
import { OverviewPage } from '../pages/OverviewPage'
import { UsagePage } from '../pages/UsagePage'

export function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<AppShell />}>
          <Route index element={<OverviewPage />} />
          <Route path="channels" element={<ChannelsPage />} />
          <Route path="api-keys" element={<ApiKeysPage />} />
          <Route path="usage" element={<UsagePage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
    </BrowserRouter>
  )
}
