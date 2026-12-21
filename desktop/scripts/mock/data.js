// Made-up answers for developing the app without a real service.

const now = () => Math.floor(Date.now() / 1000);

const bot = (id, name, extra = {}) => ({
  id,
  name,
  hint: "x4Qa",
  ok: true,
  admin: true,
  connected: true,
  counters: {
    reads: 1200 * id,
    read_bytes: 1_300_000_000 * id,
    writes: 40 * id,
    failures: id === 2 ? 3 : 0,
    floods: id === 2 ? 2 : 0,
    running: id === 1 ? 1 : 0,
    last: now() - 60 * id,
  },
  ...extra,
});

const accounts = [
  {
    user_id: 501,
    username: "sample_owner",
    connected: true,
    admin: true,
    premium: true,
    max_bytes: 4_000_000_000,
    busy: true,
    progress: 700_000_000,
    total: 1_900_000_000,
  },
  {
    user_id: 502,
    phone: "+1555•••12",
    connected: false,
    admin: false,
    max_bytes: 2_000_000_000,
  },
];

const trusted = [
  { fingerprint: "a1b2 c3d4 e5f6", own: true, verified: 0 },
  { fingerprint: "9f8e 7d6c 5b4a", manual: true, verified: 12, wrong: 1 },
];

/** What `/panel/state` answers. Some requests change it. */
export const state = {
  paused: false,
  api_id: 12345,
  default_api: true,
  channel_id: 1_000_000_001,
  channel_title: "Sample library",
  language: "en,de",
  ui_language: "en",
  subdl_set: true,
  gemini_set: false,
  telegram_search: true,
  index_qualities: ["1080", "2k", "4k"],
  senders: ["@sample_friend", "700700700"],
  seerr: true,
  local: true,
  sources: true,
  bots: [
    bot(1, "sample_one_bot"),
    bot(2, "sample_two_bot"),
    bot(3, "sample_three_bot", { admin: false, error: "not an admin of the channel" }),
  ],
  addresses: [
    { url: "http://192.168.1.20:8097" },
    { url: "http://sample-pc.example.ts.net:8097", away: true },
  ],
  accounts: [
    {
      app: "Jellyfin",
      path: "/",
      user: "admin",
      password: "sample-password",
      note: "Watch your library",
    },
    {
      app: "Seerr",
      path: "/seerr/",
      user: "admin",
      password: "sample-password",
      note: "Request films and series",
    },
  ],
  mirrors: [
    {
      id: 1,
      channel_id: 1_000_000_002,
      title: "Sample films",
      kinds: ["movie", "series"],
      sent: 320,
      username: "sample_films",
    },
    {
      id: 2,
      channel_id: 1_000_000_003,
      title: "Sample music",
      kinds: ["music"],
      sent: 12,
      error: "one bot may not post",
    },
  ],
  pace: {
    mb_per_sec: 4,
    rest_minutes: 2,
    long_every_gb: 20,
    long_rest_minutes: 30,
    daily_gb: 100,
    hours: "",
  },
  forum: { group: true, delete_originals: false, fingerprint: "a1b2 c3d4 e5f6", trusted },
  telegram: { sessions: accounts },
};

const file = (id, status, extra = {}) => ({
  id,
  name: `sample.film.${id}.1080p.mkv`,
  kind: "movie",
  title: `Sample Film ${id}`,
  year: 2000 + id,
  rel: `Movie/sample.film.${id}.1080p.mkv`,
  size: 2_100_000_000 + id * 1e8,
  status,
  ...extra,
});

const episode = (id, number, status) =>
  file(id, status, { kind: "episode", title: "Sample Show", season: 1, number });

const localFiles = {
  scanned: now() - 300,
  folders: [
    { path: String.raw`D:\Videos\Movie`, files: 4, bytes: 9e9 },
    { path: String.raw`E:\Missing`, error: "the folder is not there" },
  ],
  totals: {
    local: { count: 2, bytes: 4.4e9 },
    busy: { count: 1, bytes: 2.3e9 },
    synced: { count: 2, bytes: 4.7e9 },
    problem: { count: 1, bytes: 2.4e9 },
  },
  categories: [
    {
      id: "movies",
      label: "Films",
      groups: [
        { title: "Sample Film 1", year: 2001, files: [file(1, "local")] },
        {
          title: "Sample Film 2",
          year: 2002,
          files: [file(2, "uploading", { progress: 9e8, total: 2.3e9 })],
        },
        { title: "Sample Film 3", year: 2003, files: [file(3, "synced")] },
        {
          title: "Sample Film 4",
          year: 2004,
          files: [file(4, "problem", { state: "mismatch", note: "the size is different" })],
        },
      ],
    },
    {
      id: "shows",
      label: "Series",
      groups: [
        {
          title: "Sample Show",
          year: 2010,
          files: [episode(5, 1, "synced"), episode(6, 2, "local")],
        },
      ],
    },
  ],
};

const rules = {
  enabled: true,
  auto_add: false,
  look_back_days: 7,
  every_minutes: 30,
  min_minutes: 15,
  min_mb: 100,
  max_gb: 8,
  max_per_day: 200,
  pause_seconds: 60,
  skip_words: "trailer, sample",
  need_title: true,
};

