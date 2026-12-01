// 開発フローの実装の設計書（design.py）が使う、TypeScript の読み手。
//
// 引数に受けた領域のフォルダ（relay など）の tsconfig.json を、リポジトリの typescript（7.0.2）のコンパイラで開き、
// src の .ts のファイル（.d.ts・.test.ts・.spec.ts を除く）ごとに、export の名前（export class の公開のメソッドは クラス.メソッド）と、
// コンパイラが解いた相対の import の先を JSON で出す。並べ替えは design.py がする。
// import の先は、出すファイル（src の .ts）のときだけ deps に入れる（.json や .d.ts への矢印は出さない）。
// 解けない相対の import は unresolved に入れる。ただし拡張子が TypeScript・JavaScript でないもの（.css など）は、コードの依存ではないので見ない。
// パスはコンパイラが返す / の形で比べる（Windows でも同じ）。
// typescript/unstable/sync は安定の約束のない API で、版を上げて形が変わったら .flow/tests/test_design.py が落ちる。
// node 26 が型を外してそのまま動かす（node tsapi.ts <領域のフォルダ>）。
import { realpathSync } from "node:fs";
import path from "node:path";
import { SyntaxKind } from "typescript/unstable/ast";
import type { ModifierLike, NodeArray, SourceFile, Statement, StringLiteral } from "typescript/unstable/ast";
import { isClassDeclaration, isExportDeclaration, isIdentifier, isImportDeclaration, isMethodDeclaration, isStringLiteral } from "typescript/unstable/ast/is";
import { unescapeLeadingUnderscores } from "typescript/unstable/ast/utils";
import { API } from "typescript/unstable/sync";
import type { Project } from "typescript/unstable/sync";

type FileApi = {
  path: string;
  names: string[];
  deps: string[];
  unresolved: string[];
};

const SKIP = [".d.ts", ".test.ts", ".spec.ts"];
const HIDDEN = new Set<SyntaxKind>([SyntaxKind.PrivateKeyword, SyntaxKind.ProtectedKeyword]);
const EXPORT = new Set<SyntaxKind>([SyntaxKind.ExportKeyword]);
const CODE_EXTENSIONS = new Set([".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs"]);
// 拡張子のない指定・.js の指定から探す、コンパイラが読んだファイルの名前の候補
const CANDIDATES = ["", ".ts", ".tsx", ".d.ts", "/index.ts", "/index.tsx"];
const JS_TO_TS: ReadonlyMap<string, string> = new Map([
  [".js", ".ts"],
  [".jsx", ".tsx"],
  [".mjs", ".mts"],
  [".cjs", ".cts"],
]);

type Reader = {
  project: Project;
  byLower: ReadonlyMap<string, string>;
  root: string;
  outputs: ReadonlySet<string>;
};

function isRelative(spec: string): boolean {
  return spec.startsWith("./") || spec.startsWith("../");
}

function hasModifier(modifiers: NodeArray<ModifierLike> | undefined, kinds: ReadonlySet<SyntaxKind>): boolean {
  return (modifiers ?? []).some((m) => kinds.has(m.kind));
}

function posix(p: string): string {
  return p.split(path.sep).join("/");
}

// export class の、名前の付いた公開のメソッド（private・protected・# の名前を除く。static は含む）
function classMethods(statement: Statement): string[] {
  if (!isClassDeclaration(statement) || statement.name === undefined) {
    return [];
  }
  if (!hasModifier(statement.modifiers, EXPORT)) {
    return [];
  }
  const className = statement.name.text;
  const out: string[] = [];
  for (const member of statement.members) {
    if (!isMethodDeclaration(member) || !isIdentifier(member.name)) {
      continue;
    }
    if (!hasModifier(member.modifiers, HIDDEN)) {
      out.push(`${className}.${member.name.text}`);
    }
  }
  return out;
}

// import と export … from の、相対の指定（./・../ で始まる文字列）。ほかは undefined
function relativeSpecifier(statement: Statement): StringLiteral | undefined {
  if (!isImportDeclaration(statement) && !isExportDeclaration(statement)) {
    return undefined;
  }
  const spec = statement.moduleSpecifier;
  if (spec === undefined || !isStringLiteral(spec) || !isRelative(spec.text)) {
    return undefined;
  }
  return spec;
}

