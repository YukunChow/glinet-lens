import { useSyncExternalStore } from 'react';
import english from './locales/en.json';

type Language = 'zh' | 'en';
const preferenceKey = 'glinet-lens-language';
const listeners = new Set<() => void>();
const messages: Record<string, string> = english;

export function readPreference(key: string) {
  try { return localStorage.getItem(key); } catch { return null; }
}

export function writePreference(key: string, value: string) {
  try { localStorage.setItem(key, value); } catch { /* This tab still keeps its selection. */ }
}

function preferredLanguage(): Language {
  const saved = readPreference(preferenceKey);
  if (saved === 'zh' || saved === 'en') return saved;
  const primary = navigator.languages?.[0] || navigator.language;
  return /^zh(?:-|$)/i.test(primary) ? 'zh' : 'en';
}

let language = preferredLanguage();
export const getLocale = () => language === 'zh' ? 'zh-CN' : 'en';
document.documentElement.lang = getLocale();

function applyLanguage(next: Language) {
  if (language === next) return;
  language = next;
  document.documentElement.lang = getLocale();
  for (const notify of listeners) notify();
}

export function selectLanguage(next: Language) {
  writePreference(preferenceKey, next);
  applyLanguage(next);
}

window.addEventListener('storage', (event) => {
  if (event.key === preferenceKey || event.key === null) applyLanguage(preferredLanguage());
});

function subscribe(notify: () => void) {
  listeners.add(notify);
  return () => { listeners.delete(notify); };
}

export const useLanguage = () => useSyncExternalStore(subscribe, () => language);

// Look up complete messages first so each language can order interpolated values independently.
export function tr(key: string, ...values: (string | number | null | undefined)[]): string {
  const message = language === 'en' && Object.hasOwn(messages, key) ? messages[key] : key;
  if (!values.length) return message;
  return message.replace(/\{(\d+)\}/g, (_, index) => String(values[Number(index)] ?? ''));
}
