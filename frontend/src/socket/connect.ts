import type { Envelope, PingMessage } from "../types/protocol";

export default function connect(
  makeHandler: (sendReply: (reply: string) => void) => (message: MessageEvent["data"]) => void,
) {
  const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
  const host = window.location.host;
  const url = window.location.port === "8090" ? "ws://localhost:8080/ws" : `${protocol}//${host}/ws`;
  const socket = new WebSocket(url);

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
