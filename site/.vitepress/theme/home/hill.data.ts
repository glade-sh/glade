// Build-time data for the picture: the call stack on the hill, base row first, and the sample test's run for the closing hill. It travels in the picture's chunk.
import { testCommand, testName, testSummary } from './recordedOutput.js'
import { read, watch } from './sampleLoader'

declare const data: { stack: { label: string, code: string, alt?: { label: string, code: string } }[], result: string[] }
export { data }

export default {
  watch,
  load(files: string[]) {
    const run = `${testSummary.selected} selected, ${testSummary.passed} passed, ${testSummary.failed} failed`
    return { stack: read(files).sample().stack, result: ['', testName, run, testCommand] }
  }
}
