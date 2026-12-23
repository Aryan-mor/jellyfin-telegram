import { Film, Tv } from "lucide-react";
import { joined } from "@/lib/format";
import { t } from "@/lib/i18n";
import { cn } from "@/lib/utils";
import type { MediaType } from "./schema";

const POSTERS = "https://image.tmdb.org/t/p/w154";

interface TitleProps {
  mediaType: MediaType;
  year: number;
}

/** "Movie · 2010". */
export const kindAndYear = ({ mediaType, year }: TitleProps) =>
  joined([mediaType === "movie" ? t("Movie") : t("Show"), year === 0 ? "" : String(year)]);

interface PosterProps {
  mediaType: MediaType;
  posterPath: string;
  className?: string;
}

/** The poster of a title, or an icon when it has none. The title stands beside it. */
export const Poster = ({ mediaType, posterPath, className }: PosterProps) => {
  const Icon = mediaType === "movie" ? Film : Tv;
  return (
    <div
      className={cn(
        "flex aspect-2/3 shrink-0 items-center justify-center overflow-hidden rounded-md border bg-muted text-muted-foreground",
        className,
      )}
    >
      {posterPath === "" ? (
        <Icon className="size-4" />
      ) : (
        <img
          src={`${POSTERS}${posterPath}`}
          alt=""
          loading="lazy"
          className="size-full object-cover"
        />
      )}
    </div>
  );
};
