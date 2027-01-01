class AssertError extends Error {}

export function assert(input: unknown): asserts input;
export function assert<I, T extends I>(input: I, predicate: (input: I) => input is T): asserts input is T;
export function assert<T>(input: unknown, predicate: (input: NoInfer<T>) => boolean): asserts input is T;
export function assert<I>(input: I, predicate: (input: I) => boolean): void;
export function assert(input: unknown, predicate?: (input: unknown) => boolean): void {
  if (predicate ? !predicate(input) : !input) {
    throw new AssertError(`Assertion failed: ${String(input)}`);
  }
}
