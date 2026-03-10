export type SkillSourceType = "clawhub" | "github" | "custom";

export type SkillCategory =
  | "dev-tools"
  | "devops"
  | "data-science"
  | "productivity"
  | "ai"
  | "security"
  | "other";

export interface SkillMeta {
  id: string;
  name: string;
  slug: string;
  sourceType: SkillSourceType;
  sourceUrl?: string;
  description?: string;
  category: SkillCategory;
  tags: string[];
  version: string;
  downloads: number;
  stars: number;
}

export interface SkillPack {
  id: string;
  name: string;
  slug: string;
  description?: string;
  isOfficial: boolean;
  visibility: "public" | "private";
  version: string;
  skills: SkillPackItem[];
}

export interface SkillPackItem {
  skillId: string;
  configOverride: Record<string, unknown>;
  sortOrder: number;
}
