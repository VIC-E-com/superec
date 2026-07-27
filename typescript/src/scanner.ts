import { validationError } from "./errors.js";

const maxNestingDepth = 64;

/**
 * Walks raw JSON text without materializing values, rejecting duplicate
 * object members, nesting beyond 64 levels, and trailing data. This mirrors
 * the Go SDK's defensive scan so extension payloads embedded in the document
 * are checked with the same strictness.
 */
export function rejectDuplicateMembers(text: string): void {
  const scanner = new Scanner(text);
  scanner.walkValue("$", 0);
  scanner.skipWhitespace();
  if (!scanner.atEnd()) {
    throw validationError("json", "$", "trailing JSON data");
  }
}

class Scanner {
  private position = 0;

  constructor(private readonly text: string) {}

  atEnd(): boolean {
    return this.position >= this.text.length;
  }

  skipWhitespace(): void {
    while (this.position < this.text.length) {
      const unit = this.text.charCodeAt(this.position);
      if (unit === 0x20 || unit === 0x09 || unit === 0x0a || unit === 0x0d) {
        this.position++;
      } else {
        return;
      }
    }
  }

  private fail(path: string, message: string): never {
    throw validationError("json", path, message);
  }

  private peek(): number {
    if (this.atEnd()) {
      this.fail("$", "unexpected end of JSON input");
    }
    return this.text.charCodeAt(this.position);
  }

  walkValue(path: string, depth: number): void {
    if (depth > maxNestingDepth) {
      throw validationError("size", path, "JSON nesting exceeds 64 levels");
    }
    this.skipWhitespace();
    const unit = this.peek();
    switch (unit) {
      case 0x7b: // {
        this.walkObject(path, depth);
        return;
      case 0x5b: // [
        this.walkArray(path, depth);
        return;
      case 0x22: // "
        this.walkString(path);
        return;
      case 0x74: // t
        this.walkLiteral("true", path);
        return;
      case 0x66: // f
        this.walkLiteral("false", path);
        return;
      case 0x6e: // n
        this.walkLiteral("null", path);
        return;
      default:
        this.walkNumber(path);
    }
  }

  private walkObject(path: string, depth: number): void {
    this.position++; // {
    const seen = new Set<string>();
    this.skipWhitespace();
    if (this.peek() === 0x7d) {
      this.position++;
      return;
    }
    for (;;) {
      this.skipWhitespace();
      if (this.peek() !== 0x22) {
        this.fail(path, "object member name must be a string");
      }
      const key = this.walkString(path);
      if (seen.has(key)) {
        this.fail(path + "." + key, "duplicate JSON member");
      }
      seen.add(key);
      this.skipWhitespace();
      if (this.peek() !== 0x3a) {
        this.fail(path + "." + key, "expected ':' after object member name");
      }
      this.position++;
      this.walkValue(path + "." + key, depth + 1);
      this.skipWhitespace();
      const next = this.peek();
      if (next === 0x2c) {
        this.position++;
        continue;
      }
      if (next === 0x7d) {
        this.position++;
        return;
      }
      this.fail(path, "expected ',' or '}' in object");
    }
  }

  private walkArray(path: string, depth: number): void {
    this.position++; // [
    this.skipWhitespace();
    if (this.peek() === 0x5d) {
      this.position++;
      return;
    }
    for (let index = 0; ; index++) {
      this.walkValue(`${path}[${index}]`, depth + 1);
      this.skipWhitespace();
      const next = this.peek();
      if (next === 0x2c) {
        this.position++;
        continue;
      }
      if (next === 0x5d) {
        this.position++;
        return;
      }
      this.fail(path, "expected ',' or ']' in array");
    }
  }

  private walkString(path: string): string {
    this.position++; // opening quote
    let value = "";
    for (;;) {
      if (this.atEnd()) {
        this.fail(path, "unterminated string");
      }
      const unit = this.text.charCodeAt(this.position);
      if (unit === 0x22) {
        this.position++;
        return value;
      }
      if (unit === 0x5c) {
        this.position++;
        if (this.atEnd()) {
          this.fail(path, "unterminated escape sequence");
        }
        const escape = this.text[this.position]!;
        this.position++;
        if (escape === "u") {
          const hex = this.text.slice(this.position, this.position + 4);
          if (!/^[0-9a-fA-F]{4}$/.test(hex)) {
            this.fail(path, "invalid \\u escape sequence");
          }
          this.position += 4;
          value += String.fromCharCode(parseInt(hex, 16));
        } else if ('"\\/bfnrt'.includes(escape)) {
          value += escape;
        } else {
          this.fail(path, `invalid escape sequence \\${escape}`);
        }
        continue;
      }
      if (unit < 0x20) {
        this.fail(path, "unescaped control character in string");
      }
      value += this.text[this.position];
      this.position++;
    }
  }

  private walkLiteral(literal: string, path: string): void {
    if (this.text.slice(this.position, this.position + literal.length) !== literal) {
      this.fail(path, `invalid literal; expected ${literal}`);
    }
    this.position += literal.length;
  }

  private walkNumber(path: string): void {
    const rest = this.text.slice(this.position);
    const match = /^-?(0|[1-9]\d*)(\.\d+)?([eE][+-]?\d+)?/.exec(rest);
    if (match === null || match[0] === "") {
      this.fail(path, "invalid JSON value");
    }
    this.position += match[0].length;
  }
}
