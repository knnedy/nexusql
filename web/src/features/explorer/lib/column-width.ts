/** One grid column: its name, normalised type, and the header's second line. */
export interface ColumnSpec {
  name: string;
  type: string | null;
  sub: string;
}

const BY_TYPE: Record<string, number> = {
  boolean: 80,
  smallint: 96, integer: 96, bigint: 96, serial: 96, bigserial: 96, numeric: 96, real: 96, "double precision": 96,
  date: 120, time: 120, interval: 120,
  timestamp: 184, timestamptz: 184,
  uuid: 296,
  char: 240, varchar: 240, text: 240, json: 240, jsonb: 240, bytea: 240,
};
const FILLS = new Set(["char", "varchar", "text", "json", "jsonb"]);
const OTHER = 160; // enums and types the grid does not know
const MAX_FILL = 560;

// Rough glyph widths of the header's name (body sans) and type line (caption mono), plus padding and sort icon.
const headerNeeds = ({ name, sub }: ColumnSpec) => 28 + Math.max(name.length * 7.5 + 18, sub.length * 7.2);
const roundUp = (px: number) => Math.ceil(px / 8) * 8;

/** Starting widths: by type and header, with the view's spare room shared by text columns. */
export function columnWidths(specs: ColumnSpec[], room: number): Record<string, number> {
  const widths: Record<string, number> = {};
  for (const spec of specs) {
    const base = (spec.type && BY_TYPE[spec.type]) || OTHER;
    widths[spec.name] = Math.max(base, roundUp(headerNeeds(spec)));
  }
  const fill = specs.filter((s) => s.type && FILLS.has(s.type));
  const spare = room - Object.values(widths).reduce((a, b) => a + b, 0);
  if (fill.length && spare > 0) {
    const share = Math.floor(spare / fill.length);
    for (const s of fill) widths[s.name] = Math.min(MAX_FILL, widths[s.name] + share);
  }
  return widths;
}
