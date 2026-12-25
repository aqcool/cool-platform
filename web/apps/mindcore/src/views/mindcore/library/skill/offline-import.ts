import yaml from "js-yaml";

export interface ImportedSkillFile {
  path: string;
  content: string;
}

export interface ParsedSkillCandidate {
  id: string;
  name: string;
  description: string;
  content: string;
  files: ImportedSkillFile[];
  sourceLabel: string;
}

interface RawTextEntry {
  path: string;
  content: string;
}

const IGNORED_SEGMENTS = new Set(["__macosx", ".git", ".svn", "node_modules", ".idea", ".vscode"]);
const IGNORED_FILENAMES = new Set([".ds_store", "thumbs.db"]);
const BINARY_EXTENSIONS = new Set([
  "png",
  "jpg",
  "jpeg",
  "gif",
  "webp",
  "ico",
  "bmp",
  "pdf",
  "zip",
  "tar",
  "gz",
  "7z",
  "rar",
  "mp3",
  "mp4",
  "wav",
  "mov",
  "woff",
  "woff2",
  "ttf",
  "otf",
  "eot",
  "exe",
  "dll",
  "so",
  "dylib",
  "wasm",
  "pyc",
  "class",
]);

const textDecoder = new TextDecoder("utf-8", { fatal: false });

function normalizeEntryPath(raw: string): string {
  return raw
    .trim()
    .replaceAll("\\", "/")
    .replace(/^\/+/, "")
    .replace(/\/{2,}/g, "/");
}

function shouldIgnorePath(entryPath: string): boolean {
  if (!entryPath || entryPath.endsWith("/")) return true;
  const segments = entryPath.split("/").filter(Boolean);
  if (!segments.length) return true;
  if (segments.some((seg) => IGNORED_SEGMENTS.has(seg.toLowerCase()))) return true;
  const filename = segments.at(-1)?.toLowerCase() || "";
  if (IGNORED_FILENAMES.has(filename) || filename.startsWith("._")) return true;
  const ext = filename.includes(".") ? filename.split(".").pop() || "" : "";
  if (ext && BINARY_EXTENSIONS.has(ext)) return true;
  return false;
}

function isLikelyBinary(bytes: Uint8Array): boolean {
  const sampleLen = Math.min(bytes.length, 4096);
  for (let i = 0; i < sampleLen; i++) {
    if (bytes[i] === 0) return true;
  }
  return false;
}

async function inflateRaw(compressed: Uint8Array): Promise<Uint8Array> {
  if (typeof DecompressionStream === "undefined") {
    throw new Error("当前浏览器不支持 ZIP 解压，请改用文件夹或 SKILL.md 导入");
  }
  const stream = new Blob([new Uint8Array(compressed)]).stream().pipeThrough(new DecompressionStream("deflate-raw"));
  const buffer = await new Response(stream).arrayBuffer();
  return new Uint8Array(buffer);
}

async function extractZipTextEntries(buffer: ArrayBuffer): Promise<RawTextEntry[]> {
  const view = new DataView(buffer);
  const bytes = new Uint8Array(buffer);

  // Find End of Central Directory record (signature 0x06054b50)
  const minOffset = Math.max(0, bytes.length - 65557);
  let eocdOffset = -1;
  for (let offset = bytes.length - 22; offset >= minOffset; offset--) {
    if (view.getUint32(offset, true) === 0x06054b50) {
      eocdOffset = offset;
      break;
    }
  }
  if (eocdOffset < 0) {
    throw new Error("无效的 ZIP 压缩包");
  }

  const totalEntries = view.getUint16(eocdOffset + 10, true);
  const cdOffset = view.getUint32(eocdOffset + 16, true);

  const entries: RawTextEntry[] = [];
  let cursor = cdOffset;

  for (let i = 0; i < totalEntries && cursor + 46 <= bytes.length; i++) {
    if (view.getUint32(cursor, true) !== 0x02014b50) break;
    const compressionMethod = view.getUint16(cursor + 10, true);
    const compressedSize = view.getUint32(cursor + 20, true);
    const nameLength = view.getUint16(cursor + 28, true);
    const extraLength = view.getUint16(cursor + 30, true);
    const commentLength = view.getUint16(cursor + 32, true);
    const localHeaderOffset = view.getUint32(cursor + 42, true);

    const rawName = textDecoder.decode(bytes.subarray(cursor + 46, cursor + 46 + nameLength));
    cursor += 46 + nameLength + extraLength + commentLength;

    const entryPath = normalizeEntryPath(rawName);
    if (shouldIgnorePath(entryPath)) continue;
    if (localHeaderOffset + 30 > bytes.length) continue;
    if (view.getUint32(localHeaderOffset, true) !== 0x04034b50) continue;

    const localNameLength = view.getUint16(localHeaderOffset + 26, true);
    const localExtraLength = view.getUint16(localHeaderOffset + 28, true);
    const dataStart = localHeaderOffset + 30 + localNameLength + localExtraLength;
    const dataEnd = dataStart + compressedSize;
    if (dataEnd > bytes.length) continue;

    const compressed = bytes.subarray(dataStart, dataEnd);
    let contentBytes: Uint8Array;
    if (compressionMethod === 0) {
      contentBytes = compressed;
    } else if (compressionMethod === 8) {
      contentBytes = await inflateRaw(compressed);
    } else {
      continue;
    }

    if (isLikelyBinary(contentBytes)) continue;
    entries.push({
      path: entryPath,
      content: textDecoder.decode(contentBytes),
    });
  }

  return entries;
}

