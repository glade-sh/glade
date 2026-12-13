import { withBase } from 'vitepress'

export function setupCommandFilter() {
  document.querySelectorAll<HTMLInputElement>('[data-command-filter]').forEach((input) => {
    if (input.dataset.enhanced === 'true') return

    const targetSelector = input.dataset.commandFilter || '.docs-command-card'
    const cards = Array.from(document.querySelectorAll<HTMLElement>(targetSelector))
    let result = input.parentElement?.querySelector<HTMLElement>('[data-command-filter-status]')
    if (!result) {
      result = document.createElement('p')
      result.dataset.commandFilterStatus = ''
      result.className = 'docs-command-filter-status'
      result.setAttribute('role', 'status')
      result.setAttribute('aria-live', 'polite')
      input.insertAdjacentElement('afterend', result)
    }

    const update = () => {
      const query = input.value.trim().toLowerCase()
      let visible = 0

      cards.forEach((card) => {
        const haystack = card.textContent?.toLowerCase() || ''
        card.hidden = query.length > 0 && !haystack.includes(query)
        if (!card.hidden) visible += 1
      })
      result!.textContent = query.length > 0
        ? `${visible} command group${visible === 1 ? '' : 's'} match “${input.value.trim()}”.${visible === 0 ? ' Try a different command or browse the full list.' : ''}`
        : `${visible} command groups available.`
    }

    input.dataset.enhanced = 'true'
    input.addEventListener('input', update)
    update()
  })
}

export function setupCommandLookup() {
  document.querySelectorAll<HTMLInputElement>('[data-command-lookup]').forEach((input) => {
    if (input.dataset.enhanced === 'true') return
    const article = input.closest('.vp-doc')
    if (!article) return
    // Index the rendered reference itself so results cannot drift from its anchors.
    const sections = Array.from(article.querySelectorAll<HTMLElement>('h2[id], h3[id]')).map((heading) => {
      const fragments: string[] = []
      let sibling = heading.nextElementSibling
      while (sibling && !/^H[23]$/.test(sibling.tagName)) {
        fragments.push(sibling.textContent || '')
        sibling = sibling.nextElementSibling
      }
      return { id: heading.id, title: heading.textContent?.replace(/[\u200B-\u200D\uFEFF]/g, '').replace(/\s*#\s*$/, '').trim() || '', text: fragments.join(' ').replace(/\s+/g, ' ') }
    })
    const status = document.createElement('p')
    status.dataset.commandLookupStatus = ''
    status.setAttribute('role', 'status')
    status.setAttribute('aria-live', 'polite')
    const results = document.createElement('ul')
    results.className = 'docs-command-lookup-results'
    results.setAttribute('aria-label', 'Command and flag matches')
    results.tabIndex = 0
    results.hidden = true
    input.insertAdjacentElement('afterend', status)
    status.insertAdjacentElement('afterend', results)
    const update = () => {
      const needle = input.value.trim().toLowerCase()
      results.replaceChildren()
      results.hidden = !needle
      if (!needle) {
        status.textContent = 'Search command names, flags, and reference details. The complete reference stays below.'
        return
      }
      const terms = needle.split(/\s+/)
      const command = sections.find(({ title }) => {
        const name = title.toLowerCase()
        return name.startsWith('glade ') && needle.startsWith(name + ' ')
      })
      const matches = sections.flatMap((section) => {
        const title = section.title.toLowerCase()
        const body = section.text.toLowerCase()
        const index = `${title} ${body}`
        if (!terms.every((term) => index.includes(term))) return []
        let rank = index.includes(needle) ? 3 : 4
        if (title === needle || title === `glade ${needle}`) rank = 0
        else if (section === command) rank = 1
        else if (terms.every((term) => title.includes(term))) rank = 2
        return [{ ...section, body, rank }]
      }).sort((a, b) => a.rank - b.rank)
      status.textContent = matches.length === 1
        ? `1 reference section matches “${input.value.trim()}”.`
        : `${matches.length} reference sections match “${input.value.trim()}”.`
      results.hidden = matches.length === 0
      if (!matches.length) {
        const reference = document.createElement('a')
        reference.href = command ? '#' + command.id : '#common-flags'
        reference.textContent = command ? 'see ' + command.title : 'browse flags'
        const workflows = document.createElement('a')
        workflows.href = withBase('/guide/workflows')
        workflows.textContent = 'choose a workflow'
        status.append(' Try a command name or a shorter flag, ', reference, ', or ', workflows, '.')
      }
      for (const match of matches) {
        const item = document.createElement('li')
        const link = document.createElement('a')
        link.href = `#${match.id}`
        link.textContent = match.title
        const detail = document.createElement('p')
        const phraseMatch = match.body.indexOf(needle)
        const termMatch = terms.slice().reverse().map((term) => match.body.indexOf(term)).find((index) => index >= 0) ?? 0
        const offset = Math.max(0, (phraseMatch >= 0 ? phraseMatch : termMatch) - 60)
        detail.textContent = `${offset ? '…' : ''}${match.text.slice(offset, offset + 140)}${match.text.length > offset + 140 ? '…' : ''}`
        item.append(link, detail)
        results.append(item)
      }
    }
    input.dataset.enhanced = 'true'
    input.addEventListener('input', update)
    update()
  })
}
