import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { Button } from '../ui/Button'
import { useAuth } from '../../features/auth/AuthContext'
import type { Role } from '../../features/auth/types'
import { ROLE_LABEL } from '../../features/auth/types'
import styles from './AppShell.module.css'

type NavItem = { to: string; label: string; end?: boolean; roles: Role[] }

const nav: NavItem[] = [
  { to: '/', label: '控制台', end: true, roles: ['admin', 'user'] },
  { to: '/api-keys', label: '令牌', roles: ['user'] },
  { to: '/projects', label: '项目', roles: ['user'] },
  { to: '/usage', label: '用量', roles: ['admin', 'user'] },
  { to: '/billing', label: '账单', roles: ['user'] },
  { to: '/channels', label: '渠道', roles: ['admin'] },
  { to: '/models', label: '模型', roles: ['admin'] },
  { to: '/users', label: '用户', roles: ['admin'] },
  { to: '/wallet', label: '钱包', roles: ['admin'] },
  { to: '/audit', label: '审计', roles: ['admin'] },
  { to: '/profile', label: '个人中心', roles: ['admin', 'user'] },
]

export function AppShell() {
  const { session, logout } = useAuth()
  const navigate = useNavigate()
  const role = session!.role
  const items = nav.filter((item) => item.roles.includes(role))

  function onLogout() {
    logout()
    navigate('/login', { replace: true })
  }

  return (
    <div className={styles.shell}>
      <aside className={styles.sidebar}>
        <div className={styles.brand}>
          <span className={styles.brandMark}>AI</span>
          <div>
            <strong>聚合平台</strong>
            <p>{ROLE_LABEL[role]}</p>
          </div>
        </div>
        <nav className={styles.nav}>
          {items.map((item) => (
            <NavLink
              key={item.to}
              to={item.to}
              end={item.end}
              className={({ isActive }) => (isActive ? `${styles.link} ${styles.active}` : styles.link)}
            >
              {item.label}
            </NavLink>
          ))}
        </nav>
        <div className={styles.footer}>
          <span className={styles.user}>{session!.displayName}</span>
          <Button variant="ghost" onClick={onLogout}>
            退出
          </Button>
        </div>
      </aside>
      <main className={styles.main}>
        <Outlet />
      </main>
    </div>
  )
}
