class AssertError extends Error {}
export function assert(condition: unknown): asserts condition {
  if (!condition) {
    throw new AssertError(`Assertion failed: ${String(condition)}`);
  }
}
