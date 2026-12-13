"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";

// Every customer screen can be read in English or Hindi. Strings live next to the screen that
// uses them as t("English", "हिंदी") pairs, so a screen's two languages are edited together.
// The server renders English; a saved choice switches the page after it loads.

export type Lang = "en" | "hi";

const STORAGE_KEY = "buildcost_lang";

interface LangContextValue {
  lang: Lang;
  setLang: (lang: Lang) => void;
  t: (en: string, hi: string) => string;
}

const LangContext = createContext<LangContextValue>({
  lang: "en",
  setLang: () => undefined,
  t: (en) => en,
});

export function LanguageProvider({ children }: { children: React.ReactNode }) {
  const [lang, setLangState] = useState<Lang>("en");

  useEffect(() => {
    const saved = window.localStorage.getItem(STORAGE_KEY);
    if (saved === "hi" || saved === "en") setLangState(saved);
  }, []);

  useEffect(() => {
    document.documentElement.lang = lang;
  }, [lang]);

  const setLang = useCallback((next: Lang) => {
    setLangState(next);
    window.localStorage.setItem(STORAGE_KEY, next);
  }, []);

  const value = useMemo<LangContextValue>(
    () => ({ lang, setLang, t: (en: string, hi: string) => (lang === "hi" ? hi : en) }),
    [lang, setLang],
  );

  return <LangContext.Provider value={value}>{children}</LangContext.Provider>;
}

export function useLang(): LangContextValue {
  return useContext(LangContext);
}
