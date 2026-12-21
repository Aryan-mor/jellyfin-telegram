import { ArrowDown, ArrowUp, Check, ChevronDown, X } from "lucide-react";
import type { ReactNode } from "react";
import { Button } from "@/components/ui/button";
import {
  Command,
  CommandEmpty,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { t } from "@/lib/i18n";
import { cn } from "@/lib/utils";

export interface Option {
  id: string;
  name: string;
}

interface MultiSelectProps {
  label: string;
  options: Option[];
  value: string[];
  onChange: (value: string[]) => void;
  placeholder: string;
  search: string;
  empty: string;
  /** Options that are taken elsewhere and should not be offered. */
  omit?: string[];
  /** The first one counts most, so the picked ones can be moved. */
  ordered?: boolean;
}

const moved = (value: string[], from: number, to: number) => {
  const item = value[from];
  if (item === undefined || to < 0 || to >= value.length) {
    return value;
  }
  return value.filter((_, index) => index !== from).toSpliced(to, 0, item);
};

const ChipButton = ({
  label,
  onClick,
  children,
}: {
  label: string;
  onClick: () => void;
  children: ReactNode;
}) => (
  <button
    type="button"
    aria-label={label}
    title={label}
    className="rounded-full p-0.5 hover:bg-accent [&_svg]:size-3"
    onClick={onClick}
  >
    {children}
  </button>
);

/** Picks several options from a list with a search. */
export const MultiSelect = ({
  label,
  options,
  value,
  onChange,
  placeholder,
  search,
  empty,
  omit = [],
  ordered = false,
}: MultiSelectProps) => {
  const nameOf = (id: string) => options.find((option) => option.id === id)?.name ?? id;
  const toggle = (id: string) => {
    onChange(value.includes(id) ? value.filter((item) => item !== id) : [...value, id]);
  };
  return (
    <div className="space-y-2">
      <Popover>
        <PopoverTrigger asChild>
          <Button
            variant="outline"
            aria-label={label}
            className="w-full justify-between font-normal"
          >
            <span className="truncate">
              {value.length > 0 ? value.map(nameOf).join(", ") : placeholder}
            </span>
            <ChevronDown className="opacity-60" />
          </Button>
        </PopoverTrigger>
        <PopoverContent align="start" className="p-0">
          <Command>
            <CommandInput placeholder={search} />
            <CommandList>
              <CommandEmpty>{empty}</CommandEmpty>
              {options
                .filter(({ id }) => value.includes(id) || !omit.includes(id))
                .map(({ id, name }) => (
                  <CommandItem
                    key={id}
                    value={name}
                    onSelect={() => {
                      toggle(id);
                    }}
                  >
                    <Check className={cn(!value.includes(id) && "opacity-0")} />
                    {name}
                  </CommandItem>
                ))}
            </CommandList>
          </Command>
        </PopoverContent>
      </Popover>
      {value.length > 0 && (
        <ul className="flex flex-wrap gap-1">
          {value.map((id, index) => (
            <li
              key={id}
              className="inline-flex h-7 items-center gap-1 rounded-full border bg-card ps-3 pe-1.5 text-xs"
            >
              {ordered && index === 0 ? t("Preferred · ") : ""}
              {nameOf(id)}
              {ordered && index > 0 && (
                <ChipButton
                  label={t("Move up")}
                  onClick={() => {
                    onChange(moved(value, index, index - 1));
                  }}
                >
                  <ArrowUp />
                </ChipButton>
              )}
              {ordered && index < value.length - 1 && (
                <ChipButton
                  label={t("Move down")}
                  onClick={() => {
                    onChange(moved(value, index, index + 1));
                  }}
                >
                  <ArrowDown />
                </ChipButton>
              )}
              <ChipButton
                label={t("Remove")}
                onClick={() => {
                  toggle(id);
                }}
              >
                <X />
              </ChipButton>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
};
