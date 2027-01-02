import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { newMediaCapability } from '@/types/media'
import type { MediaConfigRecord } from '@/api/media'
import { adviceFor, applyAdvice, samePublication, suggestRenames } from '../mediaAdvice'
import { collectChannelModels } from '../channelModelSync'
import MediaFieldAdvice from '../MediaFieldAdvice.vue'
import { protocolName } from '../protocolDisplay'
import MediaConversionSummary from '../MediaConversionSummary.vue'

function template(id: string, config: Record<string, unknown> = {}): MediaConfigRecord {
  return { id, version: 1, published_version: 1, status: 'enabled', config: {
    operations: ['image_edit'], media_types: ['image'], submit: { encoding: 'json' }, ...config
  } }
}
const criteria = { operation: 'image_edit', encoding: '', frames: false }

describe('local template suggestions', () => {
  it('does not infer a protocol from a name or guess between compatible encodings', () => {
    const cap = newMediaCapability('image-edit-json')
    const templates = [template('one'), template('two', { submit: { encoding: 'multipart' } }), { ...template('disabled'), status: 'disabled' }]
    expect(adviceFor(cap, templates, { ...criteria, operation: '' }).eligible).toBe(false)
    expect(adviceFor(cap, templates, criteria).choices.map(item => item.row.id)).toEqual(['one', 'two'])
    expect(adviceFor(cap, templates, { ...criteria, encoding: 'json' }).choices.map(item => item.row.id)).toEqual(['one'])
  })

  it('uses operation-specific encoding and preserves mappings and rules on explicit adoption', () => {
    const cap = newMediaCapability('public')
    cap.upstream_model = 'manual-provider'
    cap.template_rules = [{ phase: 'semantic', op: 'default', target: 'example', value: false }]
    const row = template('hybrid', { operation_submit: { image_edit: { encoding: 'multipart' } } })
    const draft = applyAdvice(cap, row, { ...criteria, encoding: 'multipart' })
    expect(draft).toMatchObject({ enabled: false, media_type: 'image', operations: ['image_edit'], template_ref: { id: 'hybrid', version: 1 }, upstream_model: 'manual-provider', template_rules: cap.template_rules })
    expect(cap.template_ref).toBeUndefined()
    expect(applyAdvice(draft!, template('other'), criteria)).toBeUndefined()
    expect(samePublication(row, { ...row, config: { ...row.config, submit: { path: '/different' } } })).toBe(false)
  })

  it('never recommends discarding a frame role or merging both into one field', () => {
    const frame = (role: string) => ({ kind: 'image', target: role, role })
    const first = frame('first_frame'), last = frame('last_frame')
    const options = { operations: ['video'], media_types: ['video'] }
    const choices = adviceFor(newMediaCapability('x'), [
      template('both', { ...options, materials: [first, last] }),
      template('one', { ...options, materials: [first] }),
      template('same', { ...options, materials: [first, { ...last, target: first.target }] }),
      template('lossy', { ...options, materials: [first, { ...last, drop_properties: { role: ['last_frame'] } }] })
    ], { ...criteria, operation: 'video', frames: true }).choices
    expect(choices.map(item => item.row.id)).toEqual(['both'])
  })
})

describe('channel model sync', () => {
  const account = (id: number, group: number, model: string, media_type: string) => ({
    id, group_ids: [group], extra: { media_models: [{ model, media_type }] }
  })
  it('uses all pages, keeps exact case and excludes cross-group rows and conflicting types', async () => {
    const items = [
      account(1, 4, 'A', 'audio'), account(2, 5, 'A', 'video'),
      account(3, 4, 'a', 'image'), account(4, 4, 'A', 'audio'),
      account(5, 4, 'conflict', 'video'), account(6, 4, 'conflict', 'image')
    ]
    const preview = await collectChannelModels([4], async page => ({ items: items.slice((page - 1) * 2, page * 2), total: items.length }))
    expect(preview).toEqual({ candidates: [{ name: 'A', mediaType: 'audio' }, { name: 'a', mediaType: 'image' }], conflicts: ['conflict'] })
  })
  it('does not return partial suggestions for a stalled page', async () => {
    expect(await collectChannelModels([4], async () => ({ items: [account(1, 4, 'A', 'image')], total: 2 }))).toBeNull()
  })
})

describe('free preview summary', () => {
  it('distinguishes an incomplete measurement from a zero quote without exposing private input', async () => {
    const result = { pricing: { maximum_charge: 0 }, request_complete: false,
      override_diff: [{ path: 'prompt', before: 'hidden-in-summary', after: 'new-input' }] }
    const wrapper = mount(MediaConversionSummary, { props: { result } })
    expect(wrapper.text()).toContain('尚待验证')
    expect(wrapper.text()).not.toContain('hidden-in-summary')
    expect(wrapper.text()).not.toContain('$0')
    await wrapper.setProps({ result: { ...result, request_complete: true } })
    expect(wrapper.text()).toContain('$0')
  })
})

describe('field mapping recommendations', () => {
  it('requires selection, appends only wire renames and supports undo', async () => {
    const existing = [{ phase: 'semantic', op: 'default', target: 'quality', value: 'standard' }]
    const wrapper = mount(MediaFieldAdvice, { props: { operations: ['video'], config: {}, modelValue: existing } })
    await wrapper.get('[data-testid="mapping-fields"]').setValue('duration, aspect_ratio, model, role')
    expect(wrapper.findAll('input[type=checkbox]')).toHaveLength(2)
    await wrapper.get('input[value="duration"]').setValue(true)
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    await wrapper.get('[data-testid="mapping-apply"]').trigger('click')
    const next = wrapper.emitted('update:modelValue')![0][0] as Record<string, unknown>[]
    expect(next).toEqual([...existing, { phase: 'wire', op: 'rename', source: 'seconds', target: 'duration' }])
    await wrapper.setProps({ modelValue: next })
    await wrapper.get('[data-testid="mapping-undo"]').trigger('click')
    expect(wrapper.emitted('update:modelValue')![1][0]).toEqual(existing)
    wrapper.unmount()
  })

  it('blocks overlapping paths, legacy overrides, unsupported operations, and custom bodies', () => {
    const fields = ['duration', 'aspect_ratio', 'output_resolution']
    const config = { rules: [{ phase: 'wire', op: 'copy', source: 'x', target: 'duration[0].value' }] }
    const candidates = suggestRenames(fields, ['video'], config, [], { ratio: 'other' })
    expect(candidates.map(item => item.conflict)).toEqual([true, true, false])
    expect(suggestRenames(fields, ['speech'], {})).toEqual([])
    expect(suggestRenames(fields, ['video'], { body: { manual: true } })).toEqual([])
    expect(suggestRenames(['duration', 'seconds'], ['video'], {})[0].conflict).toBe(true)
  })

  it('translates built-in templates but preserves custom names', () => {
    const row = { ...template('image-edit-json', { name: '原始' }), builtin_current: { name: '原始' } }
    expect(protocolName(row, true, true)).toContain('Image editing')
    row.config.name = 'My own template'
    expect(protocolName(row, true, true)).toBe('My own template')
  })
})
