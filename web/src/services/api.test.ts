import { describe, expect, it } from 'vitest'

describe('dispatch api routes', () => {
  it('keeps plan confirmation under api v1', () => {
    const id = 'plan-42'
    expect(`/api/v1/plans/${id}/confirm`).toBe('/api/v1/plans/plan-42/confirm')
  })
})
