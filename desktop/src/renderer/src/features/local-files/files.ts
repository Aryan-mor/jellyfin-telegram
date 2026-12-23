import type { LocalCategory, LocalFile } from "./schema";

export type FileFilter = "all" | "busy" | "local" | "problem" | "synced";

/** The filter a file belongs to. A file on its way has several states of its own. */
const filterOf = ({ status }: LocalFile) =>
  status === "waiting" || status === "uploading" || status === "checking" ? "busy" : status;

export const isShown = (file: LocalFile, filter: FileFilter) =>
  filter === "all" || filterOf(file) === filter;

export const totalSize = (files: LocalFile[]) => files.reduce((sum, { size }) => sum + size, 0);

export const allFiles = (categories: LocalCategory[]) =>
  categories.flatMap(({ groups }) => groups.flatMap(({ files }) => files));

/** The categories with only the files of one filter, without the empty ones. */
export const filtered = (categories: LocalCategory[], filter: FileFilter): LocalCategory[] =>
  categories
    .map((category) => ({
      ...category,
      groups: category.groups
        .map((group) => ({ ...group, files: group.files.filter((file) => isShown(file, filter)) }))
        .filter(({ files }) => files.length > 0),
    }))
    .filter(({ groups }) => groups.length > 0);

const twoDigits = (value: number) => String(value).padStart(2, "0");

const withYear = (title: string, year: number) => (year > 0 ? `${title} (${year})` : title);

export const groupName = ({ title, year }: { title: string; year: number }) =>
  withYear(title, year);

/** The name a person knows a file by. */
export const fileTitle = ({ kind, title, year, season, number, name }: LocalFile) => {
  if (kind === "movie" && title !== "") {
    return withYear(title, year);
  }
  return kind === "episode" ? `S${twoDigits(season)}E${twoDigits(number)} · ${name}` : name;
};
