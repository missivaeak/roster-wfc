import type { Envelope, ErrorMessage, MessageData } from "../types/protocol";

export default function handleErrorMessage(errorMessage: ErrorMessage): Envelope<MessageData> | null {
  console.error(`Server error: ${errorMessage.text}`);

  return null;
}
