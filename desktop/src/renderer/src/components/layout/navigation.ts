import {
  Bot,
  Cable,
  CloudUpload,
  Film,
  Filter,
  Globe,
  HardDrive,
  Home,
  Images,
  KeyRound,
  Languages,
  Newspaper,
  Radio,
  ScrollText,
  Share2,
  Tv,
  UserRound,
  type LucideIcon,
} from "lucide-react";
import type { ServiceState } from "@/features/service/schema";
import { t } from "@/lib/i18n";

export interface NavItem {
  path: string;
  label: string;
  icon: LucideIcon;
  /** Something on this screen needs a look. */
  alert?: boolean;
}

export interface NavGroup {
  title: string;
  items: NavItem[];
}

const botNeedsLook = ({ connected, ok, admin, error }: ServiceState["bots"][number]) =>
  !connected || !ok || !admin || error !== "";

const sourceItems = (state: ServiceState): NavItem[] => {
  const signedIn = state.telegram.length > 0;
  const items: (NavItem & { shown: boolean })[] = [
    { path: "/sources/filter", label: t("Auto-add filter"), icon: Filter, shown: true },
    {
      path: "/sources/files",
      label: t("Direct files"),
      icon: Film,
      shown: state.sources && signedIn,
    },
    {
      path: "/sources/news",
      label: t("News channels"),
      icon: Newspaper,
      shown: state.sources && signedIn,
    },
    { path: "/local-files", label: t("Local files"), icon: HardDrive, shown: state.local },
    {
      path: "/upload-pace",
      label: t("Upload pace"),
      icon: CloudUpload,
      shown: state.pace != null && signedIn,
    },
  ];
  return items.filter(({ shown }) => shown);
};

/** The screens this service has, in the order of the sidebar. */
export const navigation = (state: ServiceState): NavGroup[] => [
  {
    title: t("General"),
    items: [
      { path: "/", label: t("Overview"), icon: Home },
      { path: "/sign-in-details", label: t("Sign in details"), icon: KeyRound },
      { path: "/away", label: t("Away from home"), icon: Globe },
    ],
  },
  {
    title: t("Library"),
    items: [
      { path: "/channel", label: t("Main channel"), icon: Tv },
      { path: "/mirrors", label: t("Mirrors"), icon: Radio },
      { path: "/shared-library", label: t("Shared library"), icon: Share2 },
      { path: "/home-videos", label: t("Home videos"), icon: Images },
      { path: "/subtitles", label: t("Subtitles"), icon: Languages },
    ],
  },
  {
    title: "Telegram",
    items: [
      {
        path: "/accounts",
        label: t("Accounts"),
        icon: UserRound,
        alert: state.telegram.length === 0,
      },
      { path: "/bots", label: t("Bots"), icon: Bot, alert: state.bots.some(botNeedsLook) },
      { path: "/logs", label: t("Logs"), icon: ScrollText },
      { path: "/telegram-api", label: t("API"), icon: Cable },
    ],
  },
  { title: t("Sources"), items: sourceItems(state) },
];
