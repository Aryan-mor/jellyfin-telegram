import { Film, Newspaper } from "lucide-react";
import { t } from "@/lib/i18n";

/** The two kinds of channels the library is filled from. */
export const sourceScreens = () => [
  { path: "/sources/files", label: t("Direct files"), icon: Film },
  { path: "/sources/news", label: t("News channels"), icon: Newspaper },
];
