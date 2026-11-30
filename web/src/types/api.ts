export type Channel = {
  id: string
  name: string
  provider: 'openai' | 'anthropic'
  base_url: string
  enabled: boolean
}

export type ApiKey = {
  id: string
  name: string
  prefix: string
  status: 'active' | 'revoked'
  created_at: string
}

export type UsageSummary = {
  request_count: number
  prompt_tokens: number
  completion_tokens: number
  currency: 'USD' | 'CNY'
  amount_micro: number
}
