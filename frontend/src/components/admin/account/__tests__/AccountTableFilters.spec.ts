import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import AccountTableFilters from '../AccountTableFilters.vue'
import Select from '@/components/common/Select.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('scheduling switch filter', () => {
  it('keeps false and clears only conflicting status or switch filters', async () => {
    const wrapper = mount(AccountTableFilters, {
      props: { searchQuery: '', filters: { platform: 'openai', status: 'active' } },
      global: { stubs: { Select: true, SearchInput: true } }
    })
    const [, , status, schedule] = wrapper.findAllComponents(Select)
    const changes = () => wrapper.emitted('update:filters')!.at(-1)![0] as Record<string, unknown>
    schedule.vm.$emit('update:modelValue', false)
    expect(changes()).toEqual({ platform: 'openai', status: '', schedulable: false })
    await wrapper.setProps({ filters: changes() })
    expect(schedule.props('modelValue')).toBe(false)
    status.vm.$emit('update:modelValue', 'error')
    expect(changes()).toMatchObject({ status: 'error', schedulable: false })
    status.vm.$emit('update:modelValue', 'active')
    expect(changes()).toMatchObject({ status: 'active', schedulable: undefined })
    await wrapper.setProps({ filters: { status: 'unschedulable' } })
    schedule.vm.$emit('update:modelValue', true)
    expect(changes()).toEqual({ status: '', schedulable: true })
    wrapper.unmount()
  })
})
