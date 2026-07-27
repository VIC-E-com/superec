import { validationError } from "./errors.js";

const stringEscapes: ReadonlyMap<number, string> = new Map([
  [0x08, "\\b"],
  [0x09, "\\t"],
  [0x0a, "\\n"],
  [0x0c, "\\f"],
  [0x0d, "\\r"],
  [0x22, '\\"'],
  [0x5c, "\\\\"],
]);

/**
 * Serializes a string per RFC 8785 §3.2.2.2: the minimal escape set, control
 * characters as \u00xx, and lone surrogates replaced with U+FFFD so output is
 * always valid Unicode.
 */
export function canonicalString(value: string): string {
  let out = '"';
  for (let index = 0; index < value.length; index++) {
    const unit = value.charCodeAt(index);
    const escape = stringEscapes.get(unit);
    if (escape !== undefined) {
      out += escape;
    } else if (unit < 0x20) {
      out += "\\u" + unit.toString(16).padStart(4, "0");
    } else if (unit >= 0xd800 && unit <= 0xdbff) {
      const next = index + 1 < value.length ? value.charCodeAt(index + 1) : 0;
      if (next >= 0xdc00 && next <= 0xdfff) {
        out += value[index]! + value[index + 1]!;
        index++;
      } else {
        out += "�";
      }
    } else if (unit >= 0xdc00 && unit <= 0xdfff) {
      out += "�";
    } else {
      out += value[index];
    }
  }
  return out + '"';
}

/**
 * Serializes a number per RFC 8785 §3.2.2.3, which is exactly ECMAScript's
 * Number::toString with -0 normalized to 0. Non-finite numbers are rejected.
 */
export function canonicalNumber(value: number): string {
  if (!Number.isFinite(value)) {
    throw validationError("json", "", "non-finite numbers are not valid JSON");
  }
  if (Object.is(value, -0)) {
    return "0";
  }
  return String(value);
}

/**
 * Canonicalizes a parsed JSON value per RFC 8785: object members sorted by
 * UTF-16 code units (ECMAScript's default string ordering), minimal
 * whitespace, deterministic numbers and strings.
 */
export function canonicalize(value: unknown): string {
  if (value === null) {
    return "null";
  }
  switch (typeof value) {
    case "boolean":
      return value ? "true" : "false";
    case "number":
      return canonicalNumber(value);
    case "string":
      return canonicalString(value);
    case "object": {
      if (Array.isArray(value)) {
        return "[" + value.map((item) => canonicalize(item)).join(",") + "]";
      }
      const record = value as Record<string, unknown>;
      const keys = Object.keys(record).sort();
      const members = keys.map((key) => canonicalString(key) + ":" + canonicalize(record[key]));
      return "{" + members.join(",") + "}";
    }
    default:
      throw validationError("json", "", `unsupported JSON value of type ${typeof value}`);
  }
}
