export interface TextSegment {
  literal?: string;
  placeholder?: string;
}

export interface DecodeResult {
  segments: TextSegment[];
  error?: string;
}

/**
 * Splits authored text into literal and {name} placeholder segments using the
 * same rules as the Go validator: {{ and }} escape braces, single braces must
 * form a nonempty placeholder, and unmatched braces are errors.
 */
export function decodeText(text: string): DecodeResult {
  const runes = [...text];
  const segments: TextSegment[] = [];
  let literal = "";
  const flush = (): void => {
    if (literal.length > 0) {
      segments.push({ literal });
      literal = "";
    }
  };
  for (let i = 0; i < runes.length; i += 1) {
    const rune = runes[i];
    if (rune === "{") {
      if (i + 1 < runes.length && runes[i + 1] === "{") {
        literal += "{";
        i += 1;
        continue;
      }
      flush();
      let end = -1;
      for (let j = i + 1; j < runes.length; j += 1) {
        if (runes[j] === "{") {
          break;
        }
        if (runes[j] === "}") {
          end = j;
          break;
        }
      }
      if (end < 0) {
        return { segments: [], error: `unclosed placeholder at character ${i + 1}; use {{ for a literal brace` };
      }
      const name = runes.slice(i + 1, end).join("");
      if (name.trim().length === 0) {
        return { segments: [], error: `empty placeholder at character ${i + 1}` };
      }
      segments.push({ placeholder: name });
      i = end;
      continue;
    }
    if (rune === "}") {
      if (i + 1 < runes.length && runes[i + 1] === "}") {
        literal += "}";
        i += 1;
        continue;
      }
      return { segments: [], error: `unmatched closing brace at character ${i + 1}; use }} for a literal brace` };
    }
    literal += rune;
  }
  flush();
  return { segments };
}

export function validatePlaceholders(text: string, names: ReadonlySet<string>): string | null {
  const result = decodeText(text);
  if (result.error) {
    return `Text: ${result.error}`;
  }
  for (const segment of result.segments) {
    if (segment.placeholder && !names.has(segment.placeholder)) {
      return `Text references unknown variable {${segment.placeholder}}.`;
    }
  }
  return null;
}

export function renderTextPreview(text: string, values: ReadonlyMap<string, unknown>): string {
  const result = decodeText(text);
  if (result.error) {
    return text;
  }
  return result.segments
    .map((segment) => {
      if (segment.literal !== undefined) {
        return segment.literal;
      }
      if (segment.placeholder) {
        const value = values.get(segment.placeholder);
        return value === undefined ? `{${segment.placeholder}}` : String(value);
      }
      return "";
    })
    .join("");
}
