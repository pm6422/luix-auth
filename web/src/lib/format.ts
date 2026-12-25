/**
 * Common timestamp and list text formatting utilities.
 */
export function formatDateTime(value?: string | null): string {
  if (!value) return "—";
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return value;
  return d.toLocaleString("zh-CN", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function splitLines(raw: string): string[] {
  return raw
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter(Boolean);
}

export function joinLines(items?: string[] | null): string {
  return (items ?? []).join("\n");
}

export function safeJsonParse<T>(raw: string | undefined | null, fallback: T): T {
  if (!raw || !raw.trim()) return fallback;
  try {
    return JSON.parse(raw) as T;
  } catch {
    return fallback;
  }
}

export function appTypeLabel(type: string): string {
  switch (type) {
    case "traditional_web":
      return "传统 Web 应用";
    case "spa":
      return "单页应用 (SPA)";
    case "native":
      return "原生应用";
    case "m2m":
      return "机器对机器 (M2M)";
    default:
      return type;
  }
}
