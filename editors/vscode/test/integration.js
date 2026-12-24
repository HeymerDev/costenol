// Tests the extension inside a real VS Code. See "Desarrollo" in the README.
//
//   COSTENOL_BIN     path of the costenol executable (2.2 or later)
//   COSTENOL_REPORT  file where the results are written
'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const vscode = require('vscode');

const { COSTENOL_BIN, COSTENOL_REPORT } = process.env;

async function until(condition, what) {
  for (let i = 0; i < 100; i++) {
    const value = condition();
    if (value) return value;
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  throw new Error(`timeout: ${what}`);
}

async function replaceAll(editor, text) {
  const document = editor.document;
  const all = new vscode.Range(0, 0, document.lineCount, 0);
  await editor.edit((edit) => edit.replace(all, text));
}

const tests = {
  async 'underlines errors and clears them when fixed'(file) {
    const document = await vscode.workspace.openTextDocument(file);
    const editor = await vscode.window.showTextDocument(document);
    assert.equal(document.languageId, 'costenol');

    await replaceAll(editor, 'edad Entero;\n    edad = "veinte";\nMensaje.Texto("🌴", falta);\nx = 2 % 3;\n');
    const errors = await until(() => {
      const list = vscode.languages.getDiagnostics(document.uri);
      return list.length === 3 && list;
    }, 'three diagnostics');
    assert.deepEqual(errors.map((e) => [document.getText(e.range), e.message]), [
      ['"veinte"', 'Tipos incompatibles'],
      ['falta', "Variable 'falta' no definida"],
      ['%', 'Error sintáctico'],
    ]);

    await replaceAll(editor, 'edad Entero;\nedad = 20;\nMensaje.Texto(edad);\n');
    await until(() => vscode.languages.getDiagnostics(document.uri).length === 0, 'no diagnostics');
  },

  async 'saves and runs the program'(file) {
    const editor = await vscode.window.showTextDocument(await vscode.workspace.openTextDocument(file));
    const exitCode = async (text) => {
      await replaceAll(editor, text);
      const ended = new Promise((resolve) => {
        const listener = vscode.tasks.onDidEndTaskProcess((event) => {
          listener.dispose();
          resolve(event.exitCode);
        });
      });
      assert.ok(await vscode.commands.executeCommand('costenol.run'));
      assert.equal(editor.document.isDirty, false);
      return ended;
    };
    assert.equal(await exitCode('Mensaje.Texto("hola");\n'), 0);
    assert.equal(await exitCode('x Entero;\nx = 1 / 0;\n'), 1);
  },

  async 'restarts a program that is waiting for input'(file) {
    const editor = await vscode.window.showTextDocument(await vscode.workspace.openTextDocument(file));
    await replaceAll(editor, 'x Entero;\nx = Captura.Entero();\n');
    const running = () => vscode.tasks.taskExecutions.filter((e) => e.task.definition.type === 'costenol');
    await vscode.commands.executeCommand('costenol.run');
    await until(() => running().length === 1, 'first run');
    const [first] = running();
    await vscode.commands.executeCommand('costenol.run');
    await until(() => running().length === 1 && running()[0] !== first, 'second run');
    running()[0].terminate();
    await until(() => running().length === 0, 'the program to stop');
  },

  async 'does not fail when costenol is not installed'(file) {
    const config = vscode.workspace.getConfiguration('costenol');
    await config.update('path', path.join(os.tmpdir(), 'no-existe', 'costenol'), true);
    const editor = await vscode.window.showTextDocument(await vscode.workspace.openTextDocument(file));
    await replaceAll(editor, 'esto no es nada;\n');
    await new Promise((resolve) => setTimeout(resolve, 1500));
    assert.equal(vscode.languages.getDiagnostics(editor.document.uri).length, 0);

    await config.update('path', COSTENOL_BIN, true);
    await until(() => vscode.languages.getDiagnostics(editor.document.uri).length === 1, 'the check to come back');
  },
};

exports.run = async function run() {
  const report = [];
  let failed = 0;
  const folder = fs.mkdtempSync(path.join(os.tmpdir(), 'costenol con espacios '));
  await vscode.workspace.getConfiguration('costenol').update('path', COSTENOL_BIN, true);
  for (const [name, test] of Object.entries(tests)) {
    const file = path.join(folder, `año ${report.length + 1}.pqek`);
    fs.writeFileSync(file, '');
    try {
      await test(file);
      report.push(`ok     ${name}`);
    } catch (error) {
      failed++;
      report.push(`FAIL   ${name}\n${error.stack}`);
    }
  }
  await vscode.commands.executeCommand('workbench.action.closeAllEditors');
  fs.rmSync(folder, { recursive: true, force: true });
  fs.writeFileSync(COSTENOL_REPORT, `${report.join('\n')}\n`);
  if (failed) throw new Error(`${failed} tests failed`);
};
