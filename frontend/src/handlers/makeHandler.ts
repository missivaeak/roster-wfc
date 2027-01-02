import type { Envelope, Error, EventHydration, MessageData } from "../types/protocol";
import { assert } from "../utils/assert";
import handleErrorMessage from "./handleError";
import handleEventHydration from "./handleEventHydration";
import handlePingMessage from "./handlePing";

function route(envelope: Envelope<MessageData>): Envelope<MessageData> | null {
  switch (envelope.type) {
    case "ping": {
      assert<Envelope<Error>>(envelope, (envelope) => envelope.type === "ping");
      return handlePingMessage(envelope.data);
    }

    case "error": {
      assert<Envelope<Error>>(envelope, (envelope) => envelope.type === "error");
      return handleErrorMessage(envelope.data);
    }

    case "eventHydration": {
      assert<Envelope<EventHydration>>(envelope, (envelope) => envelope.type === "eventHydration");
      return handleEventHydration(envelope.data);
    }

    case "pong":
    case "ack": {
      return null;
    }
  }

  console.error(`Unrecognised message type: ${envelope.type}`);

  return null;
}

function parse(message: any): Envelope<MessageData> {
  try {
    return JSON.parse(message);
  } catch (error) {
    console.error(`Error parsing message: ${error}`);
    throw error;
  }
}

export default function makeHandler(sendReply: (reply: string) => void) {
  return function handle(message: unknown) {
    const envelope = parse(message);
    const reply = route(envelope);

    if (reply) {
      sendReply(JSON.stringify(reply, null, 2));
    }
  };
}
