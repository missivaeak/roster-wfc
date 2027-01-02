import type { Envelope, MessageData, Ping, Pong } from "../types/protocol";

export default function handlePing(_pingMessage: Ping): Envelope<MessageData> | null {
  const pongMessage: Envelope<Pong> = {
    type: "pong",
    id: crypto.randomUUID(),
    direction: "up",
    data: {},
  };
  return pongMessage;
}
