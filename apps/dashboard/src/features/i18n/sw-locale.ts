import { swExtra } from "./sw-extra";
import { swPhrases } from "./sw-phrases";
import { swTranslations } from "./sw-translations";

export const swLocale = {
  translations: swTranslations,
  phrases: swPhrases,
  extra: swExtra,
};

export type SwLocale = typeof swLocale;
