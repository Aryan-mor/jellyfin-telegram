import { useState } from "react";
import { EmptyNote, ErrorNote, Page, Row, Section } from "@/components/page";
import { SelectField } from "@/components/select-field";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { messageOf } from "@/hooks/use-action";
import { ago, fileSize, joined } from "@/lib/format";
import { t } from "@/lib/i18n";
import { useCache, useCacheActions, type CacheActions } from "./queries";
import type { Cache, CacheKind, CacheTitle } from "./schema";

const GIB = 1024 ** 3;
const LIMITS_GB = [1, 2, 4, 8, 16, 32, 64, 128];
const EXPIRE_DAYS = [0, 1, 3, 7, 14, 30, 90];
/** A library can cache thousands of titles. The search finds the ones below the largest. */
const SHOWN = 50;

const kindNames = (): Record<CacheKind, string> => ({
  movie: t("Movies"),
  show: t("Shows"),
  home: t("Home videos"),
  other: t("Other"),
});

const nameOf = (title: CacheTitle) => (title.kind === "other" ? t("Other") : title.name);

const total = (titles: CacheTitle[]) => titles.reduce((sum, { bytes }) => sum + bytes, 0);

const withCurrent = (values: number[], current: number) =>
  [...new Set([...values, current])].sort((a, b) => a - b);

const ClearButton = ({ onClick, disabled }: { onClick: () => void; disabled: boolean }) => (
  <Button size="sm" variant="outline" disabled={disabled} onClick={onClick}>
    {t("Delete")}
  </Button>
);

const Limits = ({ cache, actions }: { cache: Cache; actions: CacheActions }) => {
  const limitGb = Math.round(cache.limitBytes / GIB);
  return (
    <Section title={t("Limits")}>
      <Row title={t("Largest size")} text={t("The oldest videos are deleted first.")}>
        <SelectField
          label={t("Largest size")}
          value={String(limitGb)}
          choices={withCurrent(LIMITS_GB, limitGb).map((gb) => ({
            value: String(gb),
            label: `${gb} GB`,
          }))}
          onChange={(value) => {
            actions.save(Number(value), cache.expireDays);
          }}
        />
      </Row>
      <Row title={t("Delete when not watched for")}>
        <SelectField
          label={t("Delete when not watched for")}
          value={String(cache.expireDays)}
          choices={withCurrent(EXPIRE_DAYS, cache.expireDays).map((days) => ({
            value: String(days),
            label: days === 0 ? t("Never") : t("{{days}} days", { days }),
          }))}
          onChange={(value) => {
            actions.save(limitGb, Number(value));
          }}
        />
      </Row>
    </Section>
  );
};

const Kinds = ({ cache, actions }: { cache: Cache; actions: CacheActions }) => (
  <Section
    title={t("By type")}
    text={t("{{used}} of {{limit}} used", {
      used: fileSize(cache.usedBytes),
      limit: fileSize(cache.limitBytes),
    })}
    actions={
      <Button
        size="sm"
        variant="destructive"
        disabled={actions.busy !== null || cache.usedBytes === 0}
        onClick={() => {
          actions.clear({ all: true }, t("everything"), cache.usedBytes);
        }}
      >
        {t("Delete all")}
      </Button>
    }
  >
    {Object.entries(kindNames()).map(([kind, name]) => {
      const bytes = total(cache.titles.filter((title) => title.kind === kind));
      return (
        <Row key={kind} title={name} text={fileSize(bytes)}>
          <ClearButton
            disabled={actions.busy !== null || bytes === 0}
            onClick={() => {
              actions.clear({ kind }, name, bytes);
            }}
          />
        </Row>
      );
    })}
  </Section>
);

const Titles = ({ titles, actions }: { titles: CacheTitle[]; actions: CacheActions }) => {
  const [search, setSearch] = useState("");
  const wanted = search.trim().toLowerCase();
  const found = titles
    .filter((title) => title.kind !== "other" && title.name.toLowerCase().includes(wanted))
    .slice(0, SHOWN);
  return (
    <Section title={t("By title")}>
      <Input
        aria-label={t("Search")}
        placeholder={t("Search")}
        value={search}
        onChange={(event) => {
          setSearch(event.target.value);
        }}
      />
      {found.length === 0 && <EmptyNote>{t("Nothing is cached.")}</EmptyNote>}
      {found.map((title) => (
        <Row
          key={title.id}
          title={nameOf(title)}
          text={joined([kindNames()[title.kind], fileSize(title.bytes), ago(title.lastUsed)])}
        >
          <ClearButton
            disabled={actions.busy !== null}
            onClick={() => {
              actions.clear({ id: title.id }, nameOf(title), title.bytes);
            }}
          />
        </Row>
      ))}
    </Section>
  );
};

export const CachePage = () => {
  const { data: cache, error } = useCache();
  const actions = useCacheActions();
  return (
    <Page
      title={t("Cache")}
      text={t("Parts of videos kept on this computer, so they are not downloaded twice.")}
    >
      {error !== null && <ErrorNote>{messageOf(error)}</ErrorNote>}
      {cache && (
        <>
          <Limits cache={cache} actions={actions} />
          <Kinds cache={cache} actions={actions} />
          <Titles titles={cache.titles} actions={actions} />
        </>
      )}
    </Page>
  );
};
