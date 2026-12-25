import { z } from "zod";
import { splitLines } from "./format";

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const HEX_COLOR_RE = /^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$/;
const SLUG_RE = /^[a-z0-9]+(?:[-_][a-z0-9]+)*$/;
const USERNAME_RE = /^[a-zA-Z0-9._-]+$/;
const NON_SPACE_RE = /^[^\s]+$/;
const PHONE_RE = /^\+?[0-9\s-]{6,24}$/;
const LOCALE_RE = /^[a-zA-Z]{2,3}(?:-[a-zA-Z0-9]{2,8})*$/;
const INT_RE = /^\d+$/;
const SCHEME_RE = /^[a-zA-Z][a-zA-Z0-9+.-]*:$/;

export function isValidEmail(value: string): boolean {
  const trimmed = value.trim();
  return trimmed.length <= 254 && EMAIL_RE.test(trimmed);
}

export function isValidHttpUrl(value: string): boolean {
  try {
    const parsed = new URL(value.trim());
    return (
      (parsed.protocol === "http:" || parsed.protocol === "https:") &&
      parsed.hostname.length > 0
    );
  } catch {
    return false;
  }
}

export function isValidUri(value: string, allowCustomScheme: boolean): boolean {
  const trimmed = value.trim();
  if (!trimmed || /\s/.test(trimmed)) return false;
  try {
    const parsed = new URL(trimmed);
    if (!allowCustomScheme) {
      return (
        (parsed.protocol === "http:" || parsed.protocol === "https:") &&
        parsed.hostname.length > 0
      );
    }
    if (parsed.protocol === "http:" || parsed.protocol === "https:") {
      return parsed.hostname.length > 0;
    }
    return (
      SCHEME_RE.test(parsed.protocol) &&
      (parsed.hostname.length > 0 || parsed.pathname.length > 0)
    );
  } catch {
    return false;
  }
}

export function isValidOrigin(value: string): boolean {
  const trimmed = value.trim();
  try {
    const parsed = new URL(trimmed);
    return (
      (parsed.protocol === "http:" || parsed.protocol === "https:") &&
      parsed.hostname.length > 0 &&
      parsed.origin === trimmed
    );
  } catch {
    return false;
  }
}

export function isValidHexColor(value: string): boolean {
  return HEX_COLOR_RE.test(value.trim());
}

