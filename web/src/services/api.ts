export interface PlanSummary {
  id: string
  version: number
  state: string
}

type RequestOptions = Omit<RequestInit, 'body'> & { body?: unknown }

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers = new Headers(options.headers)
  headers.set('accept', 'application/json')
  if (options.body !== undefined) headers.set('content-type', 'application/json')
  const response = await fetch(path, { ...options, headers, body: options.body === undefined ? undefined : JSON.stringify(options.body) })
  if (!response.ok) throw new Error(`dispatch request failed: ${response.status}`)
  return response.status === 204 ? (undefined as T) : response.json() as Promise<T>
}

export function confirmPlan(planId: string, version: number) {
  return request<PlanSummary>(`/api/v1/plans/${encodeURIComponent(planId)}/confirm`, {
    method: 'POST',
    body: { version },
  })
}

export function listDemands(filters: Record<string, string> = {}) {
  const query = new URLSearchParams(filters).toString()
  return request<{ items: unknown[] }>(`/api/v1/demands${query ? `?${query}` : ''}`)
}
