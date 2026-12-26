export type CodeTokenKind = 'plain' | 'comment' | 'variable' | 'number' | 'string' | 'keyword'

export interface CodeToken {
  kind: CodeTokenKind
  value: string
}

interface LanguageProfile {
  keywords: Set<string>
  lineComments: string[]
  blockComment?: readonly [string, string]
  quotes: string[]
  escape?: string
  command?: RegExp
  key?: RegExp
  variable?: RegExp
  commentLine?: RegExp
}

const commonKeywords = ['true', 'false', 'null', 'nil', 'None', 'True', 'False', 'undefined']

const keywordSets: Record<string, string[]> = {
  go: [
    'package',
    'import',
    'func',
    'var',
    'const',
    'type',
    'struct',
    'interface',
    'map',
    'chan',
    'go',
    'defer',
    'if',
    'else',
    'for',
    'range',
    'switch',
    'case',
    'default',
    'break',
    'continue',
    'return',
    'select',
    'fallthrough',
    'goto',
    'make',
    'new',
  ],
  python: [
    'def',
    'class',
    'import',
    'from',
    'as',
    'if',
    'elif',
    'else',
    'for',
    'while',
    'in',
    'is',
    'not',
    'and',
    'or',
    'return',
    'yield',
    'try',
    'except',
    'finally',
    'with',
    'lambda',
    'pass',
    'break',
    'continue',
    'raise',
    'async',
    'await',
    'assert',
    'del',
    'global',
    'nonlocal',
    'match',
    'case',
  ],
  c: [
    'auto',
    'break',
    'case',
    'char',
    'const',
    'continue',
    'default',
    'do',
    'double',
    'else',
    'enum',
    'extern',
    'float',
    'for',
    'goto',
    'if',
    'inline',
    'int',
    'long',
    'register',
    'return',
    'short',
    'signed',
    'sizeof',
    'static',
    'struct',
    'switch',
    'typedef',
    'union',
    'unsigned',
    'void',
    'volatile',
    'while',
    'class',
    'namespace',
    'template',
    'typename',
    'public',
    'private',
    'protected',
    'virtual',
    'override',
    'using',
    'new',
    'delete',
    'nullptr',
    'bool',
    'constexpr',
    'noexcept',
    'try',
    'catch',
    'throw',
    'this',
    'operator',
    'friend',
    'explicit',
    'include',
    'define',
    'ifdef',
    'ifndef',
    'endif',
  ],
  js: [
    'async',
    'await',
    'break',
    'case',
    'catch',
    'class',
    'const',
    'continue',
    'debugger',
    'default',
    'delete',
    'do',
    'else',
    'export',
    'extends',
    'finally',
    'for',
    'from',
    'function',
    'get',
    'if',
    'import',
    'in',
    'instanceof',
    'let',
    'new',
    'of',
    'return',
    'set',
    'static',
    'super',
    'switch',
    'throw',
    'try',
    'typeof',
    'var',
    'void',
    'while',
    'yield',
    'interface',
    'type',
    'enum',
    'implements',
    'private',
    'protected',
    'public',
    'readonly',
    'declare',
    'namespace',
    'keyof',
    'as',
  ],
  java: [
    'abstract',
    'assert',
    'boolean',
    'break',
    'byte',
    'case',
    'catch',
    'char',
    'class',
    'const',
    'continue',
    'default',
    'do',
    'double',
    'else',
    'enum',
    'extends',
    'final',
    'finally',
    'float',
    'for',
    'if',
    'implements',
    'import',
    'instanceof',
    'int',
    'interface',
    'long',
    'new',
    'package',
    'private',
    'protected',
    'public',
    'return',
    'short',
    'static',
    'super',
    'switch',
    'synchronized',
    'this',
    'throw',
    'throws',
    'try',
    'void',
    'volatile',
    'while',
  ],
  rust: [
    'as',
    'async',
    'await',
    'break',
    'const',
    'continue',
    'crate',
    'dyn',
    'else',
    'enum',
    'extern',
    'fn',
    'for',
    'if',
    'impl',
    'in',
    'let',
    'loop',
    'match',
    'mod',
    'move',
    'mut',
    'pub',
    'ref',
    'return',
    'self',
    'Self',
    'static',
    'struct',
    'super',
    'trait',
    'type',
    'unsafe',
    'use',
    'where',
    'while',
  ],
  shell: [
    'echo',
    'printf',
    'read',
    'cd',
    'pwd',
    'if',
    'then',
    'else',
    'elif',
    'fi',
    'for',
    'while',
    'in',
    'do',
    'done',
    'case',
    'esac',
    'function',
    'select',
    'until',
    'time',
    'coproc',
    'return',
    'exit',
    'export',
    'local',
    'readonly',
    'declare',
    'unset',
  ],
  powershell: [
    'begin',
    'break',
    'catch',
    'class',
    'continue',
    'do',
    'else',
    'elseif',
    'end',
    'exit',
    'finally',
    'for',
    'foreach',
    'function',
    'if',
    'in',
    'param',
    'process',
    'return',
    'switch',
    'throw',
    'try',
    'until',
    'while',
    '$true',
    '$false',
    '$null',
  ],
  cmd: [
    'call',
    'cd',
    'chdir',
    'cls',
    'copy',
    'del',
    'dir',
    'do',
    'echo',
    'else',
    'endlocal',
    'errorlevel',
    'exist',
    'exit',
    'for',
    'goto',
    'if',
    'in',
    'md',
    'mkdir',
    'move',
    'not',
    'off',
    'on',
    'pause',
    'popd',
    'pushd',
    'ren',
    'set',
    'setlocal',
    'start',
    'type',
  ],
  sql: [
    'select',
    'from',
    'where',
    'insert',
    'into',
    'values',
    'update',
    'set',
    'delete',
    'create',
    'table',
    'alter',
    'drop',
    'join',
    'left',
    'right',
    'inner',
    'outer',
    'on',
    'as',
    'and',
    'or',
    'not',
    'null',
    'is',
    'in',
    'exists',
    'group',
    'by',
    'order',
    'having',
    'limit',
    'offset',
    'union',
    'all',
    'distinct',
    'case',
    'when',
    'then',
    'else',
    'end',
    'primary',
    'key',
    'foreign',
    'references',
    'index',
    'unique',
    'constraint',
    'default',
    'asc',
    'desc',
    'with',
    'like',
    'between',
    'begin',
    'commit',
    'rollback',
  ],
  api: 'syntax info import type service returns get post put delete patch head options'.split(' '),
  proto: (
    'syntax edition package import public weak option message enum service rpc returns stream ' +
    'repeated optional required oneof map reserved to max extensions extend group ' +
    'double float int32 int64 uint32 uint64 sint32 sint64 fixed32 fixed64 sfixed32 sfixed64 bool string bytes true false'
  ).split(' '),
  yaml: ['true', 'false', 'null', 'yes', 'no', 'on', 'off'],
  env: ['export', 'true', 'false', 'null'],
  lua: 'and break do else elseif end false for function goto if in local nil not or repeat return then true until while'.split(
    ' ',
  ),
  json: ['true', 'false', 'null'],
}

