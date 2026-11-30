import type { ApiKey, Channel, Invoice, ModelAlias, UsageRow, UsageSummary } from '../types/api'

export const mockChannels: Channel[] = [
  {
    id: 'ch_openai',
    name: 'OpenAI 主渠道',
    provider: 'openai',
    base_url: 'https://api.openai.com',
    weight: 100,
    priority: 10,
    enabled: true,
  },
  {
    id: 'ch_openai_backup',
    name: 'OpenAI 备份',
    provider: 'openai',
    base_url: 'https://api.openai.com',
    weight: 50,
    priority: 1,
    enabled: true,
  },
  {
    id: 'ch_anthropic',
    name: 'Anthropic',
    provider: 'anthropic',
    base_url: 'https://api.anthropic.com',
    weight: 100,
    priority: 10,
    enabled: true,
  },
]

export const mockModels: ModelAlias[] = [
  {
    id: 'ma_gpt',
    alias: 'gpt-demo',
    channel_ids: ['ch_openai', 'ch_openai_backup'],
    description: '演示用 GPT 别名，含 failover',
  },
  {
    id: 'ma_claude',
    alias: 'claude-demo',
    channel_ids: ['ch_anthropic'],
    description: 'Anthropic Messages 映射',
  },
]

export let mockKeys: ApiKey[] = [
  {
    id: 'key_1',
    name: '默认生产',
    prefix: 'sk-live',
    status: 'active',
    created_at: '2026-11-20T08:00:00Z',
  },
]

export const mockUsageSummary: UsageSummary = {
  request_count: 1284,
  prompt_tokens: 420_100,
  completion_tokens: 188_240,
  currency: 'USD',
  amount_micro: 12_450_000,
}

export const mockUsageRows: UsageRow[] = [
  {
    request_id: 'req_01HXYZ',
    model_alias: 'gpt-demo',
    channel_id: 'ch_openai',
    prompt_tokens: 120,
    completion_tokens: 48,
    status: 'ok',
    created_at: '2026-11-30T02:10:00Z',
  },
  {
    request_id: 'req_01HXYA',
    model_alias: 'claude-demo',
    channel_id: 'ch_anthropic',
    prompt_tokens: 80,
    completion_tokens: 64,
    status: 'ok',
    created_at: '2026-11-30T02:08:00Z',
  },
  {
    request_id: 'req_01HXYB',
    model_alias: 'gpt-demo',
    channel_id: 'ch_openai_backup',
    prompt_tokens: 40,
    completion_tokens: 0,
    status: 'error',
    created_at: '2026-11-30T01:55:00Z',
  },
]

export const mockInvoices: Invoice[] = [
  {
    id: 'inv_202611',
    period: '2026-11',
    currency: 'USD',
    amount_micro: 12_450_000,
    status: 'issued',
  },
  {
    id: 'inv_202610',
    period: '2026-10',
    currency: 'USD',
    amount_micro: 9_870_000,
    status: 'paid',
  },
]

export function createMockKey(name: string): { key: ApiKey; plaintext: string } {
  const suffix = Math.random().toString(36).slice(2, 10)
  const plaintext = `sk-demo-${suffix}`
  const key: ApiKey = {
    id: `key_${Date.now()}`,
    name,
    prefix: plaintext.slice(0, 7),
    status: 'active',
    created_at: new Date().toISOString(),
  }
  mockKeys = [key, ...mockKeys]
  return { key, plaintext }
}

export function revokeMockKey(id: string): void {
  mockKeys = mockKeys.map((k) => (k.id === id ? { ...k, status: 'revoked' } : k))
}

export function toggleMockChannel(id: string): void {
  const ch = mockChannels.find((c) => c.id === id)
  if (ch) ch.enabled = !ch.enabled
}
