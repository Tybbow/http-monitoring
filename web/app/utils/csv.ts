// Cellule de CSV : guillemets si besoin, et un texte qui commence comme une formule (=, +, -, @, tabulation, retour
// chariot) est préfixé d'une apostrophe, pour qu'un tableur l'affiche au lieu de l'exécuter. Un message d'erreur peut
// reprendre ce que le serveur surveillé a répondu.
export function csvCell(v: unknown): string {
  let t = String(v ?? '')
  if (typeof v === 'string' && /^[=+\-@\t\r]/.test(t)) t = `'${t}`
  return /[",\n\r]/.test(t) ? `"${t.replaceAll('"', '""')}"` : t
}
