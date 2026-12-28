export function wrappedIndex(index: number, length: number): number {
  if (length <= 0) return 0;
  return ((index % length) + length) % length;
}

export function splitTitle(title: string): string {
  if (title.length <= 2) return title;
  const half = Math.ceil(title.length / 2);
  return `${title.slice(0, half)}<br>${title.slice(half)}`;
}
