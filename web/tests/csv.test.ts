// Export CSV de la page d'une URL : `npm test`.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { csvCell } from '../app/utils/csv.ts'

test('csv : un texte qui commence comme une formule reste du texte', () => {
  assert.equal(csvCell('=HYPERLINK("http://x")'), `"'=HYPERLINK(""http://x"")"`)
  assert.equal(csvCell('+33'), "'+33")
  assert.equal(csvCell('-1'), "'-1")
  assert.equal(csvCell('@SUM(A1)'), "'@SUM(A1)")
  assert.equal(csvCell('\tx'), "'\tx")
})

test('csv : nombres, booléens et textes ordinaires inchangés', () => {
  assert.equal(csvCell(-1.5), '-1.5') // un nombre n'est pas une formule
  assert.equal(csvCell(true), 'true')
  assert.equal(csvCell('timeout'), 'timeout')
  assert.equal(csvCell(null), '')
  assert.equal(csvCell('a,b'), '"a,b"')
  assert.equal(csvCell('ligne\nsuivante'), '"ligne\nsuivante"')
})
