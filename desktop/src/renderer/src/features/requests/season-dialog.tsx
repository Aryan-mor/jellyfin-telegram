import { useState, type ReactElement, type SyntheticEvent } from "react";
import { toast } from "sonner";
import { CheckOption } from "@/components/check-option";
import { EmptyNote, ErrorNote } from "@/components/page";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { messageOf, useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { create } from "@/lib/service";
import { useRefreshRequests, useSeasons } from "./queries";
import type { Discovered, Season, Seasons } from "./schema";

type Show = Pick<Discovered, "tmdbId" | "title" | "year" | "posterPath">;

/** The seasons a new request starts with: those nobody asked for, or all when there are none. */
const suggested = (items: Season[]) => {
  const open = items.filter(({ requested }) => !requested);
  return (open.length > 0 ? open : items).map(({ number }) => number);
};

const SeasonOption = ({
  season,
  checked,
  onChange,
}: {
  season: Season;
  checked: boolean;
  onChange: (checked: boolean) => void;
}) => (
  <CheckOption
    checked={checked}
    onChange={onChange}
    label={
      <span>
        {t("Season {{number}}", { number: season.number })}{" "}
        <span className="text-xs text-muted-foreground">
          {t("{{have}} of {{count}} episodes in the library", {
            have: season.have,
            count: season.episodes,
          })}
        </span>
      </span>
    }
  />
);

const SeasonForm = ({
  show,
  seasons,
  onDone,
}: {
  show: Show;
  seasons: Seasons;
  onDone: () => void;
}) => {
  const { items, requested } = seasons;
  const refresh = useRefreshRequests();
  const { busy, start } = useAction<"request">();
  const [picked, setPicked] = useState(() => suggested(items));
  const [future, setFuture] = useState(requested ? seasons.future : true);
  const submit = (event: SyntheticEvent) => {
    event.preventDefault();
    start("request", async () => {
      const { tmdbId, title, year, posterPath } = show;
      await create("/panel/requests", {
        mediaType: "tv",
        tmdbId,
        title,
        year,
        posterPath,
        // A show whose seasons are not known yet is requested as a whole.
        seasons: items.length > 0 ? picked : "all",
        future,
      });
      toast(t("Requested {{title}}", { title }));
      onDone();
      await refresh();
    });
  };
  return (
    <form className="space-y-4" onSubmit={submit}>
      <div className="max-h-72 space-y-2 overflow-y-auto">
        {items.length === 0 && <EmptyNote>{t("TMDB lists no seasons yet.")}</EmptyNote>}
        {items.map((season) => (
          <SeasonOption
            key={season.number}
            season={season}
            checked={picked.includes(season.number)}
            onChange={(on) => {
              setPicked(
                on ? [...picked, season.number] : picked.filter((item) => item !== season.number),
              );
            }}
          />
        ))}
      </div>
      <div className="border-t pt-4">
        <CheckOption label={t("Also future seasons")} checked={future} onChange={setFuture} />
      </div>
      <DialogFooter>
        <Button
          type="submit"
          disabled={items.length > 0 && picked.length === 0}
          loading={busy !== null}
        >
          {t("Request")}
        </Button>
      </DialogFooter>
    </form>
  );
};

const SeasonPicker = ({ show, onDone }: { show: Show; onDone: () => void }) => {
  const { data, error } = useSeasons(show.tmdbId);
  if (error) {
    return <ErrorNote>{messageOf(error)}</ErrorNote>;
  }
  if (!data) {
    return <EmptyNote>{t("Loading")}</EmptyNote>;
  }
  return <SeasonForm show={show} seasons={data} onDone={onDone} />;
};

/** Asks which seasons of a show to request. `trigger` is the button that opens it. */
export const SeasonDialog = ({ show, trigger }: { show: Show; trigger: ReactElement }) => {
  const [open, setOpen] = useState(false);
  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>{trigger}</DialogTrigger>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{t("Seasons of {{title}}", { title: show.title })}</DialogTitle>
          <DialogDescription>
            {t("Kino looks for new episodes of these seasons every day.")}
          </DialogDescription>
        </DialogHeader>
        <SeasonPicker
          show={show}
          onDone={() => {
            setOpen(false);
          }}
        />
      </DialogContent>
    </Dialog>
  );
};
