import { readFile } from 'node:fs/promises'
import { Resvg } from '@resvg/resvg-wasm'
import { zipSync } from 'fflate'
import { markPoints, sampleRelief } from '../.vitepress/theme/home/points.mjs'

// The same seeded points are used for the reduced-motion image and WebGL.
export function renderPoster() {
  const dots = []
  sampleRelief(markPoints, (x, y, radius, heat, alpha, level, angle) => {
    const mix = (1 + Math.sin(angle * 1.045 + level * 1.8)) / 2
    const r = Math.round(67 + 72 * mix + heat * 46)
    const g = Math.round(199 - 101 * mix + heat * 50)
    const color = heat === 2 ? '#d9faff' : 'rgb(' + r + ',' + g + ',255)'
    dots.push('<circle cx="' + x.toFixed(2) + '" cy="' + y.toFixed(2) +
      '" r="' + radius.toFixed(2) + '" fill="' + color +
      '" opacity="' + Math.min(1, alpha).toFixed(2) + '"/>')
  })
  const svg = '<svg xmlns="http://www.w3.org/2000/svg" width="1140" height="675" viewBox="0 0 760 450">' +
    dots.join('') + '</svg>'
  const renderer = new Resvg(svg)
  const image = renderer.render()
  const png = Buffer.from(image.asPng())
  image.free()
  renderer.free()
  return png
}

// Package only the tracked project files. Running the example in place can
// leave a local database, test reports and editor preferences alongside them.
export async function sampleArchive() {
  const root = new URL('../examples/case-status/', import.meta.url)
  const classes = 'force-app/main/default/classes/'
  const files = ['glade.yml', 'sfdx-project.json']
  for (const name of ['CaseService.cls', 'CaseServiceTest.cls', 'CaseStatusController.cls']) {
    files.push(classes + name, classes + name + '-meta.xml')
  }
  const component = 'force-app/main/default/lwc/caseStatus/caseStatus'
  files.push(component + '.html', component + '.js', component + '.js-meta.xml')
  const page = 'force-app/main/default/pages/CaseStatus.page'
  files.push(page, page + '-meta.xml')
  const entries = {}
  for (const file of files) entries['case-status/' + file] = await readFile(new URL(file, root))
  return zipSync(entries, { mtime: new Date(2000, 0, 1) })
}

export async function renderLocalTrace() {
  return { 'local-trace.png': renderPoster(), 'case-status.zip': await sampleArchive() }
}
