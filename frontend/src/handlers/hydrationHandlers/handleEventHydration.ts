import type { Envelope, HydrationMessage, MessageData } from "../../types/protocol";

export default function handleEventHydration(_hydrationMessage: HydrationMessage): Envelope<MessageData> | null {
  return null;
}