const sources = () => ({
  settings: rules,
  today: 14,
  last_pass: now() - 900,
  accounts: { total: 2, healthy: 1 },
  sources: [
    {
      id: 1,
      title: "Sample source",
      username: "sample_source",
      channel_id: 1_000_000_010,
      enabled: true,
      last_scan: now() - 900,
      copied: 88,
    },
    {
      id: 2,
      title: "Closed source",
      channel_id: 1_000_000_011,
      enabled: true,
      no_forwards: true,
      look_back_days: 3,
    },
  ],
  recent: [
    {
      name: "sample.film.1080p.mkv",
      source_id: 1,
      size: 2.1e9,
      updated: now() - 1200,
      state: "copied",
    },
    {
      name: "sample.film.480p.mkv",
      source_id: 1,
      size: 4e8,
      updated: now() - 1300,
      state: "skipped",
      detail: "480 is not a picked size",
    },
  ],
  news: {
    settings: { ...rules, enabled: false },
    channels: [],
    recent: [
      {
        url: "https://t.me/sample_bot?start=abc",
        source_id: 3,
        updated: now() - 500,
        state: "fetched",
      },
    ],
  },
});

const homeVideos = {
  channel: 1_000_000_020,
  title: "Sample home videos",
  folders: [{ path: String.raw`D:\Home\Videos`, files: 2 }],
  files: [
    { name: "holiday.mp4", status: "sent" },
    { name: "birthday.mp4", status: "waiting", note: "after the film uploads" },
  ],
};

const autoFilter = {
  filter: { allow_adult: false, genres: { include: ["18"], exclude: ["27"] } },
  configured: true,
  default_genres: ["Drama", "Comedy"],
  options: {
    genres: [
      { id: "18", name: "Drama" },
      { id: "27", name: "Horror" },
      { id: "35", name: "Comedy" },
    ],
    genres_source: "tmdb",
    countries: [
      { id: "DE", name: "Germany" },
      { id: "JP", name: "Japan" },
    ],
    languages: [
      { id: "de", name: "German" },
      { id: "ja", name: "Japanese" },
    ],
    networks: [{ id: "1", name: "Sample Network" }],
  },
};

const events = () =>
  Array.from({ length: 12 }, (_, index) => ({
    id: index + 1,
    at: now() - index * 45,
    action: index % 3 === 0 ? "forward" : "edit caption",
    detail: `message ${1000 + index}`,
    ok: index !== 4,
    error: index === 4 ? "FLOOD_WAIT (23)" : undefined,
    kind: index % 2 === 0 ? "bot" : "account",
    actor_id: index % 2 === 0 ? 1 : 501,
    name: index % 2 === 0 ? "sample_one_bot" : "@sample_owner",
  }));

const STEP = 5;

const series = () => {
  const end = now();
  const wave = (offset) =>
    Array.from({ length: 60 }, (_, index) => {
      const t = end - (59 - index) * STEP;
      const work = Math.max(0, Math.round(8 + 8 * Math.sin((t + offset) / 25)));
      return { t, work, bytes: work * 1_048_576 };
    });
  return {
    step: STEP,
    window: 300,
    now: end,
    series: [
      { key: "bot:1", points: wave(0) },
      { key: "bot:2", points: wave(40) },
      { key: "account:501", points: wave(90) },
    ],
  };
};

/** The answers to reading, by path. */
export const reads = {
  "/panel/state": () => state,
  "/panel/jobs": () => ({ running: false }),
  "/panel/update": () => ({
    current: "0.4.0",
    channel: "stable",
    latest: "0.5.0",
    available: true,
    url: "https://github.com/Aryan-mor/jellyfin-telegram/releases",
  }),
  "/panel/home": () => homeVideos,
  "/panel/local": () => localFiles,
  "/panel/sources": sources,
  "/panel/auto-filter": () => autoFilter,
  "/panel/activity": () => ({ items: events(), total: 120, page: 1, pages: 3 }),
  "/panel/series": series,
};

/** The answers to a change, by path. Every other change is only accepted. */
export const changes = {
  "/panel/automation": ({ paused }) => {
    state.paused = paused;
    return { ok: true };
  },
  "/panel/senders": ({ senders }) => {
    state.senders = senders;
    return { ok: true, senders };
  },
  "/panel/settings": () => ({ ok: true, restart: true }),
  "/panel/mirrors/check": () => ({
    ok: false,
    fixed: 0,
    bots: [
      { id: 1, name: "@sample_one_bot", state: "ok" },
      { id: 3, name: "@sample_three_bot", state: "missing", detail: "add it as an admin" },
    ],
  }),
  "/panel/forum/trust_lookup": () => ({ fingerprint: "1111 2222 3333" }),
  "/panel/accounts/login": ({ phone, code }) => {
    if (phone !== undefined) {
      return { step: "code", note: "The code is in the Telegram app." };
    }
    return code === undefined ? { step: "done" } : { step: "password" };
  },
  "/panel/sources/discover": ({ page }) => ({
    page,
    pages: 2,
    items: [{ n: 1, ref: "@sample_channel", score: 12, members: 5400, title: "Sample channel" }],
  }),
  "/panel/home/sync": () => ({ queued: 1 }),
  "/panel/local/upload": ({ ids }) => ({ done: ids.length, bytes: 2e9 }),
  "/panel/local/delete": ({ ids }) => ({ done: ids.length, bytes: 2e9 }),
  "/panel/auto-filter": (filter) => ({ filter, configured: true }),
};
