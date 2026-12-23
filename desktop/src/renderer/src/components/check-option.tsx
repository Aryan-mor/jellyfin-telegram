import type { ReactNode } from "react";
import { Checkbox } from "@/components/ui/checkbox";

interface CheckOptionProps {
  label: ReactNode;
  checked: boolean;
  onChange: (checked: boolean) => void;
  disabled?: boolean;
}

/** A checkbox with its text. */
export const CheckOption = ({ label, checked, onChange, disabled }: CheckOptionProps) => (
  <label className="flex items-center gap-2 text-sm">
    <Checkbox
      checked={checked}
      disabled={disabled}
      onCheckedChange={(state) => {
        onChange(state === true);
      }}
    />
    {label}
  </label>
);

interface CheckGroupProps<T extends string> {
  options: readonly { id: T; label: string }[];
  value: readonly T[];
  onChange: (value: T[]) => void;
  disabled?: boolean;
}

/** Several checkboxes that make one list. */
export const CheckGroup = <T extends string>({
  options,
  value,
  onChange,
  disabled,
}: CheckGroupProps<T>) => (
  <div className="flex flex-wrap gap-x-4 gap-y-2">
    {options.map(({ id, label }) => (
      <CheckOption
        key={id}
        label={label}
        disabled={disabled}
        checked={value.includes(id)}
        onChange={(on) => {
          onChange(on ? [...value, id] : value.filter((item) => item !== id));
        }}
      />
    ))}
  </div>
);
