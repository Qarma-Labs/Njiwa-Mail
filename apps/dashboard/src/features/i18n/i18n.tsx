import { createContext, useContext, useEffect, useState, type ReactNode } from "react";
import type { Locale } from "@/types";
import type { SwLocale } from "./sw-locale";

export interface Translations {
  nav: {
    overview: string;
    records: string;
    reports: string;
    profile: string;
    settings: string;
    example: string;
    home: string;
  };
  actions: {
    signIn: string;
    signOut: string;
    register: string;
    save: string;
    cancel: string;
    edit: string;
    delete: string;
    create: string;
    exportCsv: string;
    search: string;
    copy: string;
    print: string;
    previous: string;
    next: string;
  };
  dashboard: {
    tagline: string;
    title: string;
    subtitle: string;
    totalRecords: string;
    activity: string;
    completed: string;
    pending: string;
    quickActions: string;
    recentActivity: string;
  };
  auth: {
    welcomeBack: string;
    createAccount: string;
    forgotPassword: string;
    resetPassword: string;
    emailLabel: string;
    passwordLabel: string;
    demoNotice: string;
  };
  settings: {
    title: string;
    subtitle: string;
    account: string;
    appearance: string;
    notifications: string;
    language: string;
    theme: string;
  };
}

const en: Translations = {
  nav: {
    overview: "Overview",
    records: "Records",
    reports: "Reports",
    profile: "Profile",
    settings: "Settings",
    example: "Example page",
    home: "Home",
  },
  actions: {
    signIn: "Sign in",
    signOut: "Sign out",
    register: "Register",
    save: "Save",
    cancel: "Cancel",
    edit: "Edit",
    delete: "Delete",
    create: "Create",
    exportCsv: "Export CSV",
    search: "Search",
    copy: "Copy",
    print: "Print",
    previous: "Previous",
    next: "Next",
  },
  dashboard: {
    tagline: "WORKSPACE OVERVIEW",
    title: "Welcome to your dashboard",
    subtitle: "A starting point for your next project. All values shown are mock data.",
    totalRecords: "Total records",
    activity: "Activity",
    completed: "Completed",
    pending: "Pending",
    quickActions: "Quick actions",
    recentActivity: "Recent activity",
  },
  auth: {
    welcomeBack: "Welcome back",
    createAccount: "Create an account",
    forgotPassword: "Forgot password",
    resetPassword: "Reset password",
    emailLabel: "Email",
    passwordLabel: "Password",
    demoNotice: "This is a local demo; no account or backend is connected.",
  },
  settings: {
    title: "Settings",
    subtitle: "Manage your preferences and workspace configuration.",
    account: "Account",
    appearance: "Appearance",
    notifications: "Notifications",
    language: "Language",
    theme: "Theme",
  },
};

interface I18nContextType {
  locale: Locale;
  setLocale: (locale: Locale) => void;
  t: Translations;
}

const defaultI18nValue: I18nContextType = {
  locale: "en",
  setLocale: () => {},
  t: en,
};

const I18nContext = createContext<I18nContextType | null>(null);

let swPack: SwLocale | null = null;
let swLoad: Promise<SwLocale> | null = null;

export function detectedLocale(): Locale {
  try {
    const saved = localStorage.getItem("template-locale");
    if (saved === "sw" || saved === "en") return saved;
  } catch {
    /* ignore */
  }
  try {
    const nav = typeof navigator !== "undefined" ? navigator.language : "";
    if (nav.toLowerCase().startsWith("sw")) return "sw";
  } catch {
    /* ignore */
  }
  return "en";
}

export function loadSwLocale(): Promise<SwLocale> {
  if (swPack) return Promise.resolve(swPack);
  if (!swLoad) {
    swLoad = import("./sw-locale").then((mod) => {
      swPack = mod.swLocale;
      return swPack;
    });
  }
  return swLoad;
}

export async function prepareI18n(): Promise<Locale> {
  if (detectedLocale() !== "sw") return "en";
  try {
    await loadSwLocale();
    return "sw";
  } catch {
    return "en";
  }
}

export function I18nProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>(() => (swPack ? detectedLocale() : "en"));
  const [, setSwReady] = useState(!!swPack);

  const setLocale = (next: Locale) => {
    const apply = () => {
      setLocaleState(next);
      try {
        localStorage.setItem("template-locale", next);
      } catch {
        /* ignore */
      }
    };
    if (next === "sw" && !swPack) {
      void loadSwLocale()
        .then(() => {
          setSwReady(true);
          apply();
        })
        .catch(() => {
          /* keep English fallback */
        });
      return;
    }
    apply();
  };

  useEffect(() => {
    if (typeof document !== "undefined") {
      document.documentElement.lang = locale;
    }
  }, [locale]);

  const t = locale === "sw" && swPack ? swPack.translations : en;

  return <I18nContext.Provider value={{ locale, setLocale, t }}>{children}</I18nContext.Provider>;
}

export function useI18n() {
  const context = useContext(I18nContext);
  return context ?? defaultI18nValue;
}

export function usePhrase() {
  const { locale } = useI18n();
  return (text: string) =>
    locale === "sw" && swPack ? (swPack.phrases[text] ?? swPack.extra[text] ?? text) : text;
}
