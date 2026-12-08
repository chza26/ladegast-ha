import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import PayForm from './PayForm.vue'

describe('PayForm', () => {
  it('prefills the amount due and confirms it', async () => {
    const w = mount(PayForm, { props: { dueEUR: 20.77 } })
    expect((w.find('input').element as HTMLInputElement).value).toBe('20.77')
    expect(w.find('[data-testid="pay-diff"]').text()).toBe('Passt genau.')
    await w.find('form').trigger('submit')
    expect(w.emitted('confirm')).toEqual([[20.77]])
  })

  it('explains what happens with a difference (comma allowed)', async () => {
    const w = mount(PayForm, { props: { dueEUR: 20.77 } })
    await w.find('input').setValue('20,00')
    expect(w.find('[data-testid="pay-diff"]').text()).toContain('0,77')
    expect(w.find('[data-testid="pay-diff"]').text()).toContain('bleiben offen')
    await w.find('input').setValue('25')
    expect(w.find('[data-testid="pay-diff"]').text()).toContain('4,23')
    expect(w.find('[data-testid="pay-diff"]').text()).toContain('Guthaben')
    await w.find('form').trigger('submit')
    expect(w.emitted('confirm')).toEqual([[25]])
  })

  it('rejects invalid input', async () => {
    const w = mount(PayForm, { props: { dueEUR: 5 } })
    await w.find('input').setValue('abc')
    await w.find('form').trigger('submit')
    expect(w.emitted('confirm')).toBeUndefined()
  })
})
