export type Channel = {
  id: string
  name: string
  provider: 'openai' | 'anthropic'
  base_url: string
  weight: number
  priority: number
  enabled: boolean
}

export type ModelAlias = {
  id: string
  alias: string
  channel_ids: string[]
  description: string
}

export type ApiKey = {
  id: string
  name: string
  prefix: string
  status: 'active' | 'revoked'
  created_at: string
}

export type UsageRow = {
  request_id: string
  model_alias: string
  channel_id: string
  prompt_tokens: number
  completion_tokens: number
  status: 'ok' | 'error'
  created_at: string
}

export type UsageSummary = {
  request_count: number
  prompt_tokens: number
  completion_tokens: number
  currency: 'USD' | 'CNY'
  amount_micro: number
}

export type Invoice = {
  id: string
  period: string
  currency: 'USD' | 'CNY'
  amount_micro: number
  status: 'draft' | 'issued' | 'paid'
}
