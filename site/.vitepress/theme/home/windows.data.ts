// Build-time data for the windows below the fold, loaded with the windows themselves.
import { read, watch } from './sampleLoader'

declare const data: Record<'test' | 'component' | 'page' | 'workflow', [number, string][]>
export { data }

export default {
  watch,
  load(files: string[]) {
    const { test, component, page } = read(files).sample()
    return { test, component, page, workflow: read(files).workflow() }
  }
}
