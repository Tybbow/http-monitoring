// Coloration syntaxique, sans dépendance : pour chaque langage, une liste de règles essayées dans l'ordre à chaque
// position du texte. La première qui correspond colore ce qu'elle a trouvé, le reste passe tel quel.
// Le résultat est du HTML déjà échappé : on peut l'afficher avec v-html.

export type CodeLang = 'python' | 'powershell' | 'bash' | 'json' | 'dax' | 'ini' | 'text'

interface Rule { cls: string; re: RegExp }

const words = (list: string, flags = '') => new RegExp(`\\b(?:${list})\\b`, 'y' + flags)

const RULES: Record<CodeLang, Rule[]> = {
  python: [
    { cls: 'com', re: /#.*/y },
    { cls: 'str', re: /[rRbBfF]{0,2}(?:"""[\s\S]*?"""|'''[\s\S]*?''')/y },
    { cls: 'str', re: /[rRbBfF]{0,2}(?:"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*')/y },
    { cls: 'kw', re: words('import|from|as|def|return|if|elif|else|for|in|while|with|try|except|finally|raise|class|lambda|not|and|or|is|pass|break|continue|yield|None|True|False') },
    { cls: 'fn', re: /[A-Za-z_]\w*(?=\()/y },
    { cls: 'num', re: /\b\d+(?:\.\d+)?\b/y },
  ],
  powershell: [
    { cls: 'com', re: /<#[\s\S]*?#>/y },
    { cls: 'com', re: /#.*/y },
    { cls: 'str', re: /@"[\s\S]*?"@|@'[\s\S]*?'@/y },
    { cls: 'str', re: /"(?:`.|[^"`])*"|'(?:''|[^'])*'/y },
    { cls: 'var', re: /\$\{[^}]*\}|\$(?:env:|global:|script:)?\w+/y },
    { cls: 'type', re: /\[[A-Za-z][\w.]*(?:\[\])?\]/y },
    { cls: 'op', re: /-(?:eq|ne|gt|lt|ge|le|and|or|not|like|match|in|is|join|split|f)\b/iy },
    { cls: 'param', re: /-[A-Za-z]\w*/y },
    { cls: 'kw', re: words('param|function|if|elseif|else|foreach|for|while|switch|return|try|catch|finally|throw|break|continue|in', 'i') },
    { cls: 'fn', re: /\b[A-Z][A-Za-z]*-[A-Z][A-Za-z]+\b/y },
    { cls: 'num', re: /\b\d+(?:\.\d+)?\b/y },
  ],
  bash: [
    { cls: 'com', re: /#.*/y },
    { cls: 'str', re: /"(?:\\.|[^"\\])*"|'[^']*'/y },
    { cls: 'var', re: /\$\{?\w+\}?/y },
    { cls: 'param', re: /(?<=\s)--?[A-Za-z][\w-]*/y },
    { cls: 'kw', re: words('if|then|else|fi|for|do|done|while|case|esac|function|exit|export') },
    { cls: 'fn', re: words('curl|jq|python3?|pwsh|powershell|schtasks|crontab|cd') },
    { cls: 'num', re: /\b\d+\b/y },
  ],
  json: [
    { cls: 'key', re: /"(?:\\.|[^"\\])*"(?=\s*:)/y },
    { cls: 'str', re: /"(?:\\.|[^"\\])*"/y },
    { cls: 'kw', re: words('true|false|null') },
    { cls: 'num', re: /-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/y },
  ],
  dax: [
    { cls: 'com', re: /\/\/.*|--.*|\/\*[\s\S]*?\*\//y },
    { cls: 'str', re: /"(?:""|[^"])*"/y },
    { cls: 'kw', re: words('VAR|RETURN|DEFINE|EVALUATE|MEASURE|IN|NOT|TRUE|FALSE') },
    { cls: 'fn', re: /\b[A-Z][A-Z0-9]*(?:\.[A-Z0-9]+)*(?=\()/y },
    { cls: 'type', re: /'[^']+'|\b[A-Za-z_]\w*(?=\[)/y },
    { cls: 'var', re: /\[[^\]]+\]/y },
    { cls: 'num', re: /\b\d+(?:\.\d+)?\b/y },
  ],
  // Fichier .ini : commentaires en début de ligne (; ou #), [sections], clés avant le signe égal.
  ini: [
    { cls: 'com', re: /(?<![^\n])[ \t]*[;#].*/y },
    { cls: 'type', re: /(?<![^\n])\[[^\]\n]+\]/y },
    { cls: 'var', re: /(?<![^\n])[A-Za-z_][\w.-]*(?=[ \t]*=)/y },
  ],
  text: [],
}

const escapeHtml = (s: string) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

/** Le code en HTML échappé, les éléments reconnus dans des `<span class="tok-…">`. */
export function highlight(code: string, lang: CodeLang): string {
  const rules = RULES[lang]
  let out = ''
  let plain = ''
  let i = 0
  while (i < code.length) {
    let hit: [string, string] | null = null
    for (const r of rules) {
      r.re.lastIndex = i
      const m = r.re.exec(code)
      if (m && m[0]) { hit = [r.cls, m[0]]; break }
    }
    if (!hit) { plain += code[i]; i++; continue }
    out += escapeHtml(plain) + `<span class="tok-${hit[0]}">${escapeHtml(hit[1])}</span>`
    plain = ''
    i += hit[1].length
  }
  return out + escapeHtml(plain)
}
