import type { Envelope, HydrationMessage, MessageData } from "../types/protocol";
import handleEventHydration from "./hydrationHandlers/handleEventHydration";

export default function handleHydrationMessage(hydrationMessage: HydrationMessage): Envelope<MessageData> | null {
  switch (hydrationMessage.table) {
    case "event": {
      return handleEventHydration(hydrationMessage);
    }
  }

  return null;
}