// コンパイラが解いた指定の先のファイル（getSourceFileNames の綴りに戻す）。解けなければ undefined。
// モジュールでないファイル（import も export もない）は記号がないので、コンパイラが読んだファイルの名前から探す
function resolveFile(reader: Reader, fileName: string, spec: StringLiteral): string | undefined {
  const target = reader.project.checker.getSymbolAtLocation(spec)?.declarations[0]?.path;
  if (target !== undefined) {
    return reader.byLower.get(target.toLowerCase());
  }
  const base = path.posix.join(path.posix.dirname(fileName), spec.text);
  const ext = path.posix.extname(base);
  const swapped = JS_TO_TS.get(ext);
  const bases = swapped === undefined ? [base] : [base, base.slice(0, -ext.length) + swapped];
  for (const b of bases) {
    for (const c of CANDIDATES) {
      const found = reader.byLower.get((b + c).toLowerCase());
      if (found !== undefined) {
        return found;
      }
    }
  }
  return undefined;
}

// モジュールの export の名前。export * from で出し直した名前も入れる
function exportNames(reader: Reader, sf: SourceFile): string[] {
  const moduleSymbol = reader.project.checker.getSymbolAtLocation(sf);
  if (moduleSymbol === undefined) {
    return [];
  }
  return reader.project.checker.getExportsOfModule(moduleSymbol).map((s) => unescapeLeadingUnderscores(s.escapedName));
}

function readFile(reader: Reader, fileName: string): FileApi {
  const sf = reader.project.program.getSourceFile(fileName);
  if (sf === undefined) {
    throw new Error(`${fileName} を読めない`);
  }
  const names = new Set<string>(exportNames(reader, sf));
  const deps = new Set<string>();
  const unresolved = new Set<string>();
  for (const statement of sf.statements) {
    for (const m of classMethods(statement)) {
      names.add(m);
    }
    const spec = relativeSpecifier(statement);
    if (spec === undefined) {
      continue;
    }
    const resolved = resolveFile(reader, fileName, spec);
    if (resolved !== undefined) {
      const rel = path.posix.relative(reader.root, resolved);
      if (reader.outputs.has(rel)) {
        deps.add(rel);
      }
    } else if (path.posix.extname(spec.text) === "" || CODE_EXTENSIONS.has(path.posix.extname(spec.text))) {
      unresolved.add(spec.text);
    }
  }
  return {
    path: path.posix.relative(reader.root, fileName),
    names: [...names],
    deps: [...deps],
    unresolved: [...unresolved],
  };
}

function main(): void {
  const arg = process.argv[2];
  if (arg === undefined) {
    process.stderr.write("使い方: node tsapi.ts <領域のフォルダ>\n");
    process.exitCode = 2;
    return;
  }
  const realRoot = realpathSync(path.resolve(arg));
  const root = posix(realRoot);
  const api = new API({ cwd: realRoot });
  try {
    const snapshot = api.updateSnapshot({ openProjects: [path.join(realRoot, "tsconfig.json")] });
    const [project] = snapshot.getProjects();
    if (project === undefined) {
      throw new Error(`${root} の tsconfig.json を開けない`);
    }
    const all = project.program.getSourceFileNames();
    const byLower = new Map(all.map((f) => [f.toLowerCase(), f]));
    const src = `${root}/src/`;
    const chosen = all
      .filter((f) => f.startsWith(src) && !f.split("/").includes("node_modules"))
      .filter((f) => f.endsWith(".ts") && !SKIP.some((s) => f.endsWith(s)));
    const outputs = new Set(chosen.map((f) => path.posix.relative(root, f)));
    const reader: Reader = { project, byLower, root, outputs };
    const files = chosen.map((f) => readFile(reader, f));
    process.stdout.write(`${JSON.stringify(files, null, 1)}\n`);
  } finally {
    api.close();
  }
}

main();
