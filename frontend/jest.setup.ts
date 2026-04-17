import "@testing-library/jest-dom";

// EventSource is not implemented in jsdom — provide a minimal mock
class MockEventSource implements EventSource {
  readonly url: string;
  readonly withCredentials = false;
  onmessage: ((this: EventSource, ev: MessageEvent) => void) | null = null;
  onerror: ((this: EventSource, ev: Event) => void) | null = null;
  onopen: ((this: EventSource, ev: Event) => void) | null = null;
  readyState: number = 1;

  // Instance constants required by the EventSource interface
  readonly CONNECTING = 0 as const;
  readonly OPEN = 1 as const;
  readonly CLOSED = 2 as const;

  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSED = 2;

  constructor(url: string) {
    this.url = url;
  }

  close() {
    this.readyState = this.CLOSED;
  }
  addEventListener() {}
  removeEventListener() {}
  dispatchEvent() {
    return true;
  }
}

global.EventSource = MockEventSource as unknown as typeof EventSource;
