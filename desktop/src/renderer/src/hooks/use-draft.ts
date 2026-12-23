import { useState } from "react";

/** A form value that follows the service until it is edited here. */
export const useDraft = <T>(saved: T) => {
  const [edited, setEdited] = useState<{ value: T } | null>(null);
  return {
    value: edited ? edited.value : saved,
    dirty: edited !== null,
    set: (value: T) => {
      setEdited({ value });
    },
    /** Forgets the edit and shows the saved value again. */
    reset: () => {
      setEdited(null);
    },
  };
};
