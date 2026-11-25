import { ArticleCardDTO } from "./types";

const OFFLINE_KEY = "tibeb_offline_articles_v1";

export interface OfflineArticleRecord {
  article: ArticleCardDTO;
  savedAt: string;
}

export function getOfflineArticles(): OfflineArticleRecord[] {
  if (typeof window === "undefined") return [];
  try {
    const raw = window.localStorage.getItem(OFFLINE_KEY);
    if (!raw) return [];
    return JSON.parse(raw) as OfflineArticleRecord[];
  } catch {
    return [];
  }
}

export function isArticleSavedOffline(id: string): boolean {
  return getOfflineArticles().some((r) => r.article.id === id);
}

export function saveArticleOffline(article: ArticleCardDTO): void {
  if (typeof window === "undefined") return;
  const list = getOfflineArticles().filter((r) => r.article.id !== article.id);
  list.unshift({ article, savedAt: new Date().toISOString() });
  window.localStorage.setItem(OFFLINE_KEY, JSON.stringify(list.slice(0, 40)));
}

export function removeArticleOffline(id: string): void {
  if (typeof window === "undefined") return;
  const list = getOfflineArticles().filter((r) => r.article.id !== id);
  window.localStorage.setItem(OFFLINE_KEY, JSON.stringify(list));
}

export function getOfflineArticleBySlug(slug: string): ArticleCardDTO | null {
  const hit = getOfflineArticles().find((r) => r.article.slug === slug);
  return hit ? hit.article : null;
}