function summarizeMarkdown(body: string): string {
  const lines = body
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter((line) => line && !line.startsWith("#") && !line.startsWith("```") && !line.startsWith("---"));
  const first = lines[0] || "";
  return first.length > 120 ? `${first.slice(0, 120)}…` : first;
}

function parseSkillMarkdown(raw: string, fallbackName: string) {
  const trimmed = raw.replace(/^\uFEFF/, "");
  let name = fallbackName;
  let description = "";
  let body = trimmed.trim();

  const fmMatch = trimmed.match(/^---\r?\n([\s\S]*?)\r?\n---(?:\r?\n|$)/);
  if (fmMatch) {
    try {
      const parsed = yaml.load(fmMatch[1]) as Record<string, unknown> | null;
      if (parsed && typeof parsed === "object") {
        if (typeof parsed.name === "string" && parsed.name.trim()) {
          name = parsed.name.trim();
        }
        if (typeof parsed.description === "string" && parsed.description.trim()) {
          description = parsed.description.trim();
        }
      }
    } catch {
      // Fall back to raw content if YAML frontmatter is malformed.
    }
    const strippedBody = trimmed.slice(fmMatch[0].length).trim();
    if (strippedBody) body = strippedBody;
  }

  if (!description) {
    description = summarizeMarkdown(body) || `${name} 技能`;
  }

  return {
    name: name || "未命名技能",
    description,
    content: body || trimmed.trim(),
  };
}

function sanitizeSkillFilePath(relativePath: string): string {
  const normalized = normalizeEntryPath(relativePath);
  const segments = normalized.split("/").filter((seg) => seg && seg !== ".");
  if (!segments.length || segments.some((seg) => seg === "..")) return "";
  if (segments.at(-1)?.toLowerCase() === "skill.md") return "";
  return segments.join("/");
}

function parseSkillsFromEntries(entries: RawTextEntry[], sourceLabel: string): ParsedSkillCandidate[] {
  const skillDocs = entries.filter((entry) => {
    const base = entry.path.split("/").pop()?.toLowerCase();
    return base === "skill.md";
  });

  if (!skillDocs.length) return [];

  // Sort shallowest first so nested SKILL.md roots are handled cleanly
  const skillRoots = skillDocs
    .map((doc) => {
      const idx = doc.path.lastIndexOf("/");
      const dir = idx >= 0 ? doc.path.slice(0, idx) : "";
      return { doc, dir };
    })
    .sort((a, b) => a.dir.split("/").length - b.dir.split("/").length);

  const rootDirs = skillRoots.map((r) => r.dir);

  return skillRoots.map(({ doc, dir }, index) => {
    const fallbackName =
      dir.split("/").filter(Boolean).pop() ||
      sourceLabel.replace(/\.(zip|skill|md|json)$/i, "") ||
      `skill-${index + 1}`;
    const parsed = parseSkillMarkdown(doc.content, fallbackName);

    const files: ImportedSkillFile[] = [];
    const seenPaths = new Set<string>();

    for (const entry of entries) {
      if (entry.path === doc.path) continue;
      let relative = "";
      if (dir === "") {
        // Check it does not belong to a deeper skill root
        const inOtherRoot = rootDirs.some(
          (other) => other !== "" && (entry.path === other || entry.path.startsWith(`${other}/`))
        );
        if (inOtherRoot) continue;
        relative = entry.path;
      } else {
        if (!entry.path.startsWith(`${dir}/`)) continue;
        const inDeeperRoot = rootDirs.some(
          (other) =>
            other !== dir &&
            other.startsWith(`${dir}/`) &&
            entry.path.startsWith(`${other}/`)
        );
        if (inDeeperRoot) continue;
        relative = entry.path.slice(dir.length + 1);
      }

      const cleanPath = sanitizeSkillFilePath(relative);
      if (!cleanPath || seenPaths.has(cleanPath)) continue;
      seenPaths.add(cleanPath);
      files.push({ path: cleanPath, content: entry.content });
    }

    files.sort((a, b) => a.path.localeCompare(b.path));

    return {
      id: `${sourceLabel}:${dir || "root"}:${index}`,
      name: parsed.name,
      description: parsed.description,
      content: parsed.content,
      files,
      sourceLabel: dir || sourceLabel,
    };
  });
}

