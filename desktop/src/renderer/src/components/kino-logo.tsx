import kinoLogo from "@/assets/kino-logo.png";
import { cn } from "@/lib/utils";

interface KinoLogoProps {
  className?: string;
}

/** The Softkey coral K+Play brand mark. */
export const KinoLogo = ({ className }: KinoLogoProps) => (
  <img
    src={kinoLogo}
    alt=""
    aria-hidden="true"
    draggable={false}
    className={cn("shrink-0 select-none rounded-lg object-contain", className)}
  />
);
