import type { Envelope, PingMessage } from "../types/protocol";

export default function connect(
  makeHandler: (sendReply: (reply: string) => void) => (message: MessageEvent["data"]) => void,
) {
  const socket = new WebSocket("ws://127.0.0.1:8080/ws");

  function sendReply(reply: string) {
    console.log("Sending message:", reply);
    socket.send(reply);
  }

  const handle = makeHandler(sendReply);

  socket.addEventListener("message", (event: MessageEvent) => {
    const message = String(event.data);
    console.log("Receiving message:", message);
    handle(message);
  });

  socket.addEventListener("open", (_event) => {
    console.log("WebSocket connection established");
    const pingMessage: Envelope<PingMessage> = {
      type: "ping",
      id: crypto.randomUUID(),
      direction: "up",
      data: {},
    };
    sendReply(JSON.stringify(pingMessage, null, 2));
  });

  function close() {
    socket.close();
  }

  return { close };
}
