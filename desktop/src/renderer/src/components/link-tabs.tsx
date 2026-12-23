import { NavLink } from "react-router";

export interface LinkTab {
  path: string;
  label: string;
}

/** Switches between screens that belong together. */
export const LinkTabs = ({ tabs }: { tabs: LinkTab[] }) => (
  <nav className="flex flex-wrap gap-1">
    {tabs.map(({ path, label }) => (
      <NavLink
        key={path}
        end
        to={path}
        className="rounded-md px-3 py-1.5 text-sm text-muted-foreground hover:bg-accent/60 aria-[current=page]:bg-accent aria-[current=page]:font-medium aria-[current=page]:text-accent-foreground"
      >
        {label}
      </NavLink>
    ))}
  </nav>
);
