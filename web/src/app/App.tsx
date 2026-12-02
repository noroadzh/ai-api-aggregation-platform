import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AppShell } from '../components/layout/AppShell'
import { AuthProvider } from '../features/auth/AuthContext'
import { RequireAuth } from '../features/auth/RequireAuth'
import { ApiKeysPage } from '../pages/ApiKeysPage'
import { AuditPage } from '../pages/AuditPage'
import { BillingPage } from '../pages/BillingPage'
import { ChannelsPage } from '../pages/ChannelsPage'
import { LoginPage } from '../pages/LoginPage'
import { ModelsPage } from '../pages/ModelsPage'
import { OverviewPage } from '../pages/OverviewPage'
import { PricingPage } from '../pages/PricingPage'
import { ProfilePage } from '../pages/ProfilePage'
import { ProjectsPage } from '../pages/ProjectsPage'
import { RoutingPage } from '../pages/RoutingPage'
import { UsagePage } from '../pages/UsagePage'
import { UsersPage } from '../pages/UsersPage'
import { WalletPage } from '../pages/WalletPage'

export function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <Routes>
          <Route path="/login" element={<LoginPage />} />
          <Route
            element={
              <RequireAuth>
                <AppShell />
              </RequireAuth>
            }
          >
            <Route index element={<OverviewPage />} />
            <Route path="channels" element={<ChannelsPage />} />
            <Route path="models" element={<ModelsPage />} />
            <Route path="pricing" element={<PricingPage />} />
            <Route path="routing" element={<RoutingPage />} />
            <Route path="api-keys" element={<ApiKeysPage />} />
            <Route path="projects" element={<ProjectsPage />} />
            <Route path="usage" element={<UsagePage />} />

            <Route path="billing" element={<BillingPage />} />
            <Route path="audit" element={<AuditPage />} />
            <Route path="profile" element={<ProfilePage />} />
            <Route path="users" element={<UsersPage />} />
            <Route path="wallet" element={<WalletPage />} />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  )
}