export function isValidSmtpHost(value: string): boolean {
  const trimmed = value.trim();
  if (!trimmed || /\s/.test(trimmed)) return false;
  if (/^https?:\/\//i.test(trimmed) || trimmed.includes("/")) return false;
  return true;
}

export function requiredTrimmed(message: string, max?: number) {
  let schema = z.string().refine((v) => v.trim().length > 0, message);
  if (max !== undefined) {
    schema = schema.refine(
      (v) => v.trim().length <= max,
      `不能超过 ${max} 个字符`,
    );
  }
  return schema;
}

export function optionalTrimmedMax(max: number, label: string) {
  return z
    .string()
    .refine(
      (v) => v.trim().length <= max,
      `${label}不能超过 ${max} 个字符`,
    );
}

export const requiredEmailSchema = z
  .string()
  .refine((v) => v.trim().length > 0, "请输入邮箱地址")
  .refine(isValidEmail, "请输入有效的邮箱地址");

export const optionalEmailSchema = z
  .string()
  .refine(
    (v) => v.trim().length === 0 || isValidEmail(v),
    "请输入有效的邮箱地址",
  );

export function requiredHttpUrlSchema(label: string) {
  return z
    .string()
    .refine((v) => v.trim().length > 0, `请输入${label}`)
    .refine(
      (v) => isValidHttpUrl(v),
      `${label}需为有效的 http:// 或 https:// 地址`,
    );
}

export const optionalHttpUrlSchema = z
  .string()
  .refine(
    (v) => v.trim().length === 0 || isValidHttpUrl(v),
    "请输入有效的 http:// 或 https:// 地址",
  );

export const optionalHexColorSchema = z
  .string()
  .refine(
    (v) => v.trim().length === 0 || isValidHexColor(v),
    "请输入有效的 Hex 颜色值，例如 #18181b",
  );

export const slugSchema = z
  .string()
  .refine((v) => v.trim().length > 0, "请输入 Slug 标识")
  .refine((v) => {
    const t = v.trim();
    return t.length >= 2 && t.length <= 48 && SLUG_RE.test(t);
  }, "Slug 仅支持小写字母、数字、中划线或下划线，长度 2–48 位");

export const usernameSchema = z
  .string()
  .refine((v) => v.trim().length > 0, "请输入用户名")
  .refine((v) => {
    const t = v.trim();
    return t.length >= 2 && t.length <= 64 && USERNAME_RE.test(t);
  }, "用户名需为 2–64 位字母、数字、点、下划线或中划线");

export const optionalUsernameSchema = z
  .string()
  .refine((v) => {
    const t = v.trim();
    return (
      t.length === 0 || (t.length >= 2 && t.length <= 64 && USERNAME_RE.test(t))
    );
  }, "用户名需为 2–64 位字母、数字、点、下划线或中划线");

export const scopeNameSchema = z
  .string()
  .refine((v) => v.trim().length > 0, "请输入权限点名称")
  .refine((v) => {
    const t = v.trim();
    return t.length <= 128 && NON_SPACE_RE.test(t);
  }, "权限点名称不能为空且不能包含空格，例如 read:jobs");

export const roleNameSchema = z
  .string()
  .refine((v) => v.trim().length > 0, "请输入角色名称")
  .refine((v) => {
    const t = v.trim();
    return t.length <= 64 && NON_SPACE_RE.test(t);
  }, "角色名称不能为空且不能包含空格");

export const resourceIndicatorSchema = z
  .string()
  .refine((v) => v.trim().length > 0, "请输入 Resource Indicator")
  .refine((v) => {
    const t = v.trim();
    if (t.includes("#") || /\s/.test(t)) return false;
    try {
      const parsed = new URL(t);
      if (parsed.protocol === "http:" || parsed.protocol === "https:") {
        return parsed.hostname.length > 0;
      }
      if (parsed.protocol === "urn:") {
        return parsed.pathname.length > 0;
      }
      return false;
    } catch {
      return false;
    }
  }, "请输入有效的 URI 标识符（如 https://api.example.com），不能包含 #");

export const optionalPhoneSchema = z
  .string()
  .refine(
    (v) => v.trim().length === 0 || PHONE_RE.test(v.trim()),
    "请输入有效的手机号",
  );

export const localeSchema = z
  .string()
  .refine((v) => v.trim().length > 0, "请输入默认语言代码")
  .refine(
    (v) => LOCALE_RE.test(v.trim()),
    "请输入有效的语言代码，例如 zh-CN 或 en-US",
  );

export function intStringSchema(min: number, max: number, label: string) {
  return z.string().refine((v) => {
    const t = v.trim();
    if (!INT_RE.test(t)) return false;
    const n = Number(t);
    return Number.isSafeInteger(n) && n >= min && n <= max;
  }, `${label}需为 ${min}–${max} 之间的整数`);
}

export function validateUriLines(
  raw: string,
  allowCustomScheme: boolean,
): string | null {
  const lines = splitLines(raw);
  for (let i = 0; i < lines.length; i += 1) {
    if (!isValidUri(lines[i], allowCustomScheme)) {
      return allowCustomScheme
        ? `第 ${i + 1} 行不是有效的 URI 地址`
        : `第 ${i + 1} 行需为有效的 http:// 或 https:// 地址`;
    }
  }
  return null;
}

export function validateOriginLines(raw: string): string | null {
  const lines = splitLines(raw);
  for (let i = 0; i < lines.length; i += 1) {
    if (!isValidOrigin(lines[i])) {
      return `第 ${i + 1} 行需为有效的 Origin（如 https://app.example.com，不能包含路径）`;
    }
  }
  return null;
}