function keywordSet(...groups: string[][]): Set<string> {
  return new Set(groups.flat().map((keyword) => keyword.toLowerCase()))
}

function keywordsOf(language: string): string[] {
  return keywordSets[language] ?? []
}

function profileFor(language: string): LanguageProfile {
  const value = language.toLowerCase()
  if (value === 'python' || value === 'py') {
    return {
      keywords: keywordSet(keywordsOf('python'), commonKeywords),
      lineComments: ['#'],
      quotes: ['"""', "'''", '"', "'"],
    }
  }
  if (value === 'bash' || value === 'shell' || value === 'sh') {
    return {
      keywords: keywordSet(keywordsOf('shell'), commonKeywords),
      lineComments: ['#'],
      quotes: ['"', "'"],
      variable: /^\$\{[^}\r\n]+\}/,
    }
  }
  if (value === 'powershell') {
    return {
      keywords: keywordSet(keywordsOf('powershell')),
      lineComments: ['#'],
      blockComment: ['<#', '#>'],
      quotes: ['"', "'"],
      escape: '`',
      command: /^[a-z]+-[a-z][\w-]*/i,
      variable: /^\$(?:\{[^}\r\n]+\}|\w+:\w+)/,
    }
  }
  if (value === 'cmd') {
    return {
      keywords: keywordSet(keywordsOf('cmd')),
      lineComments: [],
      commentLine: /^[ \t]*@?(?:rem(?=\s|$)|::)[^\r\n]*/i,
      quotes: ['"'],
      escape: '^',
      variable: /^(?:%[\w.()-]+%|![\w.()-]+!|%%?[a-z0-9]|%\*)/i,
    }
  }
  if (value === 'sql') {
    return {
      keywords: keywordSet(keywordsOf('sql'), commonKeywords),
      lineComments: ['--'],
      blockComment: ['/*', '*/'],
      quotes: ['"', "'"],
    }
  }
  if (value === 'json') {
    return {
      keywords: keywordSet(keywordsOf('json')),
      lineComments: [],
      quotes: ['"'],
    }
  }
  if (value === 'api' || value === 'proto') {
    return {
      keywords: keywordSet(keywordsOf(value)),
      lineComments: ['//'],
      blockComment: ['/*', '*/'],
      quotes: ['`', '"', "'"],
      command: value === 'api' ? /^@\w+/ : undefined,
    }
  }
  if (value === 'yaml' || value === 'env') {
    return {
      keywords: keywordSet(keywordsOf(value)),
      lineComments: ['#'],
      quotes: ['"', "'"],
      key: value === 'yaml' ? /^[\p{L}\d_.-]+(?=[ \t]*:(?:\s|$))/u : /^[\w.-]+(?=[ \t]*=)/,
      variable: /^\$\{[^}\r\n]+\}/,
    }
  }
  if (value === 'lua') {
    return {
      keywords: keywordSet(keywordsOf('lua')),
      lineComments: ['--'],
      blockComment: ['--[[', ']]'],
      quotes: ['"', "'"],
    }
  }
  if (['js', 'javascript', 'ts', 'typescript', 'java'].includes(value)) {
    const keywords =
      value === 'java'
        ? keywordSet(keywordsOf('java'), commonKeywords)
        : keywordSet(keywordsOf('js'), commonKeywords)
    return {
      keywords,
      lineComments: ['//'],
      blockComment: ['/*', '*/'],
      quotes: ['`', '"', "'"],
    }
  }
  if (value === 'rust') {
    return {
      keywords: keywordSet(keywordsOf('rust'), commonKeywords),
      lineComments: ['//'],
      blockComment: ['/*', '*/'],
      quotes: ['"', "'"],
    }
  }
  if (['c', 'cpp', 'c++', 'cxx'].includes(value)) {
    return {
      keywords: keywordSet(keywordsOf('c'), commonKeywords),
      lineComments: ['//'],
      blockComment: ['/*', '*/'],
      quotes: ['"', "'"],
    }
  }
  return {
    keywords: keywordSet(keywordsOf('go'), commonKeywords),
    lineComments: ['//'],
    blockComment: ['/*', '*/'],
    quotes: ['`', '"', "'"],
  }
}

