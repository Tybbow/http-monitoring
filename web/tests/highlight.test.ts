// La coloration des exemples de code : `npm test`.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { highlight } from '../app/utils/highlight.ts'

const spans = (html: string) => [...html.matchAll(/<span class="tok-(\w+)">([^<]*)<\/span>/g)].map(m => [m[1], m[2]])

test('Python : commentaires, chaînes, mots-clés, appels et nombres', () => {
  const t = spans(highlight('def f(x):  # note\n    return "a#b" + str(12)', 'python'))
  assert.deepEqual(t, [['kw', 'def'], ['fn', 'f'], ['com', '# note'], ['kw', 'return'], ['str', '"a#b"'], ['fn', 'str'], ['num', '12']])
})

test('Python : une chaîne contenant un dièse n\'est pas un commentaire, et les f-strings sont des chaînes', () => {
  assert.deepEqual(spans(highlight('url = f"{BASE}/x#y"', 'python')), [['str', 'f"{BASE}/x#y"']])
  assert.deepEqual(spans(highlight('"""un\ndeux"""', 'python')), [['str', '"""un\ndeux"""']])
})

test('PowerShell : variables, applets de commande, paramètres, types, opérateurs', () => {
  const t = spans(highlight('$u = Invoke-RestMethod -Uri $env:NTWRKPERF_URL # fin\nif ($x -eq [math]::Round(1)) { }', 'powershell'))
  assert.deepEqual(t, [
    ['var', '$u'], ['fn', 'Invoke-RestMethod'], ['param', '-Uri'], ['var', '$env:NTWRKPERF_URL'], ['com', '# fin'],
    ['kw', 'if'], ['var', '$x'], ['op', '-eq'], ['type', '[math]'], ['num', '1'],
  ])
})

test('PowerShell : les applets de commande à deux majuscules (ConvertTo-Json, Get-URLs) sont reconnues', () => {
  assert.deepEqual(spans(highlight('$x | ConvertTo-Json -Depth 10\nGet-URLs $d', 'powershell')), [
    ['var', '$x'], ['fn', 'ConvertTo-Json'], ['param', '-Depth'], ['num', '10'], ['fn', 'Get-URLs'], ['var', '$d'],
  ])
})

test('PowerShell : bloc de commentaires et chaîne avec guillemet échappé', () => {
  assert.deepEqual(spans(highlight('<# aide\nsuite #>\n"a`"b"', 'powershell')), [['com', '&lt;# aide\nsuite #&gt;'], ['str', '"a`"b"']])
})

test('JSON : les clés sont distinguées des valeurs', () => {
  assert.deepEqual(spans(highlight('{"a": "b", "n": -1.5e2, "ok": true, "v": null}', 'json')), [
    ['key', '"a"'], ['str', '"b"'], ['key', '"n"'], ['num', '-1.5e2'], ['key', '"ok"'], ['kw', 'true'], ['key', '"v"'], ['kw', 'null'],
  ])
})

test('DAX : fonctions, colonnes, mot-clé VAR', () => {
  const t = spans(highlight('VAR x = DIVIDE(SUM(t[a]), 2) // fin', 'dax'))
  assert.deepEqual(t.map(x => x[0]), ['kw', 'fn', 'fn', 'type', 'var', 'num', 'com'])
})

test('INI : commentaires, sections et clés', () => {
  const t = spans(highlight('; note\n[server]\nurl=http://x ; pas un commentaire\n  # autre\napiKey=', 'ini'))
  assert.deepEqual(t, [['com', '; note'], ['type', '[server]'], ['var', 'url'], ['com', '  # autre'], ['var', 'apiKey']])
})

test('bash : options, variables, chaînes', () => {
  assert.deepEqual(spans(highlight('curl -s "$BASE/api" | jq -r .x', 'bash')).map(x => x[0]), ['fn', 'param', 'str', 'fn', 'param'])
})

test('le HTML est toujours échappé, quel que soit le langage', () => {
  for (const lang of ['python', 'powershell', 'bash', 'json', 'dax', 'ini', 'text'] as const) {
    const html = highlight('<script>alert("x") & </script>', lang)
    assert.ok(!html.includes('<script>'), lang)
    assert.ok(html.includes('&lt;script&gt;'), lang)
  }
})

test('rendre le texte coloré redonne exactement le texte d\'origine', () => {
  const code = 'a = {"x": [1, 2.5, "é"]}  # test <b> & c\nprint(a)'
  for (const lang of ['python', 'powershell', 'bash', 'json', 'dax', 'ini', 'text'] as const) {
    const back = highlight(code, lang).replace(/<[^>]+>/g, '').replaceAll('&lt;', '<').replaceAll('&gt;', '>').replaceAll('&amp;', '&')
    assert.equal(back, code, lang)
  }
})
