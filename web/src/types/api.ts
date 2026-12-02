export type Channel = {
  id: string
  name: string
  provider: 'openai' | 'anthropic' | string
  base_url: string
  weight: number
  priority: number
  enabled: boolean
  group?: string
  capabilities?: string[]
}

export type PriceItem = {
  model_alias: string
  channel_id?: string
  currency: string
  prompt_micro_per_1k: number
  completion_micro_per_1k: number
  cost_prompt_micro_per_1k?: number
  cost_completion_micro_per_1k?: number
}

export type PriceBook = {
  id: string
  version: string
  items: PriceItem[]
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
  project_id?: string
  status: 'active' | 'disabled' | 'revoked' | string
  created_at: string
  max_requests: number
  max_tokens: number
  max_amount_micro: number
  allowed_models?: string[]
  allowed_ips?: string[]
  expires_at?: string
  used_requests: number
  used_tokens: number
  used_amount_micro: number
  last_used_at?: string
}

export type Project = {
  id: string
  tenant_id: string
  department_id?: string
  name: string
  max_requests: number
  max_tokens: number
  created_at: string
}

export type Department = {
  id: string
  tenant_id: string
  name: string
  max_requests?: number
  max_tokens?: number
  created_at: string
}

export type UsageRow = {
  request_id: string
  model_alias: string
  channel_id: string
  prompt_tokens: number
  completion_tokens: number
  status: string
  created_at?: string
  latency_ms?: number
}

export type UsageSummary = {
  request_count: number
  prompt_tokens: number
  completion_tokens: number
  currency: 'USD' | 'CNY' | string
  amount_micro: number
  rows?: UsageRow[]
}

export type Invoice = {
  id: string
  period: string
  currency: 'USD' | 'CNY' | string
  amount_micro: number
  amount_display_minor?: number
  status: 'draft' | 'issued' | 'paid' | string
}

export type AuditEntry = {
  id: string
  actor: string
  action: string
  target: string
  payload_digest?: string
  created_at: string
}
