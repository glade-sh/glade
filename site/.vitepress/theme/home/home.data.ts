// Build-time data the page needs at once: the lines the debugger shows.
import { testName, testSummary } from './recordedOutput.js'
import { read, watch } from './sampleLoader'

declare const data: { service: [number, string][], testName: string, passed: number }
export { data }

export default {
  watch,
  load(files: string[]) {
    return { service: read(files).sample().service, testName, passed: testSummary.passed }
  }
}
