import type { Envelope, Error, MessageData } from "../types/protocol";

export default function handleError(errorMessage: Error): Envelope<MessageData> | null {
  console.error(`Server error: ${errorMessage.text}`);

  return null;
}
