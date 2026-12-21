import { NavLink } from "react-router";
import { t } from "@/lib/i18n";

/** Switches between everything together and one account or bot. */
export const LogTabs = () => (
  <nav className="flex gap-1">
    {[
      { to: "/logs", name: t("Overview") },
      { to: "/logs/details", name: t("Details") },
    ].map(({ to, name }) => (
      <NavLink
        key={to}
        end
        to={to}
        className="rounded-md px-3 py-1.5 text-sm text-muted-foreground hover:bg-accent/60 aria-[current=page]:bg-accent aria-[current=page]:font-medium aria-[current=page]:text-foreground"
      >
        {name}
      </NavLink>
    ))}
  </nav>
);
