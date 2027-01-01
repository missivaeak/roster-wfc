import type { Envelope, MessageData, PingMessage, PongMessage } from "../types/protocol";

export default function handlePingMessage(_pingMessage: PingMessage): Envelope<MessageData> | null {
  const pongMessage: Envelope<PongMessage> = {
    type: "pong",
    id: crypto.randomUUID(),
    direction: "up",
    data: {},
  };
  return pongMessage;
}
