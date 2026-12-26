const examples = {
  'owner/repo#225': {
    arg: 'owner/repo#225',
    output: 'https://github.com/owner/repo/issues/225',
    rule: 'github-repo-ref-public',
    handler: 'browser',
    note: 'The issue or PR in that repository, without an API call.',
  },
  ':3000': {
    arg: ':3000',
    output: 'http://localhost:3000',
    rule: 'port',
    handler: 'browser',
    note: 'The dev server you just started.',
  },
  ':ghfs@main': {
    arg: ':ghfs@main',
    output: 'http://localhost:3000',
    rule: 'localhost-project',
    handler: 'browser',
    note: 'The ghfs dev server on branch main, resolved through lo.',
  },
  'src/app.ts:42': {
    arg: 'src/app.ts:42',
    output: '/Users/you/code/app/src/app.ts:42',
    rule: 'path-line',
    handler: 'editor',
    note: 'That file at line 42, in your configured editor.',
  },
  ':.': {
    arg: ':.',
    output: 'http://localhost:3001',
    rule: 'localhost-project',
    handler: 'browser',
    note: 'The server in the repository or worktree you are standing in.',
  },
}

const argEl = document.querySelector('#demo-arg')
const outputEl = document.querySelector('#demo-output')
const ruleEl = document.querySelector('#demo-rule')
const handlerEl = document.querySelector('#demo-handler')
const noteEl = document.querySelector('#demo-note')
const resultEl = document.querySelector('#demo-result')
const chips = [...document.querySelectorAll('.chip')]

function renderExample(key) {
  const example = examples[key]
  if (!example || !argEl || !outputEl) return

  for (const chip of chips)
    chip.classList.toggle('is-active', chip.dataset.example === key)

  if (!resultEl) {
    fill(example)
    return
  }

  resultEl.classList.add('is-swapping')
  window.setTimeout(() => {
    fill(example)
    resultEl.classList.remove('is-swapping')
  }, 130)
}

function fill(example) {
  argEl.textContent = example.arg
  outputEl.textContent = example.output
  ruleEl.textContent = example.rule
  handlerEl.textContent = example.handler
  noteEl.textContent = example.note
}

for (const chip of chips) {
  chip.addEventListener('click', () => renderExample(chip.dataset.example))
}

async function writeClipboard(text) {
  if (navigator.clipboard?.writeText) {
    await navigator.clipboard.writeText(text)
    return
  }
  const area = document.createElement('textarea')
  area.value = text
  area.setAttribute('readonly', '')
  area.style.position = 'fixed'
  area.style.opacity = '0'
  document.body.append(area)
  area.select()
  document.execCommand('copy')
  area.remove()
}

for (const button of document.querySelectorAll('[data-copy]')) {
  button.addEventListener('click', async () => {
    const original = button.textContent
    try {
      await writeClipboard(button.dataset.copy)
      button.textContent = 'Copied'
    }
    catch {
      button.textContent = 'Copy failed'
    }
    window.setTimeout(() => {
      button.textContent = original
    }, 1500)
  })
}

const revealNodes = [...document.querySelectorAll('[data-reveal]')]
const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches

if (!reducedMotion && 'IntersectionObserver' in window) {
  const observer = new IntersectionObserver((entries) => {
    for (const entry of entries) {
      if (!entry.isIntersecting) continue
      entry.target.classList.add('is-visible')
      observer.unobserve(entry.target)
    }
  }, { rootMargin: '0px 0px -8% 0px', threshold: 0.08 })

  for (const node of revealNodes)
    observer.observe(node)
}
else {
  for (const node of revealNodes)
    node.classList.add('is-visible')
}