function startsWithAt(source: string, index: number, value: string): boolean {
  return source.startsWith(value, index)
}

function readQuoted(source: string, index: number, quote: string, escape = '\\'): number {
  let cursor = index + quote.length
  while (cursor < source.length) {
    if (startsWithAt(source, cursor, quote)) return cursor + quote.length
    if (source[cursor] === escape) cursor += 2
    else cursor += 1
  }
  return source.length
}

/** Tokenize code without injecting HTML; values remain ordinary source text. */
export function tokenizeCode(source: string, language: string): CodeToken[] {
  const profile = profileFor(language)
  const tokens: CodeToken[] = []
  let plain = ''
  let index = 0

  const push = (kind: CodeTokenKind, value: string) => {
    if (plain) {
      tokens.push({ kind: 'plain', value: plain })
      plain = ''
    }
    tokens.push({ kind, value })
  }

  while (index < source.length) {
    if (profile.commentLine && (index === 0 || source[index - 1] === '\n')) {
      const comment = profile.commentLine.exec(source.slice(index))?.[0]
      if (comment) {
        push('comment', comment)
        index += comment.length
        continue
      }
    }

    if (profile.blockComment && startsWithAt(source, index, profile.blockComment[0])) {
      const end = source.indexOf(profile.blockComment[1], index + profile.blockComment[0].length)
      const next = end < 0 ? source.length : end + profile.blockComment[1].length
      push('comment', source.slice(index, next))
      index = next
      continue
    }

    if (language === 'lua' && source.startsWith('[[', index)) {
      const end = source.indexOf(']]', index + 2)
      const next = end < 0 ? source.length : end + 2
      push('string', source.slice(index, next))
      index = next
      continue
    }
    const lineComment = profile.lineComments.find((marker) => startsWithAt(source, index, marker))
    if (lineComment) {
      const end = source.indexOf('\n', index + lineComment.length)
      const next = end < 0 ? source.length : end
      push('comment', source.slice(index, next))
      index = next
      continue
    }

    const quote = profile.quotes.find((candidate) => startsWithAt(source, index, candidate))
    if (quote) {
      const next = readQuoted(source, index, quote, profile.escape)
      const key = language === 'yaml' && /^[ \t]*:(?:\s|$)/.test(source.slice(next))
      push(key ? 'keyword' : 'string', source.slice(index, next))
      index = next
      continue
    }

    const remaining = source.slice(index)
    const key = profile.key?.exec(remaining)?.[0]
    if (key) {
      push('keyword', key)
      index += key.length
      continue
    }
    const variable = profile.variable?.exec(remaining)?.[0]
    if (variable) {
      push('variable', variable)
      index += variable.length
      continue
    }
    const command = profile.command?.exec(remaining)?.[0]
    if (command) {
      push('keyword', command)
      index += command.length
      continue
    }
    const number = remaining.match(/^(?:0[xX][0-9a-fA-F]+|\d+(?:\.\d+)?)/)
    if (number) {
      const value = number[0] || ''
      push('number', value)
      index += value.length
      continue
    }

    const identifier = remaining.match(/^[$A-Za-z_][$\w]*/)
    if (identifier) {
      const value = identifier[0] || ''
      if (!value) break
      push(profile.keywords.has(value.toLowerCase()) ? 'keyword' : 'variable', value)
      index += value.length
      continue
    }

    plain += source[index] || ''
    index += 1
  }
  if (plain) tokens.push({ kind: 'plain', value: plain })
  return tokens
}

/** Build a safe DOM fragment for one highlighted code block. */
export function highlightCode(source: string, language: string): DocumentFragment {
  const fragment = document.createDocumentFragment()
  for (const token of tokenizeCode(source, language)) {
    if (token.kind === 'plain') {
      fragment.append(document.createTextNode(token.value))
      continue
    }
    const span = document.createElement('span')
    span.className = `tok-${token.kind}`
    span.textContent = token.value
    fragment.append(span)
  }
  return fragment
}
