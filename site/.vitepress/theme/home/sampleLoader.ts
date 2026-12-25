// What the home page's build-time data files share: the sample project the site ships, and the CI
// guide's workflow. Each data file takes its own part, so each chunk carries only what it shows.
import { readFileSync } from 'node:fs'
import { sampleCode, sampleFiles, workflowCode } from './sampleCode.js'

const root = '/force-app/main/default/'

export const watch = [
  '../../../examples/case-status/force-app/main/default/**/*.{cls,html,js,page}',
  '../../../docs-src/guide/workflows/ci.md',
  '../../../release-manifest.json'
]

export function read(files: string[]) {
  const file = (ending: string) => {
    const found = files.find(name => name.replaceAll('\\', '/').endsWith(ending))
    if (!found) throw new Error(`home page: ${ending} is missing`)
    return readFileSync(found, 'utf8')
  }
  return {
    sample: () => sampleCode(path => {
      if (!Object.values(sampleFiles).includes(path)) throw new Error(`home page: ${path} is not a sample file`)
      return file(root + path)
    }),
    workflow: () => workflowCode(file('/guide/workflows/ci.md'), JSON.parse(file('/release-manifest.json')).version)
  }
}
