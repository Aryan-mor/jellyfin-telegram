import { useEffect, useState } from "react";

const PAUSE_MS = 500;

/** A typed value, once the person stopped typing for a moment. */
export const useSettled = <T>(value: T) => {
  const [settled, setSettled] = useState(value);
  useEffect(() => {
    const timer = setTimeout(() => {
      setSettled(value);
    }, PAUSE_MS);
    return () => {
      clearTimeout(timer);
    };
  }, [value]);
  return settled;
};
