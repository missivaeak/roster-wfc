const tables = ["event", "assignment", "player", "character", "tag"] as const;
type Table = (typeof tables)[number];

type TableRow = {
  table: Table;
  id: string;
  version: number;
  [key: string]: any;
};

const storeEvents = ["add", "update", "remove"] as const;
type StoreEvent = (typeof storeEvents)[number];

type Data = {
  [K in Table]?: Record<string, TableRow>;
};

type Listeners = {
  [K in StoreEvent]?: {
    [K in Table]?: {
      [K in string | typeof All]?: ((row: TableRow) => void)[];
    };
  };
};

export const All = Symbol("All");

export default class Store {
  private data: Data = {};
  private listeners: Listeners = {};

  constructor() {}

  hydrate(row: TableRow) {
    const { table, id, version } = row;
    this.data[table] ??= {};

    if (!this.data[table][id]) {
      this.data[table][id] = row;
      this.fire("add", table, id, row);
    }

    if (this.data[table][id].version >= version) {
      // Received stale data
      return;
    }
    this.data[table][id] = row;
    this.fire("update", table, id, row);
  }

  on(event: StoreEvent, table: Table, id: string | typeof All, listener: (row: TableRow) => void) {
    this.listeners[event] ??= {};
    this.listeners[event][table] ??= {};
    this.listeners[event][table][id] ??= [];

    const listeners = this.listeners[event][table][id];

    if (!listeners.includes(listener)) {
      listeners.push(listener);
    }
  }

  off(event: StoreEvent, table: Table, id: string | typeof All, listener: (row: TableRow) => void) {
    const listeners = this.listeners[event]?.[table]?.[id] ?? [];
    const index = listeners.indexOf(listener);
    if (index !== -1) {
      listeners.splice(index, 1);
    }
  }

  fire(event: StoreEvent, table: Table, id: string, row: TableRow) {
    const listeners = this.listeners[event]?.[table]?.[id] ?? [];
    const listenersAll = this.listeners[event]?.[table]?.[All] ?? [];

    for (const listener of [...listeners, ...listenersAll]) {
      listener(row);
    }
  }
}