function parseSkillsFromJson(raw: string, sourceLabel: string): ParsedSkillCandidate[] {
  const parsed = JSON.parse(raw);
  const items = Array.isArray(parsed)
    ? parsed
    : Array.isArray(parsed?.skills)
      ? parsed.skills
      : Array.isArray(parsed?.items)
        ? parsed.items
        : [parsed];

  const results: ParsedSkillCandidate[] = [];
  items.forEach((item: Record<string, unknown>, index: number) => {
    if (!item || typeof item !== "object") return;
    const content = typeof item.content === "string" ? item.content.trim() : "";
    if (!content) return;
    const name =
      (typeof item.name === "string" && item.name.trim()) ||
      sourceLabel.replace(/\.json$/i, "") ||
      `skill-${index + 1}`;
    const description =
      (typeof item.description === "string" && item.description.trim()) ||
      summarizeMarkdown(content) ||
      `${name} 技能`;

    let rawFiles: unknown[] = [];
    if (Array.isArray(item.files)) {
      rawFiles = item.files;
    } else if (typeof item.docs_json === "string" && item.docs_json.trim()) {
      try {
        const docs = JSON.parse(item.docs_json);
        if (Array.isArray(docs)) rawFiles = docs;
      } catch {
        rawFiles = [];
      }
    }

    const seen = new Set<string>();
    const files: ImportedSkillFile[] = [];
    for (const file of rawFiles) {
      if (!file || typeof file !== "object") continue;
      const cleanPath = sanitizeSkillFilePath(String((file as Record<string, unknown>).path || ""));
      if (!cleanPath || seen.has(cleanPath)) continue;
      seen.add(cleanPath);
      files.push({
        path: cleanPath,
        content: String((file as Record<string, unknown>).content || ""),
      });
    }

    results.push({
      id: `${sourceLabel}:json:${index}`,
      name,
      description,
      content,
      files,
      sourceLabel,
    });
  });

  return results;
}

export async function parseOfflineSkillFiles(fileList: File[]): Promise<ParsedSkillCandidate[]> {
  if (!fileList.length) return [];

  // Folder upload (webkitRelativePath present)
  const hasRelativePaths = fileList.some((file) => Boolean(file.webkitRelativePath));
  if (hasRelativePaths) {
    const entries: RawTextEntry[] = [];
    for (const file of fileList) {
      const entryPath = normalizeEntryPath(file.webkitRelativePath || file.name);
      if (shouldIgnorePath(entryPath)) continue;
      const bytes = new Uint8Array(await file.arrayBuffer());
      if (isLikelyBinary(bytes)) continue;
      entries.push({ path: entryPath, content: textDecoder.decode(bytes) });
    }
    const candidates = parseSkillsFromEntries(entries, fileList[0]?.webkitRelativePath?.split("/")[0] || "文件夹");
    if (!candidates.length) {
      throw new Error("所选文件夹中未找到 SKILL.md");
    }
    return candidates;
  }

  const results: ParsedSkillCandidate[] = [];
  for (const file of fileList) {
    const lowerName = file.name.toLowerCase();
    if (lowerName.endsWith(".zip") || lowerName.endsWith(".skill")) {
      const entries = await extractZipTextEntries(await file.arrayBuffer());
      const candidates = parseSkillsFromEntries(entries, file.name);
      if (!candidates.length) {
        throw new Error(`压缩包「${file.name}」中未找到 SKILL.md`);
      }
      results.push(...candidates);
    } else if (lowerName.endsWith(".json")) {
      const text = await file.text();
      const candidates = parseSkillsFromJson(text, file.name);
      if (!candidates.length) {
        throw new Error(`文件「${file.name}」中未找到有效的技能定义`);
      }
      results.push(...candidates);
    } else if (lowerName.endsWith(".md") || lowerName.endsWith(".markdown")) {
      const text = await file.text();
      const fallbackName = file.name.replace(/\.(md|markdown)$/i, "");
      const parsed = parseSkillMarkdown(text, fallbackName === "SKILL" ? "导入技能" : fallbackName);
      results.push({
        id: `${file.name}:md`,
        name: parsed.name,
        description: parsed.description,
        content: parsed.content,
        files: [],
        sourceLabel: file.name,
      });
    } else {
      throw new Error(`不支持的文件格式：${file.name}（支持 .zip、.skill、.md、.json 或文件夹）`);
    }
  }

  return results;
}
