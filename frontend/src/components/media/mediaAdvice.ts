import type { MediaConfigRecord } from '@/api/media'
import type { MediaCapability } from '@/types/media'
import { incompatibility } from './protocolDisplay'

type Endpoint = { encoding?: string }
type Material = { kind?: string; role?: string; target?: string; shape?: string; encoding?: string; drop_properties?: Record<string, unknown[]>; property_rules?: unknown[] }
type Criteria = { operation: string; encoding: string; frames: boolean }
const output: Record<string, string> = { image: 'image', image_edit: 'image', gemini_image: 'image', video: 'video', audio: 'audio', speech: 'audio', chat_music: 'audio' }

export function published(row: MediaConfigRecord) {
  return row.published_config ?? row.config
}

// A template can be updated in place. Its numeric version alone is insufficient.
export function samePublication(before?: MediaConfigRecord, after?: MediaConfigRecord) {
  return !!before && !!after && before.id === after.id && before.status === after.status &&
    before.published_version === after.published_version &&
    JSON.stringify(published(before)) === JSON.stringify(published(after))
}

function endpointEncoding(row: MediaConfigRecord, operation: string) {
  const config = published(row)
  const endpoint = (config.operation_submit as Record<string, Endpoint> | undefined)?.[operation] ?? config.submit as Endpoint | undefined
  return endpoint ? endpoint.encoding || 'json' : ''
}

export function materialFields(config: Record<string, unknown>): Material[] {
  return Array.isArray(config.materials) ? config.materials.filter(rule => rule && typeof rule === 'object') : []
}

// Only recommend an explicit pair of distinct frame fields. Never infer roles
// from ordering, or suggest rules that might strip a role from a reference.
function preservesFrames(materials: Material[]) {
  const images = materials.filter(rule => rule.kind === 'image')
  if (images.some(rule => rule.drop_properties?.role?.length || rule.property_rules?.length)) return false
  const first = images.filter(rule => rule.role === 'first_frame')
  const last = images.filter(rule => rule.role === 'last_frame')
  return images.length === 2 && first.length === 1 && last.length === 1 &&
    !!first[0].target && !!last[0].target && first[0].target !== last[0].target
}

export function adviceFor(model: MediaCapability, templates: MediaConfigRecord[], criteria: Criteria) {
  const operations = model.operations.length ? model.operations : criteria.operation ? [criteria.operation] : []
  const mediaType = model.media_type || output[operations[0]] || ''
  const requested = { ...model, operations, media_type: mediaType }
  const choices = templates.flatMap(row => {
    if (incompatibility(row, requested)) return []
    const encodings = [...new Set(operations.map(op => endpointEncoding(row, op)))]
    if (criteria.encoding && (!encodings.length || encodings.some(item => item !== criteria.encoding))) return []
    const materials = materialFields(published(row))
    if (criteria.frames && !preservesFrames(materials)) return []
    return [{ row, encodings, materials }]
  })
  const eligible = !model.template_ref && !model.adapter && !!mediaType && operations.length > 0 &&
    operations.every(operation => output[operation] === mediaType)
  return { choices, operations, mediaType, eligible }
}

export function applyAdvice(model: MediaCapability, row: MediaConfigRecord, criteria: Criteria) {
  const { choices, eligible, mediaType, operations } = adviceFor(model, [row], criteria)
  if (!eligible || !choices.length || !row.published_version) return
  return {
    ...model, media_type: mediaType, operations: [...operations], enabled: false,
    template_ref: { id: row.id, version: row.published_version },
    adapter: 'template', request_format: 'unified' as const
  }
}

const aliases = [
  { source: 'seconds', target: 'duration', example: '5', videoOnly: true },
  { source: 'ratio', target: 'aspect_ratio', example: '16:9' },
  { source: 'resolution', target: 'output_resolution', example: '720p' }
]

type Rule = Record<string, unknown>
export function suggestRenames(fields: string[], operations: string[], config: Rule, custom: Rule[] = [], legacy?: unknown) {
  const base: Rule[] = Array.isArray(config.rules) ? config.rules : []
  const protectedFields = new Set<string>()
  const protect = (path: unknown) => {
    if (typeof path === 'string') protectedFields.add(path.split(/[.[]/)[0])
  }
  for (const rule of [...base, ...custom]) {
    if (!rule || rule.op === 'allow') return []
    protect(rule.source)
    protect(rule.target)
  }
  if (legacy && typeof legacy === 'object') {
    for (const [from, to] of Object.entries(legacy)) { protect(from); protect(to) }
  }
  for (const rule of materialFields(config)) protect(rule.target)
  protect(config.model_target)
  if (config.body || !operations.length || operations.some(op => !['image', 'image_edit', 'video'].includes(op))) return []
  return aliases.filter(item => fields.includes(item.target) && (!item.videoOnly || operations.every(op => op === 'video')))
    .map(({ source, target, example }) => ({
      source, target, example,
      conflict: fields.includes(source) || protectedFields.has(source) || protectedFields.has(target)
    }))
}
