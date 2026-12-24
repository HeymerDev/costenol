'use strict';

const assert = require('node:assert/strict');
const test = require('node:test');
const { parseDiagnostics } = require('../diagnostics');

/** Text underlined by the only diagnostic in output. */
function underlined(output, line) {
  const [found, ...rest] = parseDiagnostics(output, [line]);
  assert.equal(rest.length, 0);
  return line.slice(found.start, found.end);
}

test('reads semantic and syntax errors', () => {
  const output = "Error en línea 2, columna 5: Variable 'año' no definida\r\nError sintáctico en línea 3, columna 7\r\n";
  assert.deepEqual(parseDiagnostics(output, ['x Entero;', 'x = año;', 'x = 2 % 3;']), [
    { line: 1, start: 4, end: 7, message: "Variable 'año' no definida" },
    { line: 2, start: 6, end: 7, message: 'Error sintáctico' },
  ]);
});

test('underlines the whole token', () => {
  assert.equal(underlined('Error en línea 1, columna 8: Tipos incompatibles', 'edad = "veinte años";'), '"veinte años"');
  assert.equal(underlined('Error en línea 1, columna 5: Tipos incompatibles', 'x = 10.5;'), '10.5');
  assert.equal(underlined('Error sintáctico en línea 1, columna 5', 't = "sin cerrar;'), '"sin cerrar;');
});

test('underlines a whole comparison operator', () => {
  assert.equal(underlined('Error en línea 1, columna 7: No se puede comparar Texto con Entero', 'Si (t >= n) {'), '>=');
});

test('counts an emoji as one character', () => {
  assert.equal(
    underlined("Error en línea 1, columna 20: Variable 'falta' no definida", 'Mensaje.Texto("🌴", falta);'), 'falta');
});

test('underlines the last character when something is missing at the end', () => {
  assert.equal(underlined('Error sintáctico en línea 1, columna 9', 'x Entero   '), 'o');
});

test('ignores anything that is not an error', () => {
  assert.deepEqual(parseDiagnostics('', ['x Entero;']), []);
  assert.deepEqual(parseDiagnostics('Hola\nError en línea 9, columna 1: x', ['x']), []);
});
