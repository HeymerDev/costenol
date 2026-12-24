// Turns the output of `costenol --check` into positions in the document.
// It does not depend on VS Code, so it can be tested with plain Node.
'use strict';

const SYNTAX = /^Error sintáctico en línea (\d+)(?:, columna (\d+))?$/;
const SEMANTIC = /^Error en línea (\d+)(?:, columna (\d+))?: (.+)$/;

// What to underline when an error points at the start of a token.
const TOKEN = /"[^"]*"?|[=!<>]=|[A-Za-zñÑ][A-Za-z0-9ñÑ]*|\d+(?:\.\d+)?|[^]/uy;

/**
 * @param {string} output standard output of `costenol --check`
 * @param {string[]} lines lines of the document
 * @returns {{line: number, start: number, end: number, message: string}[]}
 *   zero-based positions in UTF-16 units, as VS Code expects
 */
function parseDiagnostics(output, lines) {
  const found = [];
  for (const text of output.split(/\r?\n/)) {
    const semantic = SEMANTIC.exec(text);
    const match = semantic || SYNTAX.exec(text);
    if (!match) continue;

    const line = Number(match[1]) - 1;
    if (line >= lines.length) continue;
    const range = tokenRange(lines[line], match[2] ? Number(match[2]) : 1);
    found.push({ line, ...range, message: semantic ? semantic[3] : 'Error sintáctico' });
  }
  return found;
}

/** Range of the token at a one-based column counted in characters. */
function tokenRange(line, column) {
  // costenol counts characters; VS Code counts UTF-16 units, so an emoji is 2.
  let start = Array.from(line).slice(0, column - 1).join('').length;

  // An error at the end of the line means something is missing there, like
  // the ";": underline the last visible character instead of nothing.
  const visible = line.trimEnd().length;
  if (start >= visible) {
    return { start: Math.max(visible - 1, 0), end: visible };
  }

  TOKEN.lastIndex = start;
  return { start, end: start + TOKEN.exec(line)[0].length };
}

module.exports = { parseDiagnostics };
