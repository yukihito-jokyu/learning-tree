// 開発フローの実装の設計書（design.py）が使う、TypeScript の読み手。
//
// 引数に受けた領域のフォルダ（relay など）の tsconfig.json を、リポジトリの typescript（7.0.2）のコンパイラで開き、
// src の .ts のファイル（.d.ts・.test.ts・.spec.ts を除く）ごとに、export の名前（export class の公開のメソッドは クラス.メソッド）と、
// コンパイラが解いた相対の import の先を JSON で出す。解けない相対の import は unresolved に入れる。並べ替えは design.py がする。
// typescript/unstable/sync は安定の約束のない API で、版を上げて形が変わったら .flow/tests/test_design.py が落ちる。
// node 26 が型を外してそのまま動かす（node tsapi.ts <領域のフォルダ>）。
import { realpathSync } from "node:fs";
import path from "node:path";
import { SyntaxKind } from "typescript/unstable/ast";
import type { ModifierLike, NodeArray, Statement, StringLiteral } from "typescript/unstable/ast";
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

function isRelative(spec: string): boolean {
  return spec.startsWith("./") || spec.startsWith("../");
}

function hasModifier(modifiers: NodeArray<ModifierLike> | undefined, kinds: ReadonlySet<SyntaxKind>): boolean {
  return (modifiers ?? []).some((m) => kinds.has(m.kind));
}

function toPosix(root: string, file: string): string {
  return path.relative(root, file).split(path.sep).join("/");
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

// コンパイラが解いた指定の先のファイル（getSourceFileNames の綴りに戻す）。解けなければ undefined
function resolveFile(project: Project, byLower: ReadonlyMap<string, string>, spec: StringLiteral): string | undefined {
  const target = project.checker.getSymbolAtLocation(spec)?.declarations[0]?.path;
  return target === undefined ? undefined : byLower.get(target.toLowerCase());
}

function readFile(project: Project, byLower: ReadonlyMap<string, string>, root: string, fileName: string): FileApi {
  const sf = project.program.getSourceFile(fileName);
  if (sf === undefined) {
    throw new Error(`${fileName} を読めない`);
  }
  const names = new Set<string>();
  const moduleSymbol = project.checker.getSymbolAtLocation(sf);
  for (const key of moduleSymbol?.getExports().keys() ?? []) {
    names.add(unescapeLeadingUnderscores(key));
  }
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
    const resolved = resolveFile(project, byLower, spec);
    if (resolved === undefined) {
      unresolved.add(spec.text);
    } else {
      deps.add(toPosix(root, resolved));
    }
  }
  return {
    path: toPosix(root, fileName),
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
  const root = realpathSync(path.resolve(arg));
  const api = new API({ cwd: root });
  try {
    const snapshot = api.updateSnapshot({ openProjects: [path.join(root, "tsconfig.json")] });
    const [project] = snapshot.getProjects();
    if (project === undefined) {
      throw new Error(`${root} の tsconfig.json を開けない`);
    }
    const all = project.program.getSourceFileNames();
    const byLower = new Map(all.map((f) => [f.toLowerCase(), f]));
    const src = path.join(root, "src") + path.sep;
    const files = all
      .filter((f) => f.startsWith(src) && !f.split(path.sep).includes("node_modules"))
      .filter((f) => f.endsWith(".ts") && !SKIP.some((s) => f.endsWith(s)))
      .map((f) => readFile(project, byLower, root, f));
    process.stdout.write(`${JSON.stringify(files, null, 1)}\n`);
  } finally {
    api.close();
  }
}

main();
