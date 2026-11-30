import { NavLink, Outlet } from 'react-router-dom'
import styles from './AppShell.module.css'

const nav = [
  { to: '/', label: '总览', end: true },
  { to: '/channels', label: '渠道' },
  { to: '/api-keys', label: 'API Keys' },
  { to: '/usage', label: '用量' },
]

export function AppShell() {
  return (
    <div className={styles.shell}>
      <aside className={styles.sidebar}>
        <div className={styles.brand}>
          <span className={styles.brandMark}>AI</span>
          <div>
            <strong>聚合平台</strong>
            <p>控制台</p>
          </div>
        </div>
        <nav className={styles.nav}>
          {nav.map((item) => (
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
      </aside>
      <main className={styles.main}>
        <Outlet />
      </main>
    </div>
  )
}
