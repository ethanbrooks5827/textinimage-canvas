export declare const HOMEPAGE_URL: string;
export interface Preset {
  id: string;
  ratioOrScale: string;
  description: string;
}
export declare function listPresets(): Preset[];
export declare function getPreset(id: string): Preset | undefined;
export declare function buildWorkflowUrl(path?: string): string;
