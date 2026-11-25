export type Locale = "ar" | "en";
export type Direction = "rtl" | "ltr";

export function getLocaleDirection(locale: Locale): Direction {
  return locale === "ar" ? "rtl" : "ltr";
}
