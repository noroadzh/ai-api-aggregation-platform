import {
  ApiOutlined,
  AuditOutlined,
  ClusterOutlined,
  DashboardOutlined,
  KeyOutlined,
  NodeIndexOutlined,
  ProjectOutlined,
  TeamOutlined,
  UserOutlined,
  WalletOutlined,
} from '@ant-design/icons'
import { Button, Layout, Menu, Typography } from 'antd'
import { useMemo, type ReactNode } from 'react'
import { Outlet, useLocation, useNavigate } from 'react-router-dom'
import { useAuth } from '../../features/auth/AuthContext'
import type { Role } from '../../features/auth/types'
import { ROLE_LABEL } from '../../features/auth/types'
import styles from './AppShell.module.css'

const { Sider, Content, Header } = Layout

type NavItem = { key: string; label: string; icon: ReactNode; roles: Role[] }

const nav: NavItem[] = [
  { key: '/', label: '控制台', icon: <DashboardOutlined />, roles: ['admin', 'operator', 'readonly', 'user'] },
  { key: '/api-keys', label: '令牌', icon: <KeyOutlined />, roles: ['user'] },
  { key: '/projects', label: '项目', icon: <ProjectOutlined />, roles: ['user'] },
  { key: '/usage', label: '用量', icon: <ApiOutlined />, roles: ['admin', 'operator', 'readonly', 'user'] },
  { key: '/billing', label: '账单', icon: <WalletOutlined />, roles: ['user'] },
  { key: '/channels', label: '渠道', icon: <ClusterOutlined />, roles: ['admin', 'operator', 'readonly'] },
  { key: '/models', label: '模型', icon: <ApiOutlined />, roles: ['admin', 'operator', 'readonly'] },
  { key: '/pricing', label: '价目', icon: <WalletOutlined />, roles: ['admin', 'operator', 'readonly'] },
  { key: '/routing', label: '路由', icon: <NodeIndexOutlined />, roles: ['admin', 'operator', 'readonly'] },
  { key: '/users', label: '用户', icon: <TeamOutlined />, roles: ['admin', 'operator', 'readonly'] },
  { key: '/wallet', label: '钱包', icon: <WalletOutlined />, roles: ['admin', 'operator', 'readonly'] },
  { key: '/audit', label: '审计', icon: <AuditOutlined />, roles: ['admin', 'operator', 'readonly'] },
  { key: '/profile', label: '个人中心', icon: <UserOutlined />, roles: ['admin', 'operator', 'readonly', 'user'] },
]

export function AppShell() {
  const { session, logout } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const role = session!.role
  const items = useMemo(
    () =>
      nav
        .filter((item) => item.roles.includes(role))
        .map((item) => ({ key: item.key, icon: item.icon, label: item.label })),
    [role],
  )

  const selected = items.find((i) =>
    i.key === '/' ? location.pathname === '/' : location.pathname.startsWith(i.key),
  )?.key

  return (
    <Layout className={styles.shell}>
      <Sider breakpoint="lg" collapsedWidth={64} theme="light" className={styles.sider}>
        <div className={styles.brand}>
          <span className={styles.brandMark}>AI</span>
          <div>
            <Typography.Text strong>聚合平台</Typography.Text>
            <Typography.Paragraph type="secondary" className={styles.role}>
              {ROLE_LABEL[role]}
            </Typography.Paragraph>
          </div>
        </div>
        <Menu
          mode="inline"
          selectedKeys={selected ? [selected] : []}
          items={items}
          onClick={({ key }) => navigate(key)}
        />
      </Sider>
      <Layout>
        <Header className={styles.header}>
          <Typography.Text type="secondary">{session!.displayName}</Typography.Text>
          <Button
            type="link"
            onClick={() => {
              logout()
              navigate('/login', { replace: true })
            }}
          >
            退出
          </Button>
        </Header>
        <Content className={styles.main}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  )
}
