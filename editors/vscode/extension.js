'use strict';

const { execFile } = require('node:child_process');
const os = require('node:os');
const vscode = require('vscode');
const { parseDiagnostics } = require('./diagnostics');

const LANGUAGE = 'costenol';
const CHECK_DELAY_MS = 300;
const CHECK_TIMEOUT_MS = 5000;
const INSTALL_URL = 'https://github.com/HeymerDev/costenol#instalación';

// The program is always started from the home folder. On Windows a command
// is searched in the current folder first, so starting from the workspace
// could run a costenol.exe that came with a downloaded project.
const SAFE_CWD = os.homedir();

function costenolPath() {
  return vscode.workspace.getConfiguration('costenol').get('path') || 'costenol';
}

function isCheckable(document) {
  return document.languageId === LANGUAGE && ['file', 'untitled'].includes(document.uri.scheme);
}

/** Checks open documents with `costenol --check` as the user types. */
class Checker {
  constructor() {
    this.collection = vscode.languages.createDiagnosticCollection(LANGUAGE);
    this.timers = new Map();
    this.warned = false;
  }

  schedule(document) {
    if (!isCheckable(document)) return;
    const key = document.uri.toString();
    clearTimeout(this.timers.get(key));
    this.timers.set(key, setTimeout(() => {
      this.timers.delete(key);
      this.check(document);
    }, CHECK_DELAY_MS));
  }

  check(document) {
    if (document.isClosed) return;
    const version = document.version;
    const text = document.getText();

    const child = execFile(
      costenolPath(),
      ['--check', '-'],
      { cwd: SAFE_CWD, timeout: CHECK_TIMEOUT_MS, windowsHide: true },
      (error, stdout, stderr) => {
        // The text changed while checking: a newer check is on its way.
        if (document.isClosed || document.version !== version) return;

        if (error && typeof error.code === 'string') {
          this.collection.delete(document.uri);
          this.warn('No se encontró el programa costenol. Instálalo para ver los errores y ejecutar tus programas.');
          return;
        }
        // Versions before 2.2 take "--check" as a file name and fail.
        if (stderr) {
          this.collection.delete(document.uri);
          this.warn('Tu versión de costenol no permite revisar errores mientras escribes. Actualízala a la 2.2 o superior.');
          return;
        }

        const found = parseDiagnostics(stdout, text.split(/\r?\n/));
        this.collection.set(document.uri, found.map(({ line, start, end, message }) => {
          const diagnostic = new vscode.Diagnostic(
            new vscode.Range(line, start, line, end), message, vscode.DiagnosticSeverity.Error);
          diagnostic.source = 'costeñol';
          return diagnostic;
        }));
      });
    // An old version exits without reading its input; that is reported above.
    child.stdin.on('error', () => {});
    child.stdin.end(text);
  }

  /** Shows one warning per session, not one per keystroke. */
  async warn(message) {
    if (this.warned) return;
    this.warned = true;
    const install = 'Cómo instalarlo';
    const configure = 'Configurar la ruta';
    const choice = await vscode.window.showWarningMessage(message, install, configure);
    if (choice === install) {
      vscode.env.openExternal(vscode.Uri.parse(INSTALL_URL));
    } else if (choice === configure) {
      vscode.commands.executeCommand('workbench.action.openSettings', 'costenol.path');
    }
  }

  recheckAll() {
    this.warned = false;
    vscode.workspace.textDocuments.forEach((document) => this.schedule(document));
  }

  forget(document) {
    const key = document.uri.toString();
    clearTimeout(this.timers.get(key));
    this.timers.delete(key);
    this.collection.delete(document.uri);
  }

  dispose() {
    this.timers.forEach((timer) => clearTimeout(timer));
    this.collection.dispose();
  }
}

/** Stops a running program and waits until its terminal is free. */
function stop(execution) {
  return new Promise((resolve) => {
    const listener = vscode.tasks.onDidEndTask((event) => {
      if (event.execution !== execution) return;
      listener.dispose();
      resolve();
    });
    execution.terminate();
  });
}

/** Saves the active program and runs it in a terminal, where it can read input. */
async function runProgram() {
  const document = vscode.window.activeTextEditor?.document;
  if (document?.languageId !== LANGUAGE) return undefined;

  let uri = document.uri;
  if (document.isDirty || document.isUntitled) {
    uri = await vscode.workspace.save(uri);
    if (!uri) return undefined; // the user cancelled
  }
  if (uri.scheme !== 'file') {
    vscode.window.showErrorMessage('Guarda el programa en tu equipo para poder ejecutarlo.');
    return undefined;
  }

  const running = vscode.tasks.taskExecutions.find(
    ({ task }) => task.definition.type === LANGUAGE && task.definition.file === uri.fsPath);
  if (running) await stop(running);

  // A process, not a shell command, so any file name works without quoting.
  const task = new vscode.Task(
    { type: LANGUAGE, file: uri.fsPath },
    vscode.workspace.getWorkspaceFolder(uri) ?? vscode.TaskScope.Global,
    vscode.workspace.asRelativePath(uri),
    'Costeñol',
    new vscode.ProcessExecution(costenolPath(), [uri.fsPath], { cwd: SAFE_CWD }));
  task.presentationOptions = {
    reveal: vscode.TaskRevealKind.Always,
    focus: true, // so the user can answer Captura right away
    clear: true,
    echo: false,
    panel: vscode.TaskPanelKind.Dedicated,
  };
  return vscode.tasks.executeTask(task);
}

function activate(context) {
  const checker = new Checker();
  context.subscriptions.push(
    checker,
    vscode.workspace.onDidOpenTextDocument((document) => checker.schedule(document)),
    vscode.workspace.onDidChangeTextDocument(({ document }) => checker.schedule(document)),
    vscode.workspace.onDidCloseTextDocument((document) => checker.forget(document)),
    vscode.workspace.onDidChangeConfiguration((event) => {
      if (event.affectsConfiguration('costenol.path')) checker.recheckAll();
    }),
    vscode.commands.registerCommand('costenol.run', runProgram),
  );
  checker.recheckAll();
}

module.exports = { activate };
