import { Card, Col, Row, Select, Statistic, Tag, Typography, message } from 'antd'
import { useEffect, useState } from 'react'
import { api } from '../../api/client'
import type { Channel, UsageSummary } from '../../types/api'
import { useAuth } from '../auth/AuthContext'

export function OverviewPanel() {
  const { session } = useAuth()
  const role = session!.role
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

    if (role === 'admin') {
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
        .get<{ balance_micro: number | null; currency: string; unlimited: boolean }>('/api/tenant/balance')
        .then((b) => {
          if (cancelled) return
          if (b.unlimited) {
            setBalanceLabel('不限')
            return
          }
          setBalanceLabel(`${b.currency} ${((b.balance_micro ?? 0) / 1_000_000).toFixed(2)}`)
        })
        .catch(() => undefined)
    }

    return () => {
      cancelled = true
    }
  }, [role])

  return (
    <Card title="总览">
      <Typography.Paragraph type="secondary">
        {role === 'admin' ? '管理视角：健康与渠道。' : '用户视角：用量概况。'}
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
        {role === 'admin' ? (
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
                <Typography.Text type="secondary">路由策略</Typography.Text>
                <Select
                  style={{ width: '100%', marginTop: 8 }}
                  value={strategy}
                  options={[
                    { value: 'weight', label: 'weight' },
                    { value: 'cost', label: 'cost' },
                    { value: 'stability', label: 'stability' },
                    { value: 'hybrid', label: 'hybrid' },
                  ]}
                  onChange={(v) => {
                    api
                      .put<{ strategy: string }>('/api/admin/routing', { strategy: v })
                      .then((r) => {
                        setStrategy(r.strategy)
                        message.success('路由策略已更新')
                      })
                      .catch((err: Error) => message.error(err.message))
                  }}
                />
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
