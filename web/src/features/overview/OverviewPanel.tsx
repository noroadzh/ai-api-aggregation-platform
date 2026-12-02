import { Card, Col, Row, Statistic, Tag, Typography } from 'antd'
import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../../api/client'
import { formatMoney } from '../../lib/money'
import type { Channel, UsageSummary } from '../../types/api'
import { useAuth } from '../auth/AuthContext'
import { isStaff } from '../auth/types'

export function OverviewPanel() {
  const { session } = useAuth()
  const role = session!.role
  const staff = isStaff(role)
  const [health, setHealth] = useState<string | null>(null)
  const [healthError, setHealthError] = useState<string | null>(null)
  const [channelCount, setChannelCount] = useState<string>('—')
  const [usageCount, setUsageCount] = useState<string>('—')
  const [balanceLabel, setBalanceLabel] = useState<string>('—')
  const [deployMode, setDeployMode] = useState<string>('—')
  const [strategy, setStrategy] = useState<string>('weight')

  useEffect(() => {
    let cancelled = false
    api
      .healthz()
      .then((text) => {
        if (!cancelled) {
          setHealth(text.trim() || 'ok')
          setHealthError(null)
        }
      })
      .catch((err: Error) => {
        if (!cancelled) {
          setHealthError(err.message)
          setHealth(null)
        }
      })

    if (staff) {
      api
        .get<Channel[]>('/api/admin/channels')
        .then((chs) => {
          if (!cancelled) {
            const enabled = chs.filter((c) => c.enabled).length
            setChannelCount(`${enabled} / ${chs.length}`)
          }
        })
        .catch(() => undefined)
      api
        .get<UsageSummary>('/api/admin/usage')
        .then((u) => {
          if (!cancelled) setUsageCount(String(u.request_count))
        })
        .catch(() => undefined)
      api
        .get<{ mode: string; isolation_strict: boolean }>('/api/admin/deployment')
        .then((d) => {
          if (!cancelled) {
            setDeployMode(d.isolation_strict ? `${d.mode} · 硬隔离` : d.mode)
          }
        })
        .catch(() => undefined)
      api
        .get<{ strategy: string }>('/api/admin/routing')
        .then((r) => {
          if (!cancelled && r.strategy) setStrategy(r.strategy)
        })
        .catch(() => undefined)
    } else {
      api
        .get<UsageSummary>('/api/tenant/usage')
        .then((u) => {
          if (!cancelled) setUsageCount(String(u.request_count))
        })
        .catch(() => undefined)
      api
        .get<{
          balance_micro: number | null
          balance_display_minor?: number | null
          currency: string
          unlimited: boolean
        }>('/api/tenant/balance')
        .then((b) => {
          if (cancelled) return
          if (b.unlimited) {
            setBalanceLabel('不限')
            return
          }
          setBalanceLabel(
            formatMoney(b.currency, {
              displayMinor: b.balance_display_minor,
              amountMicro: b.balance_micro,
            }),
          )
        })
        .catch(() => undefined)
    }

    return () => {
      cancelled = true
    }
  }, [staff])

  return (
    <Card title="总览">
      <Typography.Paragraph type="secondary">
        {staff ? '管理视角：健康与渠道。' : '用户视角：用量概况。'}
      </Typography.Paragraph>
      <Row gutter={[16, 16]}>
        <Col xs={24} sm={12} md={8}>
          <Card size="small">
            <Statistic title="网关健康" value={healthError ? '不可用' : (health ?? '检查中…')} />
            {healthError ? (
              <Typography.Text type="danger">{healthError}</Typography.Text>
            ) : (
              <Tag color="success">/healthz</Tag>
            )}
          </Card>
        </Col>
        {staff ? (
          <>
            <Col xs={24} sm={12} md={8}>
              <Card size="small">
                <Statistic title="部署形态" value={deployMode} />
              </Card>
            </Col>
            <Col xs={24} sm={12} md={8}>
              <Card size="small">
                <Statistic title="启用渠道" value={channelCount} />
              </Card>
            </Col>
            <Col xs={24} sm={12} md={8}>
              <Card size="small">
                <Statistic title="路由策略" value={strategy} />
                <Typography.Link>
                  <Link to="/routing">管理路由</Link>
                </Typography.Link>
              </Card>
            </Col>
          </>
        ) : (
          <Col xs={24} sm={12} md={8}>
            <Card size="small">
              <Statistic title="余额" value={balanceLabel} />
            </Card>
          </Col>
        )}
        <Col xs={24} sm={12} md={8}>
          <Card size="small">
            <Statistic title="计量请求数" value={usageCount} />
          </Card>
        </Col>
        <Col xs={24} sm={12} md={8}>
          <Card size="small">
            <Statistic title="登录用户" value={session!.username} />
            <Tag color="blue">{session!.role}</Tag>
          </Card>
        </Col>
      </Row>
    </Card>
  )
}
