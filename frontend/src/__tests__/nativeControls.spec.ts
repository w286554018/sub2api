import { readFileSync, readdirSync, statSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import ts from 'typescript'
import { describe, expect, it } from 'vitest'
import { compileScript, compileTemplate, parse } from 'vue/compiler-sfc'

const sourceRoot = resolve(dirname(fileURLToPath(import.meta.url)), '..')

function collectProductionSources(dir: string): string[] {
  return readdirSync(dir).flatMap((entry) => {
    if (entry === '__tests__') return []

    const path = resolve(dir, entry)
    const stat = statSync(path)
    if (stat.isDirectory()) return collectProductionSources(path)
    if (!/\.(ts|vue)$/.test(entry) || entry.endsWith('.d.ts')) return []
    return [path]
  })
}

const productionSources = collectProductionSources(sourceRoot)

const dialogNames = new Set(['alert', 'confirm', 'prompt'])
const browserGlobals = new Set(['window', 'globalThis'])

function unwrap(expression: ts.Expression): ts.Expression {
  while (ts.isParenthesizedExpression(expression)) expression = expression.expression
  return expression
}

function memberAccess(expression: ts.Expression) {
  if (ts.isPropertyAccessExpression(expression)) {
    return { receiver: unwrap(expression.expression), name: expression.name.text }
  }
  if (ts.isElementAccessExpression(expression) && ts.isStringLiteralLike(expression.argumentExpression)) {
    return { receiver: unwrap(expression.expression), name: expression.argumentExpression.text }
  }
}

function hasDialogCall(source: string, compiledTemplate = false): boolean {
  const sourceFile = ts.createSourceFile('source.ts', source, ts.ScriptTarget.Latest, true)
  let checker: ts.TypeChecker | undefined

  function referencesGlobal(expression: ts.Expression, names: Set<string>): boolean {
    if (ts.isIdentifier(expression) && names.has(expression.text)) {
      // Bind this file's symbols only, so an identifier with no declaration is global.
      checker ??= ts.createProgram([sourceFile.fileName], { noLib: true, noResolve: true, types: [] }, {
        ...ts.createCompilerHost({}),
        getSourceFile: (fileName) => fileName === sourceFile.fileName ? sourceFile : undefined,
      }).getTypeChecker()
      return !checker.getSymbolAtLocation(expression)?.declarations?.length
    }

    // Vue prefixes unresolved template names with _ctx and keeps local bindings separate.
    const member = compiledTemplate ? memberAccess(expression) : undefined
    return !!member && ts.isIdentifier(member.receiver) &&
      member.receiver.text === '_ctx' && names.has(member.name)
  }

  function visit(node: ts.Node): boolean {
    if (ts.isCallExpression(node)) {
      const callee = unwrap(node.expression)
      const member = memberAccess(callee)
      if (referencesGlobal(callee, dialogNames) ||
          (member && dialogNames.has(member.name) && referencesGlobal(member.receiver, browserGlobals))) {
        return true
      }
    }
    return ts.forEachChild(node, visit) ?? false
  }

  return visit(sourceFile)
}

function usesBrowserDialog(path: string, source: string): boolean {
  // Skip parsing when the source cannot contain a dialog name, including escaped spellings.
  if (![...dialogNames].some((name) => source.includes(name)) && !/\\[ux]|&#/.test(source)) return false
  if (!path.endsWith('.vue')) return hasDialogCall(source)

  const { descriptor } = parse(source, { filename: path })
  const { script, scriptSetup, template } = descriptor
  if ([script, scriptSetup].some((block) => block && hasDialogCall(block.content))) return true
  if (!template) return false

  const render = (bindingMetadata?: ReturnType<typeof compileScript>['bindings']) =>
    compileTemplate({
      source: template.content,
      filename: path,
      id: path,
      transformAssetUrls: false,
      compilerOptions: { bindingMetadata, expressionPlugins: ['typescript'] },
    }).code

  if (!hasDialogCall(render(), true)) return false
  return !(script || scriptSetup) || hasDialogCall(render(compileScript(descriptor, { id: path }).bindings), true)
}

describe('native browser controls', () => {
  it('uses shared Select instead of native select tags in production Vue files', () => {
    const offenders = productionSources
      .filter((path) => path.endsWith('.vue'))
      .filter((path) => /<select(\s|>|\/)/.test(readFileSync(path, 'utf8')))

    expect(offenders).toEqual([])
  })

  it('does not use native browser dialog APIs in production source', () => {
    const offenders = productionSources.filter((path) =>
      usesBrowserDialog(path, readFileSync(path, 'utf8')),
    )

    expect(offenders).toEqual([])
  })

  it.each([
    ['source.ts', 'alert("message")'],
    ['source.ts', 'confirm("continue?")'],
    ['source.ts', 'prompt("name?")'],
    ['source.ts', 'window /* browser */ .confirm("continue?")'],
    ['source.ts', 'globalThis?.["prompt"]("name?")'],
    ['source.ts', 'window["al\\x65rt"]("message")'],
    ['Component.vue', '<script setup lang="ts">window.alert("message")</script>'],
    ['Component.vue', '<template><button @click="confirm(\'continue?\')">Go</button></template>'],
    ['Component.vue', '<template>{{ globalThis.prompt("name?") }}</template>'],
  ])('detects browser dialogs in %s: %s', (path, source) => {
    expect(usesBrowserDialog(path, source)).toBe(true)
  })

  it.each([
    ['source.ts', '// window.alert("comment")\nconst label = "Cooldown before another failure alert (minutes)"'],
    ['source.ts', 'function confirm() {}\nconfirm(); qqbotAPI.confirm(member)'],
    ['source.ts', 'function send(window: Domain, alert: Handler) { window.alert(); alert() }'],
    [
      'Component.vue',
      '<script setup lang="ts">const confirm = () => qqbotAPI.confirm(member)</script>' +
      '<template><button @click="confirm()">Go</button></template>',
    ],
    ['Component.vue', '<template><button @click="qqbotAPI.confirm(member)">Go</button></template>'],
    ['Component.vue', '<template><div v-for="confirm in actions" @click="confirm()"></div></template>'],
  ])('ignores local calls and dialog text in %s: %s', (path, source) => {
    expect(usesBrowserDialog(path, source)).toBe(false)
  })
})
