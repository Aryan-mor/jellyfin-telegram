import { expect, it } from "vitest";
import { fileTitle, filtered, totalSize } from "./files";
import { localFilesSchema } from "./schema";

const film = { id: 1, name: "a.mkv", kind: "movie", title: "Sample", year: 2001, size: 10 };
const episode = { id: 2, name: "b.mkv", kind: "episode", season: 1, number: 2, size: 5 };

const { categories } = localFilesSchema.parse({
  categories: [
    {
      id: "movies",
      label: "Films",
      groups: [{ title: "Sample", files: [{ ...film, status: "waiting" }] }],
    },
    {
      id: "shows",
      label: "Series",
      groups: [{ title: "Show", files: [{ ...episode, status: "local" }] }],
    },
    { id: "empty", label: "Empty" },
  ],
});

it("keeps only the categories with files of the filter", () => {
  expect(filtered(categories, "all").map(({ id }) => id)).toEqual(["movies", "shows"]);
  expect(filtered(categories, "busy").map(({ id }) => id)).toEqual(["movies"]);
  expect(filtered(categories, "synced")).toEqual([]);
});

it("names a film and an episode the way people know them", () => {
  const files = categories.flatMap(({ groups }) => groups.flatMap((group) => group.files));
  expect(files.map(fileTitle)).toEqual(["Sample (2001)", "S01E02 · b.mkv"]);
  expect(totalSize(files)).toBe(15);
});
