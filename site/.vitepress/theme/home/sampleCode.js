// Turns the sample project's files into the code the home page shows: highlighted lines, and the
// call stack set on the hill. Nothing is typed by hand, and a line the page relies on that is no
// longer there fails the build.

const escape = s => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
const span = (kind, s) => `<span class="${kind}">${escape(s)}</span>`

function apex(line) {
  const token = /('(?:[^'\\]|\\.)*')|(@\w+)|\b(public|private|static|class|new|return|with|sharing|void|get|set|this)\b|\b(insert|SELECT|FROM|WHERE|LIMIT)\b|\b(Case|String|Assert|CaseService|CaseServiceTest|CaseStatusController)\b|\b([a-zA-Z_]\w*)(?=\()|(=|:)|([{}()\[\];,.])|(\d+)|([a-zA-Z_]\w*|\s+|.)/g
  let html = '', m
  while ((m = token.exec(line))) {
    const kind = m[1] ? 's' : m[2] ? 'a' : m[3] || m[4] ? 'k' : m[5] ? 't' : m[6] ? 'f' : m[7] || m[8] ? 'p' : m[9] ? 'n' : null
    html += kind ? span(kind, m[0]) : escape(m[0])
  }
  return html
}

function markup(line) {
  const token = /(<\/?[\w:-]+|\/?>)|([\w:-]+(?:\.\w+)?)(?==)|("[^"]*")|(\{[^}]*\})|(=)|([^<>"={}\s\/]+|\s+|.)/g
  let html = '', m
  while ((m = token.exec(line))) {
    const kind = m[3] ? 's' : m[1] ? 'k' : m[2] ? 't' : m[4] ? 'f' : m[5] ? 'p' : null
    html += kind ? span(kind, m[0]) : escape(m[0])
  }
  return html
}

// keys, quoted text, shell variables and list dashes are all a short workflow file needs
function yaml(line) {
  const token = /(#.*$)|^(- )?([\w-]+)(:)(?=\s|$)|('[^']*'|"[^"]*")|(\$\{?\w+\}?)|(^- |[\[\]|>])|([^'"$#\[\]|>]+|.)/g
  let html = '', m
  while ((m = token.exec(line))) {
    if (m[3]) html += (m[2] ? span('p', m[2]) : '') + span('k', m[3]) + span('p', m[4])
    else {
      const kind = m[1] ? 'p' : m[5] ? 's' : m[6] ? 't' : m[7] ? 'p' : null
      html += kind ? span(kind, m[0]) : escape(m[0])
    }
  }
  return html
}

// each shown line as [indent, highlighted html]
const shown = (text, highlight) => text.replace(/\n+$/, '').split('\n').map(line => {
  const indent = line.match(/^ */)[0].length
  return [indent, highlight(line.slice(indent)) || ' ']
})

// the first yaml block of the CI guide, with the release filled in as the site's pages fill it
export function workflowCode(markdown, version) {
  const block = markdown.replace(/\r\n/g, '\n').match(/^```yaml\n([\s\S]*?)^```$/m)?.[1]
  if (!block?.includes('glade test')) throw new Error('home page: the CI guide no longer has a yaml workflow that runs glade test')
  return shown(block.replaceAll('%GLADE_VERSION%', version), yaml)
}

// a long tag goes one attribute to a line, as a formatter would write it, so no line wraps
const breakTags = source => source.replace(/^( *)<([\w-]+) ([^\n]*)><\/\2>$/gm, (whole, indent, tag, attributes) =>
  whole.length <= 80 ? whole
    : `${indent}<${tag}\n${attributes.match(/[\w:-]+=("[^"]*"|\{[^}]*\})/g).map(a => indent + '  ' + a).join('\n')}\n${indent}></${tag}>`)

export const sampleFiles = {
  service: 'classes/CaseService.cls',
  test: 'classes/CaseServiceTest.cls',
  controller: 'classes/CaseStatusController.cls',
  component: 'lwc/caseStatus/caseStatus.html',
  componentScript: 'lwc/caseStatus/caseStatus.js',
  page: 'pages/CaseStatus.page'
}

// read(path) returns the text of a file under the sample's force-app/main/default
export function sampleCode(read) {
  const lines = path => read(path).replace(/\r\n/g, '\n').replace(/\n+$/, '').split('\n')
  // line n of a file, which must still hold the text the page talks about
  const at = (path, n, needs) => {
    const code = lines(path)[n - 1]?.trim()
    if (!code?.includes(needs)) throw new Error(`home page: ${path} line ${n} no longer contains "${needs}"`)
    return { label: `${path.split('/').pop()}:${n}`, code }
  }
  const holds = (path, needs) => {
    if (!read(path).includes(needs)) throw new Error(`home page: ${path} no longer contains "${needs}"`)
  }

  const { service, test, controller, component, componentScript, page } = sampleFiles
  // the debugger stops on lines 3 to 5 of the service; line 5 of the test calls it, 6 and 7 assert
  at(service, 3, 'new Case'); at(service, 4, 'insert ticket'); at(service, 5, 'return')
  at(test, 5, 'CaseService.createCase'); at(test, 6, 'Assert.'); at(test, 7, 'Assert.')
  for (const path of [component, page]) { holds(path, 'Create case'); holds(path, 'Saved with status') }

  // one press of "Create case" on the Lightning web component, base of the stack first. Where the
  // button's markup is too long for its arc, the handler it names stands in: just as true
  const stack = [
    { ...at(component, 4, 'lightning-button'), alt: at(componentScript, 7, 'handleClick') },
    at(componentScript, 8, 'createCase('),
    at(controller, 10, 'CaseService.createCase'),
    at(service, 4, 'insert ticket')
  ]

  return {
    stack,
    service: shown(read(service), apex),
    test: shown(read(test), apex),
    component: shown(breakTags(read(component)), markup),
    page: shown(read(page), markup)
  }
}
