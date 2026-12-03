/**
 * Lightweight preset registry and URL helpers for Text in Image (https://textinimage.com/).
 */
export const HOMEPAGE_URL = "https://textinimage.com/";

export interface Preset {
  id: string;
  ratioOrScale: string;
  description: string;
}

const PRESETS: readonly Preset[] = [
  {
    "id": "caption-top-strip",
    "ratioOrScale": "4:5",
    "description": "add white header strip above photo with centered bold sans-serif caption"
  },
  {
    "id": "speech-bubble",
    "ratioOrScale": "1:1",
    "description": "rounded comic dialogue bubble with dynamic tail anchor toward subject"
  },
  {
    "id": "dseg7-datestamp",
    "ratioOrScale": "3:2",
    "description": "retro 90s digital camera orange 7-segment date stamp in bottom-right safe zone"
  },
  {
    "id": "circle-badge",
    "ratioOrScale": "1:1",
    "description": "polar arc glyph placement around outer radius with balanced kerning"
  },
  {
    "id": "quote-overlay",
    "ratioOrScale": "4:5",
    "description": "high-contrast quote typography with round-join outline and soft drop shadow"
  }
];

export function listPresets(): Preset[] {
  return PRESETS.map((p) => ({ ...p }));
}

export function getPreset(id: string): Preset | undefined {
  const key = id.trim().toLowerCase();
  return PRESETS.find((p) => p.id === key);
}

export function buildWorkflowUrl(path = ""): string {
  const clean = path.trim().replace(/^\/+/, "");
  if (!clean) return HOMEPAGE_URL;
  return `${HOMEPAGE_URL.replace(/\/+$/, "")}/${clean}`;
}
