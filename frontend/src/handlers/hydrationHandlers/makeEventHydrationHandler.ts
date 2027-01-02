import type Store from "../../store/Store";
import type { Envelope, EventHydration, MessageData } from "../types/protocol";

export default function makeEventHydrationHandler(store: Store) {
  return function handleHydration(_eventHydration: EventHydration): Envelope<MessageData> | null {
    return null;
  };
}
