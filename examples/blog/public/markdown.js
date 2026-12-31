// A small Markdown subset for this standalone starter. Build only known DOM
// elements so raw HTML, attributes and unsupported syntax stay reader text.
function inline(node, text, depth = 0) {
  if (depth >= 4) return node.append(text)
  const syntax = /`([^`\n]+)`|\[([^\]\n]+)\]\((https?:\/\/[^\s)]+)\)|\*\*([^\n]+?)\*\*|__([^\n]+?)__|\*([^*\n]+)\*|\b_([^_\n]+)_\b/gi
  let offset = 0
  for (const match of text.matchAll(syntax)) {
    const [literal, code, label, href, bold, strong, italic, emphasis] = match
    node.append(text.slice(offset, match.index))
    offset = match.index + literal.length
    const item = document.createElement(code ? 'code' : href ? 'a' : bold || strong ? 'strong' : 'em')
    if (href) {
      if (!URL.canParse(href)) {
        node.append(literal)
        continue
      }
      item.href = href
      item.rel = 'noreferrer'
      item.textContent = label
    } else if (code) item.textContent = code
    else inline(item, bold || strong || italic || emphasis, depth + 1)
    node.append(item)
  }
  node.append(text.slice(offset))
}

export function markdown(source) {
  const root = document.createElement('div')
  root.className = 'markdown'
  const lines = source.replace(/\r\n?/g, '\n').split('\n')
  let block
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i]
    const heading = /^(#{1,6})\s+(.+)/.exec(line)
    const list = /^([-*+]|\d+\.)\s+(.+)/.exec(line)
    if (!line.trim()) block = undefined
    else if (line.startsWith('```')) {
      const start = ++i
      while (i < lines.length && lines[i].trim() !== '```') i++
      const pre = document.createElement('pre')
      const code = document.createElement('code')
      code.textContent = lines.slice(start, i).join('\n')
      pre.append(code)
      root.append(pre)
      block = undefined
    } else if (heading) {
      const h = document.createElement('h' + Math.min(6, heading[1].length + 2))
      inline(h, heading[2])
      root.append(h)
      block = undefined
    } else if (/^(-{3,}|\*{3,})$/.test(line)) {
      root.append(document.createElement('hr'))
      block = undefined
    } else {
      const tag = list ? (list[1].endsWith('.') ? 'ol' : 'ul') : line.startsWith('>') ? 'blockquote' : 'p'
      if (block?.localName !== tag) {
        block = document.createElement(tag)
        root.append(block)
      }
      if (list) {
        const item = document.createElement('li')
        inline(item, list[2])
        block.append(item)
      } else {
        if (block.hasChildNodes()) block.append('\n')
        inline(block, line.replace(/^> ?/, ''))
      }
    }
  }
  return root
}
