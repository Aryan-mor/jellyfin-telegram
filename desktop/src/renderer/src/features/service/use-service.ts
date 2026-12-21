import { useOutletContext } from "react-router";
import type { ServiceState } from "./schema";

/** The state of the running service. The frame only shows a screen once it is known. */
export const useService = () => useOutletContext<ServiceState>();
