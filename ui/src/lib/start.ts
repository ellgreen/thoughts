const startFormat = new Intl.DateTimeFormat(undefined, { weekday: "short", day: "numeric", month: "short", hour: "numeric", minute: "2-digit" });

export const formatStart = (iso: string) => startFormat.format(new Date(iso));

export const isAhead = (iso: string, now = Date.now()) => !!iso && Date.parse(iso) > now;

const two = (n: number) => String(n).padStart(2, "0");

// A datetime-local input holds a wall-clock time with no zone, so these
// convert between it and UTC in the zone of whoever is looking.
export function toLocalInput(iso: string) {
  if (!iso) return "";
  const d = new Date(iso);
  return `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}T${two(d.getHours())}:${two(d.getMinutes())}`;
}

export function fromLocalInput(value: string) {
  return value ? new Date(value).toISOString() : "";
}
