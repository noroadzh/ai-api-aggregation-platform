import { Button, Card, Form, Input, InputNumber, Select, Space, Typography, message } from 'antd'
import { useCallback, useEffect, useState } from 'react'
import { api } from '../api/client'
import { useAuth } from '../features/auth/AuthContext'
import { canMutate } from '../features/auth/types'

type RoutingView = {
  strategy: string
  alias_strategies?: Record<string, string>
  tenant_strategies?: Record<string, string>
  weights?: { w_cost: number; w_latency: number; w_success: number; w_priority: number }
}

export function RoutingPage() {
  const { session } = useAuth()
  const mutable = canMutate(session!.role)
  const [loading, setLoading] = useState(false)
  const [busy, setBusy] = useState(false)
  const [form] = Form.useForm()

  const load = useCallback(() => {
    setLoading(true)
    api
      .get<RoutingView>('/api/admin/routing')
      .then((r) => {
        form.setFieldsValue({
          strategy: r.strategy || 'weight',
          w_cost: r.weights?.w_cost ?? 1,
          w_latency: r.weights?.w_latency ?? 1,
          w_success: r.weights?.w_success ?? 1,
          w_priority: r.weights?.w_priority ?? 0.5,
          alias_strategies: JSON.stringify(r.alias_strategies ?? {}, null, 2),
          tenant_strategies: JSON.stringify(r.tenant_strategies ?? {}, null, 2),
        })
      })
      .catch((err: Error) => message.error(err.message))
      .finally(() => setLoading(false))
  }, [form])

  useEffect(() => {
    load()
  }, [load])

  async function onSave(values: Record<string, unknown>) {
    setBusy(true)
    try {
      let alias: Record<string, string> = {}
      let tenant: Record<string, string> = {}
      try {
        alias = JSON.parse(String(values.alias_strategies || '{}')) as Record<string, string>
        tenant = JSON.parse(String(values.tenant_strategies || '{}')) as Record<string, string>
      } catch {
        message.error('作用域策略必须是 JSON 对象')
        return
      }
      await api.put<RoutingView>('/api/admin/routing', {
        strategy: values.strategy,
        alias_strategies: alias,
        tenant_strategies: tenant,
        weights: {
          w_cost: Number(values.w_cost) || 0,
          w_latency: Number(values.w_latency) || 0,
          w_success: Number(values.w_success) || 0,
          w_priority: Number(values.w_priority) || 0,
        },
      })
      message.success('路由配置已保存')
      load()
    } catch (err) {
      message.error(err instanceof Error ? err.message : '保存失败')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card title="路由策略" loading={loading}>
      <Typography.Paragraph type="secondary">
        全局策略、加权评分权重（score），以及按模型别名 / 租户覆盖。只读角色可查看不可改。
      </Typography.Paragraph>
      <Form form={form} layout="vertical" onFinish={(v) => void onSave(v)} disabled={!mutable}>
        <Form.Item name="strategy" label="全局策略" rules={[{ required: true }]}>
          <Select
            options={[
              { value: 'weight', label: 'weight' },
              { value: 'cost', label: 'cost' },
              { value: 'stability', label: 'stability' },
              { value: 'hybrid', label: 'hybrid' },
              { value: 'score', label: 'score（加权）' },
            ]}
          />
        </Form.Item>
        <Space wrap size="large">
          <Form.Item name="w_cost" label="w_cost">
            <InputNumber step={0.1} />
          </Form.Item>
          <Form.Item name="w_latency" label="w_latency">
            <InputNumber step={0.1} />
          </Form.Item>
          <Form.Item name="w_success" label="w_success">
            <InputNumber step={0.1} />
          </Form.Item>
          <Form.Item name="w_priority" label="w_priority">
            <InputNumber step={0.1} />
          </Form.Item>
        </Space>
        <Form.Item name="alias_strategies" label="别名策略 JSON">
          <Input.TextArea rows={4} />
        </Form.Item>
        <Form.Item name="tenant_strategies" label="租户策略 JSON">
          <Input.TextArea rows={4} />
        </Form.Item>
        {mutable ? (
          <Button type="primary" htmlType="submit" loading={busy}>
            保存
          </Button>
        ) : null}
      </Form>
    </Card>
  )
}
